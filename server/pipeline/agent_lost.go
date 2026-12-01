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
	"errors"
	"strconv"
	"time"

	"github.com/rs/zerolog/log"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
	"go.woodpecker-ci.org/woodpecker/v3/server/store/types"
)

// AgentLostMessage is stored on the segment when commands already started
// and the agent disappeared. The command may have finished on that agent.
const AgentLostMessage = "the agent disappeared after commands had started; the command may have finished, so this attempt is not run again"

// RerunExpired reports whether an expired lease may queue the same attempt again.
// A segment that started with play after a manual boundary, and whose commands
// already started, must not run those commands a second time.
func RerunExpired(segment *model.WorkflowSegment, rows []*model.WorkflowSegment, startedCommands bool) bool {
	if segment == nil || !startedCommands {
		return true
	}
	return !afterManualBoundary(segment, rows)
}

// CloseLostAgents records error for running or queued attempts that must not
// run again. Waiting segments are left untouched and are not queued.
// The same function runs when the server process starts.
func CloseLostAgents(s store.Store, now time.Time) (int, error) {
	if now.IsZero() {
		now = time.Now()
	}
	closed := 0
	for _, state := range []model.SegmentState{model.SegmentStateRunning, model.SegmentStateQueued} {
		rows, err := s.SegmentListByState(state)
		if err != nil {
			return closed, err
		}
		for _, row := range rows {
			if row == nil {
				continue
			}
			did, err := closeLostSegment(s, row.ID, now)
			if err != nil {
				return closed, err
			}
			if did {
				closed++
			}
		}
	}
	return closed, nil
}

// KeepExpiredTask is the queue lease policy. True lets the existing lease path
// queue the task again. A plain workflow task always returns true.
func KeepExpiredTask(s store.Store, task *model.Task, now time.Time) bool {
	if task == nil {
		return true
	}
	_, segmentID, _, ok := model.ParseSegmentTask(task.ID)
	if !ok {
		return true
	}
	closed, err := closeLostSegment(s, segmentID, now)
	if err != nil {
		log.Error().Err(err).Str("task", task.ID).Msg("could not record a lost agent")
		return false
	}
	if closed {
		return false
	}
	row, err := s.SegmentGet(segmentID)
	if errors.Is(err, types.ErrRecordNotExist) {
		return true
	}
	if err != nil || row == nil {
		log.Error().Err(err).Str("task", task.ID).Msg("could not read the segment of an expired task")
		return false
	}
	if row.State == model.SegmentStateRunning || row.State == model.SegmentStateQueued {
		return true
	}
	dropTask(s, task.ID)
	return false
}

// NoteCommandsStarted records that a user step of this attempt has started.
// A later lost agent then refuses to run the same attempt again.
func NoteCommandsStarted(s store.Store, segmentID int64, attempt int, stepName string) error {
	if segmentID == 0 || attempt < 1 || stepName == "" {
		return nil
	}
	row, err := s.SegmentGet(segmentID)
	if errors.Is(err, types.ErrRecordNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !stepListed(row.StepNames, stepName) {
		return nil
	}
	attempts, err := s.AttemptList(segmentID)
	if err != nil {
		return err
	}
	for _, item := range attempts {
		if item == nil || item.Number != attempt || item.StartedCommands {
			continue
		}
		item.StartedCommands = true
		return s.AttemptUpdate(item)
	}
	return nil
}

func closeLostSegment(s store.Store, segmentID int64, now time.Time) (bool, error) {
	if now.IsZero() {
		now = time.Now()
	}
	current, err := s.SegmentGet(segmentID)
	if errors.Is(err, types.ErrRecordNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if current == nil || (current.State != model.SegmentStateRunning && current.State != model.SegmentStateQueued) {
		return false, nil
	}
	rows, err := s.SegmentListByPipeline(current.PipelineID)
	if err != nil {
		return false, err
	}
	live, err := findSegment(rows, segmentID)
	if err != nil {
		return false, err
	}
	if live.State != model.SegmentStateRunning && live.State != model.SegmentStateQueued {
		return false, nil
	}
	attempt, err := attemptByNumber(s, live.ID, live.Attempt)
	if err != nil {
		return false, err
	}
	started := attempt != nil && attempt.StartedCommands
	if RerunExpired(live, rows, started) {
		return false, nil
	}
	result, err := FinishSegment(rows, live.ID, model.SegmentStateError)
	if err != nil {
		return false, err
	}
	live.Reason = ReasonAgentLost
	live.Error = AgentLostMessage
	live.Finished = now.Unix()
	for _, row := range result.Updated {
		if err := s.SegmentUpdate(row); err != nil {
			return false, err
		}
	}
	if attempt != nil {
		attempt.State = model.SegmentStateError
		attempt.Finished = now.Unix()
		if err := s.AttemptUpdate(attempt); err != nil {
			return false, err
		}
	}
	dropTask(s, model.SegmentTaskID(live.WorkflowID, live.ID, live.Attempt))
	pipeline, err := s.GetPipeline(live.PipelineID)
	if errors.Is(err, types.ErrRecordNotExist) {
		pipeline = nil
	} else if err != nil {
		return false, err
	}
	repoID := int64(0)
	if pipeline != nil {
		repoID = pipeline.RepoID
		if err := ReconcilePipeline(s, pipeline, now); err != nil {
			return false, err
		}
	}
	number := live.Attempt
	if attempt != nil {
		number = attempt.Number
	}
	if err := s.AuditCreate(&model.AuditEvent{
		Created:    now.Unix(),
		Action:     ReasonAgentLost,
		RepoID:     repoID,
		ObjectType: "segment",
		ObjectID:   live.ID,
		Result:     "success",
		Meta: map[string]string{
			"segment_id": strconv.FormatInt(live.ID, 10),
			"attempt":    strconv.Itoa(number),
			"reason":     ReasonAgentLost,
		},
	}); err != nil {
		return false, err
	}
	return true, nil
}

func attemptByNumber(s store.Store, segmentID int64, number int) (*model.SegmentAttempt, error) {
	if number < 1 {
		return nil, nil
	}
	attempts, err := s.AttemptList(segmentID)
	if err != nil {
		return nil, err
	}
	for _, item := range attempts {
		if item != nil && item.Number == number {
			return item, nil
		}
	}
	return nil, nil
}

func dropTask(s store.Store, id string) {
	if id == "" {
		return
	}
	if err := s.TaskDelete(id); err != nil && !errors.Is(err, types.ErrRecordNotExist) {
		log.Error().Err(err).Str("task", id).Msg("could not delete the task of a lost agent")
	}
}

func stepListed(names []string, stepName string) bool {
	for _, name := range names {
		if name == stepName {
			return true
		}
	}
	return false
}

func afterManualBoundary(segment *model.WorkflowSegment, rows []*model.WorkflowSegment) bool {
	if segment == nil {
		return false
	}
	if segment.Kind == model.SegmentKindManual || segment.Kind == model.SegmentKindApproval {
		return true
	}
	byPosition := map[int]*model.WorkflowSegment{}
	for _, row := range rows {
		if row != nil {
			byPosition[row.Position] = row
		}
	}
	seen := map[int]bool{}
	var walk func(position int) bool
	walk = func(position int) bool {
		if seen[position] {
			return false
		}
		seen[position] = true
		parent := byPosition[position]
		if parent == nil {
			return false
		}
		if parent.Kind == model.SegmentKindManual || parent.Kind == model.SegmentKindApproval {
			return true
		}
		for _, dep := range parent.DependsOn {
			if walk(dep) {
				return true
			}
		}
		return false
	}
	for _, dep := range segment.DependsOn {
		if walk(dep) {
			return true
		}
	}
	return false
}
