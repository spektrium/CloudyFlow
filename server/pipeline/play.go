// Copyright 2026 Woodpecker Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package pipeline

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
	"go.woodpecker-ci.org/woodpecker/v3/server/store/types"
)

const (
	// ActionPlay starts a waiting segment.
	ActionPlay = "play"
	// ActionSkip closes an optional segment without running it.
	ActionSkip = "skip"
	// ActionCancel closes a wait or a live attempt.
	ActionCancel = "cancel"
	// ActionRetry queues a new attempt after failure or error.
	ActionRetry = "retry"

	// ReasonTimeout is stored when a wait expires. The state remains canceled.
	ReasonTimeout = "timeout"
	// ReasonCanceled is stored when a person cancels a wait.
	ReasonCanceled = "canceled"
	// ReasonAgentLost is stored when a played attempt already started
	// commands and the agent disappeared. The state is error.
	ReasonAgentLost = "agent_lost"
)

// StatusError is an HTTP failure that uses the existing text response style.
type StatusError struct {
	Status  int
	Message string
}

func (e *StatusError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func statusErr(status int, format string, args ...any) error {
	return &StatusError{Status: status, Message: fmt.Sprintf(format, args...)}
}

// SegmentRequest is one play, skip, cancel or retry.
// Publish, when set, receives tasks for segments that this call queued.
// A nil Publish leaves the queued rows in the database and does not build a task.
type SegmentRequest struct {
	Store      store.Store
	Repo       *model.Repo
	Org        *model.Org
	Pipeline   *model.Pipeline
	SegmentID  int64
	UserID     int64
	Admin      bool
	Action     string
	Reason     string
	Key        string
	Inputs     map[string]string
	Now        time.Time
	Publish    func(context.Context, []*model.Task) error
	CancelTask func(context.Context, []string) error
}

// SegmentResult is the attempt this call created or replayed, and the segment
// after the call. CancelTasks are queue ids the caller should stop.
type SegmentResult struct {
	Attempt     *model.SegmentAttempt
	Segment     *model.WorkflowSegment
	CancelTasks []string
}

// SegmentAction applies play, skip, cancel or retry and writes the rows.
func SegmentAction(ctx context.Context, req SegmentRequest) (*SegmentResult, error) {
	if req.Store == nil || req.Pipeline == nil {
		return nil, statusErr(http.StatusInternalServerError, "segment store is not configured")
	}
	if req.Now.IsZero() {
		req.Now = time.Now()
	}
	if req.Action == ActionCancel && req.Reason == "" {
		req.Reason = ReasonCanceled
	}

	all, err := req.Store.SegmentListByPipeline(req.Pipeline.ID)
	if err != nil {
		return nil, err
	}
	current, rows := workflowRows(all, req.SegmentID)
	if current == nil || current.PipelineID != req.Pipeline.ID {
		return nil, statusErr(http.StatusNotFound, "segment not found")
	}

	if (req.Action == ActionPlay || req.Action == ActionSkip) && current.Protected && !req.Admin {
		if err := recordAudit(req, current, nil, "denied"); err != nil {
			return nil, err
		}
		return nil, statusErr(http.StatusForbidden, "User not authorized")
	}
	if req.Action != ActionCancel {
		if err := requireKey(req.Action, req.Key, current.State); err != nil {
			return nil, err
		}
		existing, err := req.Store.AttemptByKey(current.ID, req.Key)
		if errors.Is(err, types.ErrRecordNotExist) {
			existing = nil
		} else if err != nil {
			return nil, err
		}
		if existing != nil {
			if existing.RequestHash != requestHash(req.Action, req.Inputs) {
				return nil, statusErr(http.StatusConflict, "idempotency key was used with a different body")
			}
			return &SegmentResult{Attempt: existing, Segment: current}, nil
		}
	}

	before := map[int64]model.SegmentState{}
	for _, row := range rows {
		before[row.ID] = row.State
	}

	stored, secrets, err := prepareAction(current, rows, req)
	if err != nil {
		return nil, err
	}
	result, err := applyAction(rows, current, req)
	if err != nil {
		return nil, err
	}
	stampRows(result.Updated, req.Now)

	tasks, err := tasksForNewAgents(req, rows, before, current.ID, stored, secrets)
	if err != nil {
		return nil, err
	}

	attempt, err := writeAction(req, current, result.Updated, stored)
	if err != nil {
		return nil, err
	}
	if err := ReconcilePipeline(req.Store, req.Pipeline, req.Now); err != nil {
		return nil, err
	}
	if err := syncSkippedSteps(req.Store, req.Pipeline, req.Now); err != nil {
		return nil, err
	}
	if req.Publish != nil && len(tasks) > 0 {
		if err := req.Publish(ctx, tasks); err != nil {
			_ = markQueueError(req.Store, rows, before, err)
			return nil, statusErr(http.StatusInternalServerError, "segment could not be queued")
		}
	}

	cancelIDs := cancelTaskIDs(rows, before)
	return &SegmentResult{Attempt: attempt, Segment: current, CancelTasks: cancelIDs}, nil
}

func prepareAction(current *model.WorkflowSegment, rows []*model.WorkflowSegment, req SegmentRequest) (map[string]string, map[string]string, error) {
	switch req.Action {
	case ActionPlay:
		if current.State != model.SegmentStateWaiting {
			return nil, nil, statusErr(http.StatusConflict, "segment is not waiting")
		}
		if current.Protected && !req.Admin {
			return nil, nil, statusErr(http.StatusForbidden, "User not authorized")
		}
		if !dependenciesSatisfied(current, rows) {
			return nil, nil, statusErr(http.StatusConflict, "required needs are not satisfied")
		}
		stored, secrets, err := ValidateInputs(current.Inputs, req.Inputs)
		if err != nil {
			return nil, nil, statusErr(http.StatusBadRequest, "%s", err.Error())
		}
		return stored, secrets, nil
	case ActionSkip:
		if !current.Optional {
			return nil, nil, statusErr(http.StatusBadRequest, "skip is only available for an optional segment")
		}
		if current.State != model.SegmentStateWaiting {
			return nil, nil, statusErr(http.StatusConflict, "segment is not waiting")
		}
		if current.Protected && !req.Admin {
			return nil, nil, statusErr(http.StatusForbidden, "User not authorized")
		}
		if !dependenciesSatisfied(current, rows) {
			return nil, nil, statusErr(http.StatusConflict, "required needs are not satisfied")
		}
		return map[string]string{}, nil, nil
	case ActionRetry:
		if current.State != model.SegmentStateFailure && current.State != model.SegmentStateError {
			return nil, nil, statusErr(http.StatusConflict, "segment cannot be retried")
		}
		if !segmentNeedsAgent(current) {
			return nil, nil, statusErr(http.StatusConflict, "segment has no step to retry")
		}
		return map[string]string{}, nil, nil
	case ActionCancel:
		switch current.State {
		case model.SegmentStateWaiting, model.SegmentStateQueued, model.SegmentStateRunning:
			return nil, nil, nil
		default:
			return nil, nil, statusErr(http.StatusConflict, "segment cannot be canceled")
		}
	default:
		return nil, nil, statusErr(http.StatusBadRequest, "unknown segment action")
	}
}

func applyAction(rows []*model.WorkflowSegment, current *model.WorkflowSegment, req SegmentRequest) (*SegmentFinish, error) {
	number := current.Attempt + 1
	if number < 1 {
		number = 1
	}
	switch req.Action {
	case ActionPlay:
		current.Attempt = number
		if segmentNeedsAgent(current) {
			current.State = model.SegmentStateQueued
			if current.Started == 0 {
				current.Started = req.Now.Unix()
			}
			return &SegmentFinish{Updated: []*model.WorkflowSegment{current}}, nil
		}
		return FinishSegment(rows, current.ID, model.SegmentStateSuccess)
	case ActionSkip:
		current.Attempt = number
		return EndSegment(rows, current.ID, model.SegmentStateSkipped, "")
	case ActionRetry:
		current.Attempt = number
		current.State = model.SegmentStateQueued
		current.Error = ""
		current.Reason = ""
		current.Finished = 0
		current.Started = req.Now.Unix()
		return &SegmentFinish{Updated: []*model.WorkflowSegment{current}}, nil
	case ActionCancel:
		if current.Attempt < 1 {
			current.Attempt = number
		}
		return EndSegment(rows, current.ID, model.SegmentStateCanceled, req.Reason)
	default:
		return nil, statusErr(http.StatusBadRequest, "unknown segment action")
	}
}

func writeAction(req SegmentRequest, current *model.WorkflowSegment, updated []*model.WorkflowSegment, stored map[string]string) (*model.SegmentAttempt, error) {
	attempt, err := saveAttempt(req, current)
	if err != nil {
		return nil, err
	}
	if req.Action != ActionCancel || attempt != nil {
		decision := &model.ManualDecision{
			SegmentID:   current.ID,
			UserID:      req.UserID,
			Action:      req.Action,
			Comment:     req.Reason,
			InputValues: stored,
			Created:     req.Now.Unix(),
		}
		if attempt != nil {
			decision.AttemptID = attempt.ID
		}
		if decision.InputValues == nil {
			decision.InputValues = map[string]string{}
		}
		if err := req.Store.DecisionCreate(decision); err != nil {
			return nil, err
		}
	}
	seen := map[int64]struct{}{}
	for _, row := range updated {
		if row == nil {
			continue
		}
		if _, ok := seen[row.ID]; ok {
			continue
		}
		seen[row.ID] = struct{}{}
		if err := req.Store.SegmentUpdate(row); err != nil {
			return nil, err
		}
	}
	if err := recordAudit(req, current, attempt, "success"); err != nil {
		return nil, err
	}
	return attempt, nil
}

func recordAudit(req SegmentRequest, current *model.WorkflowSegment, attempt *model.SegmentAttempt, result string) error {
	action := req.Action
	if req.Reason == ReasonTimeout {
		action = ReasonTimeout
	}
	meta := map[string]string{
		"segment_id": strconv.FormatInt(current.ID, 10),
	}
	if attempt != nil {
		meta["attempt"] = strconv.Itoa(attempt.Number)
	}
	if req.Reason != "" {
		meta["reason"] = req.Reason
	}
	repoID := int64(0)
	if req.Pipeline != nil {
		repoID = req.Pipeline.RepoID
	}
	return req.Store.AuditCreate(&model.AuditEvent{
		Created:     req.Now.Unix(),
		ActorUserID: req.UserID,
		Action:      action,
		RepoID:      repoID,
		ObjectType:  "segment",
		ObjectID:    current.ID,
		Result:      result,
		Meta:        meta,
	})
}

func saveAttempt(req SegmentRequest, current *model.WorkflowSegment) (*model.SegmentAttempt, error) {
	state := current.State
	unix := req.Now.Unix()
	if req.Action == ActionCancel && current.Attempt > 0 {
		attempts, err := req.Store.AttemptList(current.ID)
		if err != nil {
			return nil, err
		}
		for _, attempt := range attempts {
			if attempt.Number != current.Attempt {
				continue
			}
			attempt.State = model.SegmentStateCanceled
			attempt.Finished = unix
			if err := req.Store.AttemptUpdate(attempt); err != nil {
				return nil, err
			}
			return attempt, nil
		}
	}
	attempt := &model.SegmentAttempt{
		SegmentID: current.ID,
		Number:    current.Attempt,
		State:     state,
		Started:   unix,
	}
	if req.Action != ActionCancel {
		attempt.IdempotencyKey = req.Key
		attempt.RequestHash = requestHash(req.Action, req.Inputs)
	}
	if state != model.SegmentStateQueued && state != model.SegmentStateRunning {
		attempt.Finished = unix
	}
	if err := req.Store.AttemptCreate(attempt); err != nil {
		return nil, err
	}
	return attempt, nil
}

func requireKey(action, key string, state model.SegmentState) error {
	if key != "" {
		if len(key) > 200 {
			return statusErr(http.StatusBadRequest, "Idempotency-Key is too long")
		}
		return nil
	}
	switch state {
	case model.SegmentStateWaiting:
		return statusErr(http.StatusBadRequest, "Idempotency-Key is required")
	case model.SegmentStateQueued, model.SegmentStateRunning, model.SegmentStateSuccess:
		return statusErr(http.StatusConflict, "idempotency key is required")
	case model.SegmentStateFailure, model.SegmentStateError:
		if action == ActionRetry {
			return statusErr(http.StatusBadRequest, "Idempotency-Key is required")
		}
		return statusErr(http.StatusConflict, "segment is not waiting")
	default:
		return statusErr(http.StatusConflict, "segment is not waiting")
	}
}

func dependenciesSatisfied(current *model.WorkflowSegment, rows []*model.WorkflowSegment) bool {
	byPosition := indexSegments(rows)
	for _, dep := range current.DependsOn {
		parent := byPosition[dep]
		if parent == nil {
			return false
		}
		if parent.State != model.SegmentStateSuccess && parent.State != model.SegmentStateSkipped {
			return false
		}
	}
	return true
}

func workflowRows(all []*model.WorkflowSegment, segmentID int64) (*model.WorkflowSegment, []*model.WorkflowSegment) {
	var current *model.WorkflowSegment
	for _, row := range all {
		if row != nil && row.ID == segmentID {
			current = row
			break
		}
	}
	if current == nil {
		return nil, nil
	}
	rows := make([]*model.WorkflowSegment, 0)
	for _, row := range all {
		if row != nil && row.WorkflowID == current.WorkflowID {
			rows = append(rows, row)
		}
	}
	return current, rows
}

func stampRows(rows []*model.WorkflowSegment, now time.Time) {
	unix := now.Unix()
	for _, row := range rows {
		if row == nil {
			continue
		}
		StampWaiting(row, now)
		switch row.State {
		case model.SegmentStateQueued, model.SegmentStateRunning:
			if row.Started == 0 {
				row.Started = unix
			}
		case model.SegmentStateSuccess, model.SegmentStateFailure, model.SegmentStateError, model.SegmentStateSkipped, model.SegmentStateCanceled:
			if row.Finished == 0 {
				row.Finished = unix
			}
		}
	}
}

func tasksForNewAgents(req SegmentRequest, rows []*model.WorkflowSegment, before map[int64]model.SegmentState, playedID int64, stored, secrets map[string]string) ([]*model.Task, error) {
	if req.Publish == nil {
		return nil, nil
	}
	var queued []*model.WorkflowSegment
	for _, row := range rows {
		if row == nil || row.State != model.SegmentStateQueued || before[row.ID] == model.SegmentStateQueued {
			continue
		}
		if segmentNeedsAgent(row) {
			queued = append(queued, row)
		}
	}
	if len(queued) == 0 {
		return nil, nil
	}
	tasks := make([]*model.Task, 0, len(queued))
	for _, row := range queued {
		env := map[string]string{}
		secretEnv := map[string]string{}
		if row.ID == playedID {
			env = stored
			secretEnv = secrets
		}
		task, err := taskForSegment(req.Store, req.Repo, req.Org, req.Pipeline, rows, row, env, secretEnv)
		if err != nil {
			return nil, statusErr(http.StatusConflict, "%s", err.Error())
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func markQueueError(store store.Store, rows []*model.WorkflowSegment, before map[int64]model.SegmentState, cause error) error {
	for _, row := range rows {
		if row == nil || before[row.ID] == model.SegmentStateQueued || row.State != model.SegmentStateQueued {
			continue
		}
		row.State = model.SegmentStateError
		row.Error = "segment could not be queued"
		row.Finished = time.Now().Unix()
		if err := store.SegmentUpdate(row); err != nil {
			return err
		}
	}
	return cause
}

func cancelTaskIDs(rows []*model.WorkflowSegment, before map[int64]model.SegmentState) []string {
	var ids []string
	for _, row := range rows {
		if row == nil || row.Attempt < 1 || row.State != model.SegmentStateCanceled {
			continue
		}
		prev := before[row.ID]
		if prev != model.SegmentStateQueued && prev != model.SegmentStateRunning {
			continue
		}
		ids = append(ids, model.SegmentTaskID(row.WorkflowID, row.ID, row.Attempt))
	}
	return ids
}

func segmentNeedsAgent(row *model.WorkflowSegment) bool {
	if row == nil || row.Kind == model.SegmentKindApproval {
		return false
	}
	return len(row.StepNames) > 0
}

// ReconcilePipeline sets the pipeline status from its segments.
// An optional segment that is still waiting does not keep the pipeline pending.
func ReconcilePipeline(store store.Store, pipeline *model.Pipeline, now time.Time) error {
	if pipeline == nil {
		return nil
	}
	switch pipeline.Status {
	case "", model.StatusCreated, model.StatusPending, model.StatusRunning:
	default:
		return nil
	}
	rows, err := store.SegmentListByPipeline(pipeline.ID)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	next, terminal := segmentPipelineStatus(rows)
	if pipeline.Status == next {
		return nil
	}
	pipeline.Status = next
	if terminal && pipeline.Finished == 0 {
		pipeline.Finished = now.Unix()
	}
	return store.UpdatePipeline(pipeline)
}

func segmentPipelineStatus(rows []*model.WorkflowSegment) (model.StatusValue, bool) {
	var running, queued, blocked, failed, canceled bool
	for _, row := range rows {
		if row == nil {
			continue
		}
		optional := row.Optional && !row.Blocking
		switch row.State {
		case model.SegmentStateRunning:
			running = true
		case model.SegmentStateQueued:
			queued = true
		case model.SegmentStatePending, model.SegmentStateWaiting:
			if !optional {
				blocked = true
			}
		case model.SegmentStateFailure, model.SegmentStateError:
			if !optional {
				failed = true
			}
		case model.SegmentStateCanceled:
			if !optional {
				canceled = true
			}
		}
	}
	switch {
	case running:
		return model.StatusRunning, false
	case queued || blocked:
		return model.StatusPending, false
	case failed:
		return model.StatusFailure, true
	case canceled:
		return model.StatusCanceled, true
	default:
		return model.StatusSuccess, true
	}
}

func syncSkippedSteps(store store.Store, pipeline *model.Pipeline, now time.Time) error {
	if pipeline == nil {
		return nil
	}
	tree, err := store.WorkflowGetTree(pipeline)
	if err != nil {
		return err
	}
	rows, err := store.SegmentListByPipeline(pipeline.ID)
	if err != nil {
		return err
	}
	for _, workflow := range tree {
		if workflow == nil {
			continue
		}
		for _, step := range workflow.Children {
			if step == nil || step.State != model.StatusPending {
				continue
			}
			segment := segmentForStep(rows, workflow.ID, step.Name)
			if segment == nil {
				continue
			}
			var status model.StatusValue
			switch segment.State {
			case model.SegmentStateSkipped:
				status = model.StatusSkipped
			case model.SegmentStateCanceled:
				status = model.StatusCanceled
			default:
				continue
			}
			if _, err := UpdateStepToStatusSkipped(store, *step, now.Unix(), status); err != nil {
				return err
			}
		}
	}
	return nil
}

func segmentForStep(rows []*model.WorkflowSegment, workflowID int64, name string) *model.WorkflowSegment {
	for _, row := range rows {
		if row == nil || row.WorkflowID != workflowID {
			continue
		}
		for _, stepName := range row.StepNames {
			if stepName == name {
				return row
			}
		}
	}
	return nil
}

// ExpireWaiting closes waits whose deadline has passed. It does not queue them.
func ExpireWaiting(store store.Store, now time.Time) (int, error) {
	waiting, err := store.SegmentListByState(model.SegmentStateWaiting)
	if err != nil {
		return 0, err
	}
	expired := 0
	for _, row := range waiting {
		if row == nil || row.TimeoutAt == 0 || row.TimeoutAt > now.Unix() {
			continue
		}
		pipeline, err := store.GetPipeline(row.PipelineID)
		if err != nil {
			return expired, err
		}
		if _, err := SegmentAction(context.Background(), SegmentRequest{
			Store:     store,
			Pipeline:  pipeline,
			SegmentID: row.ID,
			Action:    ActionCancel,
			Reason:    ReasonTimeout,
			Now:       now,
		}); err != nil {
			return expired, err
		}
		expired++
	}
	return expired, nil
}

// ExpirePipeline closes expired waits of one pipeline. The segment list is read
// again by the caller, so a timed-out wait is already canceled in that response.
func ExpirePipeline(store store.Store, pipeline *model.Pipeline, now time.Time) error {
	if pipeline == nil {
		return nil
	}
	rows, err := store.SegmentListByPipeline(pipeline.ID)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row == nil || row.TimeoutAt == 0 || row.TimeoutAt > now.Unix() {
			continue
		}
		fresh, err := store.SegmentGet(row.ID)
		if err != nil {
			return err
		}
		if fresh.State != model.SegmentStateWaiting {
			continue
		}
		if _, err := SegmentAction(context.Background(), SegmentRequest{
			Store:     store,
			Pipeline:  pipeline,
			SegmentID: row.ID,
			Action:    ActionCancel,
			Reason:    ReasonTimeout,
			Now:       now,
		}); err != nil {
			return err
		}
	}
	return nil
}
