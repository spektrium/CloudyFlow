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

package rpc

import (
	"context"
	"errors"
	"time"

	"github.com/rs/zerolog/log"

	"go.woodpecker-ci.org/woodpecker/v3/rpc"
	"go.woodpecker-ci.org/woodpecker/v3/server"
	"go.woodpecker-ci.org/woodpecker/v3/server/logging"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/pipeline"
)

// settleOpenSegment records a finished segment task.
// stop is true when the workflow still has a later segment, so the caller
// must not mark the workflow or the pipeline finished.
func (s *RPC) settleOpenSegment(c context.Context, taskID string, workflow *model.Workflow, currentPipeline *model.Pipeline, repo *model.Repo, agent *model.Agent, state *rpc.WorkflowState) (stop bool, err error) {
	_, segmentID, _, ok := model.ParseSegmentTask(taskID)
	if !ok || state.Canceled {
		return false, nil
	}

	all, err := s.store.SegmentListByPipeline(currentPipeline.ID)
	if err != nil {
		return false, err
	}
	rows := make([]*model.WorkflowSegment, 0)
	for _, row := range all {
		if row.WorkflowID == workflow.ID {
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 {
		return false, nil
	}

	outcome := model.SegmentStateSuccess
	for _, step := range workflow.Children {
		if stepInSegment(step, rows, segmentID) && step.Failing() {
			outcome = model.SegmentStateFailure
		}
	}
	if pipeline.WorkspaceFailure(state.Error) {
		outcome = model.SegmentStateError
	} else if state.Error != "" {
		outcome = model.SegmentStateFailure
	}
	outcome, workspaceErr, err := pipeline.RecordWorkspace(c, server.Config.Services.Objects, rows, segmentID, outcome)
	if err != nil {
		return false, err
	}
	if outcome == model.SegmentStateError && state.Error == "" {
		state.Error = workspaceErr
	}

	result, err := pipeline.FinishSegment(rows, segmentID, outcome)
	if err != nil {
		return false, err
	}
	for _, row := range result.Updated {
		pipeline.StampWaiting(row, time.Now())
		if err := s.store.SegmentUpdate(row); err != nil {
			return false, err
		}
	}
	if result.WorkflowDone {
		if result.Failure && state.Error == "" {
			state.Error = "segment failed"
		}
		return false, nil
	}

	s.completeChildrenExcept(workflow, state.Finished, result.KeepSteps)
	workflow.State = model.StatusPending
	workflow.Finished = 0
	if err := s.store.WorkflowUpdate(workflow); err != nil {
		return false, err
	}
	if err := s.scheduler.Done(c, taskID, model.StatusSuccess); err != nil {
		log.Error().Err(err).Msg("queue.Done: cannot ack segment")
	}

	currentPipeline.Workflows, err = s.store.WorkflowGetTree(currentPipeline)
	if err != nil {
		return false, err
	}
	running := false
	for _, item := range currentPipeline.Workflows {
		if item.State == model.StatusRunning {
			running = true
			break
		}
	}
	if !running && currentPipeline.Status == model.StatusRunning {
		currentPipeline.Status = model.StatusPending
		if err := s.store.UpdatePipeline(currentPipeline); err != nil {
			return false, err
		}
	}

	s.updateForgeStatus(c, repo, currentPipeline, workflow)
	if err := s.scheduler.PublishPipelineEvent(c, repo, currentPipeline); err != nil {
		return false, err
	}
	s.closeStepLogs(c, workflow, result.KeepSteps)
	return true, s.updateAgentLastWork(agent)
}

func stepInSegment(step *model.Step, rows []*model.WorkflowSegment, segmentID int64) bool {
	if step == nil {
		return false
	}
	for _, row := range rows {
		if row.ID != segmentID {
			continue
		}
		for _, name := range row.StepNames {
			if name == step.Name {
				return true
			}
		}
	}
	return false
}

func (s *RPC) completeChildrenExcept(workflow *model.Workflow, finished int64, keep map[string]struct{}) {
	for _, child := range workflow.Children {
		if _, held := keep[child.Name]; held || !child.Running() {
			continue
		}
		updated, err := pipeline.UpdateStepToStatusSkipped(s.store, *child, finished, model.StatusKilled)
		if err != nil {
			log.Error().Err(err).Msgf("done: cannot update step_id %d child state", child.ID)
			continue
		}
		child.State = updated.State
		child.Finished = updated.Finished
	}
}

func (s *RPC) closeStepLogs(c context.Context, workflow *model.Workflow, keep map[string]struct{}) {
	go func() {
		for _, step := range workflow.Children {
			if _, held := keep[step.Name]; held || step.State == model.StatusSkipped {
				continue
			}
			if err := s.logger.Close(c, step.ID); err != nil && !errors.Is(err, logging.ErrNotFound) {
				log.Error().Err(err).Msgf("done: cannot close log stream for step %d", step.ID)
			}
		}
	}()
}
