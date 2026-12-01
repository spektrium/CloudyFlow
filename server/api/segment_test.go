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

//go:build test

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/pipeline"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
)

func TestSegmentPlaySkipCancelAndTimeout(t *testing.T) {
	s := newTestStore(t)

	t.Run("blocking manual stays pending until play and does not succeed the pipeline", func(t *testing.T) {
		repo, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindAuto, State: model.SegmentStateSuccess, Blocking: true, StepNames: []string{"plan"}},
			{Position: 1, Kind: model.SegmentKindApproval, State: model.SegmentStateWaiting, Blocking: true, DependsOn: []int{0}, StepNames: []string{"approve"}, Message: "Применить план?"},
			{Position: 2, Kind: model.SegmentKindAuto, State: model.SegmentStatePending, Blocking: true, DependsOn: []int{1}, StepNames: []string{"deploy"}},
		})
		rec := getSegments(t, s, repo, pl)
		require.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, model.StatusPending, reloadPipeline(t, s, pl.ID).Status)
		assert.Equal(t, model.SegmentStatePending, segmentByPosition(t, s, pl.ID, 2).State)

		blockedSkip := callSegment(t, s, repo, pl, true, strItoa(rows[1].ID), "skip-blocking", nil, SkipSegment)
		assert.Equal(t, http.StatusBadRequest, blockedSkip.Code, blockedSkip.Body.String())
		assert.Equal(t, model.SegmentStateWaiting, segmentByPosition(t, s, pl.ID, 1).State)

		played := callSegment(t, s, repo, pl, true, strItoa(rows[1].ID), "play-1", map[string]any{}, PlaySegment)
		require.Equal(t, http.StatusOK, played.Code, played.Body.String())
		again := callSegment(t, s, repo, pl, true, strItoa(rows[1].ID), "play-1", map[string]any{}, PlaySegment)
		require.Equal(t, http.StatusOK, again.Code, again.Body.String())
		assert.Equal(t, played.Body.String(), again.Body.String())

		attempts, err := s.AttemptList(rows[1].ID)
		require.NoError(t, err)
		require.Len(t, attempts, 1)
		assert.Equal(t, model.SegmentStateSuccess, attempts[0].State)

		conflict := callSegment(t, s, repo, pl, true, strItoa(rows[1].ID), "play-2", map[string]any{}, PlaySegment)
		assert.Equal(t, http.StatusConflict, conflict.Code)
		missing := callSegment(t, s, repo, pl, true, strItoa(rows[1].ID), "", map[string]any{}, PlaySegment)
		assert.Equal(t, http.StatusConflict, missing.Code)

		assert.Equal(t, model.SegmentStateQueued, segmentByPosition(t, s, pl.ID, 2).State)
		assert.Equal(t, model.StatusPending, reloadPipeline(t, s, pl.ID).Status)
		assert.NotContains(t, played.Body.String(), "Idempotency")
	})

	t.Run("optional manual does not block pipeline success", func(t *testing.T) {
		repo, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindAuto, State: model.SegmentStateSuccess, Blocking: true, StepNames: []string{"test"}},
			{Position: 1, Kind: model.SegmentKindManual, State: model.SegmentStateWaiting, Optional: true, DependsOn: []int{0}, StepNames: []string{"benchmark"}},
		})
		rec := getSegments(t, s, repo, pl)
		require.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, model.StatusSuccess, reloadPipeline(t, s, pl.ID).Status)
		assert.Equal(t, model.SegmentStateWaiting, segmentByPosition(t, s, pl.ID, 1).State)

		skipped := callSegment(t, s, repo, pl, true, strItoa(rows[1].ID), "skip-1", nil, SkipSegment)
		require.Equal(t, http.StatusOK, skipped.Code, skipped.Body.String())
		assert.Equal(t, model.SegmentStateSkipped, segmentByPosition(t, s, pl.ID, 1).State)
		assert.Equal(t, model.StatusSuccess, reloadPipeline(t, s, pl.ID).Status)
	})

	t.Run("protected play is rejected for a non-admin", func(t *testing.T) {
		repo, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindApproval, State: model.SegmentStateWaiting, Blocking: true, Protected: true, StepNames: []string{"approve"}},
		})
		denied := callSegment(t, s, repo, pl, false, strItoa(rows[0].ID), "protected", nil, PlaySegment)
		assert.Equal(t, http.StatusForbidden, denied.Code)
		attempts, err := s.AttemptList(rows[0].ID)
		require.NoError(t, err)
		assert.Empty(t, attempts)
		deniedEvents, err := s.AuditList(repo.ID)
		require.NoError(t, err)
		require.Len(t, deniedEvents, 1)
		assert.Equal(t, "play", deniedEvents[0].Action)
		assert.Equal(t, "denied", deniedEvents[0].Result)
		assert.Equal(t, int64(7), deniedEvents[0].ActorUserID)

		allowed := callSegment(t, s, repo, pl, true, strItoa(rows[0].ID), "protected", nil, PlaySegment)
		require.Equal(t, http.StatusOK, allowed.Code, allowed.Body.String())
		assert.Equal(t, model.SegmentStateSuccess, segmentByPosition(t, s, pl.ID, 0).State)
	})

	t.Run("waiting segment is not queued by a read or a restart", func(t *testing.T) {
		repo, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindApproval, State: model.SegmentStateWaiting, Blocking: true, StepNames: []string{"approve"}},
		})
		rec := getSegments(t, s, repo, pl)
		require.Equal(t, http.StatusOK, rec.Code)
		got := segmentByPosition(t, s, pl.ID, 0)
		assert.Equal(t, model.SegmentStateWaiting, got.State)
		assert.Zero(t, got.Attempt)
		attempts, err := s.AttemptList(rows[0].ID)
		require.NoError(t, err)
		assert.Empty(t, attempts)
		assert.Equal(t, []*model.WorkflowSegment{got}, model.WaitingSegments([]*model.WorkflowSegment{got}))
	})

	t.Run("play cannot bypass required needs", func(t *testing.T) {
		repo, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindAuto, State: model.SegmentStatePending, Blocking: true, StepNames: []string{"plan"}},
			{Position: 1, Kind: model.SegmentKindApproval, State: model.SegmentStateWaiting, Blocking: true, DependsOn: []int{0}, StepNames: []string{"approve"}},
		})
		rec := callSegment(t, s, repo, pl, true, strItoa(rows[1].ID), "needs", nil, PlaySegment)
		assert.Equal(t, http.StatusConflict, rec.Code)
		assert.Contains(t, rec.Body.String(), "needs")
		attempts, err := s.AttemptList(rows[1].ID)
		require.NoError(t, err)
		assert.Empty(t, attempts)
		assert.Equal(t, model.SegmentStateWaiting, segmentByPosition(t, s, pl.ID, 1).State)
	})

	t.Run("cancel and timeout close the wait and its dependents", func(t *testing.T) {
		repo, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindApproval, State: model.SegmentStateWaiting, Blocking: true, StepNames: []string{"approve"}},
			{Position: 1, Kind: model.SegmentKindAuto, State: model.SegmentStatePending, Blocking: true, DependsOn: []int{0}, StepNames: []string{"deploy"}},
		})
		rec := callSegment(t, s, repo, pl, true, strItoa(rows[0].ID), "", nil, CancelSegment)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, model.SegmentStateCanceled, segmentByPosition(t, s, pl.ID, 0).State)
		assert.Equal(t, "canceled", segmentByPosition(t, s, pl.ID, 0).Reason)
		assert.Equal(t, model.SegmentStateCanceled, segmentByPosition(t, s, pl.ID, 1).State)
		assert.Equal(t, model.StatusCanceled, reloadPipeline(t, s, pl.ID).Status)

		repo, pl, rows = seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindApproval, State: model.SegmentStateWaiting, Blocking: true, TimeoutAt: time.Now().Add(-time.Minute).Unix(), StepNames: []string{"approve"}},
			{Position: 1, Kind: model.SegmentKindAuto, State: model.SegmentStatePending, Blocking: true, DependsOn: []int{0}, StepNames: []string{"deploy"}},
			{Position: 2, Kind: model.SegmentKindManual, State: model.SegmentStateWaiting, Optional: true, StepNames: []string{"docs"}},
		})
		rec = getSegments(t, s, repo, pl)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, model.SegmentStateCanceled, segmentByPosition(t, s, pl.ID, 0).State)
		assert.Equal(t, "timeout", segmentByPosition(t, s, pl.ID, 0).Reason)
		assert.Equal(t, model.SegmentStateCanceled, segmentByPosition(t, s, pl.ID, 1).State)
		assert.Equal(t, model.SegmentStateWaiting, segmentByPosition(t, s, pl.ID, 2).State)
		assert.NotContains(t, rec.Body.String(), "timed_out")
		events, err := s.AuditList(repo.ID)
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Equal(t, "timeout", events[0].Action)
		assert.Equal(t, "success", events[0].Result)
		assert.Zero(t, events[0].ActorUserID)
	})

	t.Run("typed inputs keep secrets out of the response and the decision", func(t *testing.T) {
		repo, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindApproval, State: model.SegmentStateWaiting, Blocking: true, StepNames: []string{"approve"}, Inputs: []model.SegmentInput{
				{Name: "environment", Type: "select", Required: true, Options: []string{"staging", "prod"}},
				{Name: "token", Type: "secret", Required: true},
			}},
		})
		bad := callSegment(t, s, repo, pl, true, strItoa(rows[0].ID), "inputs", map[string]any{
			"inputs": map[string]string{"environment": "nope", "token": "s3cr3t-token"},
		}, PlaySegment)
		assert.Equal(t, http.StatusBadRequest, bad.Code)
		attempts, err := s.AttemptList(rows[0].ID)
		require.NoError(t, err)
		assert.Empty(t, attempts)

		body := map[string]any{"inputs": map[string]string{"environment": "staging", "token": "s3cr3t-token"}}
		played := callSegment(t, s, repo, pl, true, strItoa(rows[0].ID), "inputs", body, PlaySegment)
		require.Equal(t, http.StatusOK, played.Code, played.Body.String())
		same := callSegment(t, s, repo, pl, true, strItoa(rows[0].ID), "inputs", body, PlaySegment)
		assert.Equal(t, played.Body.String(), same.Body.String())
		other := callSegment(t, s, repo, pl, true, strItoa(rows[0].ID), "inputs", map[string]any{
			"inputs": map[string]string{"environment": "prod", "token": "other-secret"},
		}, PlaySegment)
		assert.Equal(t, http.StatusConflict, other.Code)

		listed := getSegments(t, s, repo, pl)
		require.Equal(t, http.StatusOK, listed.Code)
		assert.Contains(t, listed.Body.String(), `"type":"secret"`)
		assert.NotContains(t, listed.Body.String(), "s3cr3t-token")
		assert.NotContains(t, played.Body.String(), "s3cr3t-token")
		decisions, err := s.DecisionList(rows[0].ID)
		require.NoError(t, err)
		require.NotEmpty(t, decisions)
		assert.Equal(t, "staging", decisions[0].InputValues["environment"])
		_, ok := decisions[0].InputValues["token"]
		assert.False(t, ok)
		events, err := s.AuditList(repo.ID)
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Equal(t, "play", events[0].Action)
		raw, err := json.Marshal(events[0])
		require.NoError(t, err)
		assert.NotContains(t, string(raw), "s3cr3t-token")
		attempts, err = s.AttemptList(rows[0].ID)
		require.NoError(t, err)
		assert.Len(t, attempts, 1)
	})

	t.Run("retry keeps the failed attempt and queues another", func(t *testing.T) {
		repo, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindManual, State: model.SegmentStateFailure, Blocking: true, Attempt: 1, StepNames: []string{"deploy"}},
		})
		require.NoError(t, s.AttemptCreate(&model.SegmentAttempt{
			SegmentID: rows[0].ID, Number: 1, State: model.SegmentStateFailure, IdempotencyKey: "first", RequestHash: "first",
		}))
		rec := callSegment(t, s, repo, pl, true, strItoa(rows[0].ID), "retry-1", nil, RetrySegment)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		attempts, err := s.AttemptList(rows[0].ID)
		require.NoError(t, err)
		require.Len(t, attempts, 2)
		assert.Equal(t, model.SegmentStateFailure, attempts[0].State)
		assert.Equal(t, 2, attempts[1].Number)
		assert.Equal(t, model.SegmentStateQueued, attempts[1].State)
		assert.Equal(t, model.SegmentStateQueued, segmentByPosition(t, s, pl.ID, 0).State)
	})
}

var segmentFixtures int

func TestSegmentRestartAndLostAgent(t *testing.T) {
	s := newTestStore(t)
	now := time.Unix(1_800_000_000, 0)

	t.Run("startup leaves a waiting segment unqueued", func(t *testing.T) {
		repo, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindApproval, State: model.SegmentStateWaiting, Blocking: true, StepNames: []string{"approve"}},
		})
		startupSegments(t, s, now)
		rec := getSegments(t, s, repo, pl)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"state":"waiting"`)
		got := segmentByPosition(t, s, pl.ID, 0)
		assert.Equal(t, model.SegmentStateWaiting, got.State)
		assert.Zero(t, got.Attempt)
		attempts, err := s.AttemptList(rows[0].ID)
		require.NoError(t, err)
		assert.Empty(t, attempts)
		tasks, err := s.TaskList()
		require.NoError(t, err)
		for _, task := range tasks {
			assert.NotEqual(t, model.SegmentTaskID(rows[0].WorkflowID, rows[0].ID, 1), task.ID)
		}
		assert.NotEqual(t, model.StatusSuccess, reloadPipeline(t, s, pl.ID).Status)
	})

	t.Run("an automatic segment keeps the lease path and is not marked success", func(t *testing.T) {
		_, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindAuto, State: model.SegmentStateRunning, Blocking: true, Attempt: 1, StepNames: []string{"plan"}},
		})
		pl.Status = model.StatusRunning
		require.NoError(t, s.UpdatePipeline(pl))
		require.NoError(t, s.AttemptCreate(&model.SegmentAttempt{
			SegmentID: rows[0].ID, Number: 1, State: model.SegmentStateRunning,
		}))
		require.NoError(t, pipeline.NoteCommandsStarted(s, rows[0].ID, 1, "plan"))
		taskID := model.SegmentTaskID(rows[0].WorkflowID, rows[0].ID, 1)
		require.NoError(t, s.TaskInsert(&model.Task{ID: taskID, PipelineID: pl.ID, AgentID: 4}))
		startupSegments(t, s, now)
		got := segmentByPosition(t, s, pl.ID, 0)
		assert.Equal(t, model.SegmentStateRunning, got.State)
		assert.NotEqual(t, model.StatusSuccess, reloadPipeline(t, s, pl.ID).Status)
		tasks, err := s.TaskList()
		require.NoError(t, err)
		assert.Contains(t, taskIDs(tasks), taskID)
		assert.True(t, pipeline.KeepExpiredTask(s, &model.Task{ID: taskID}, now))
	})

	t.Run("commands that already started after approval are not run again", func(t *testing.T) {
		repo, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindApproval, State: model.SegmentStateSuccess, Blocking: true, StepNames: []string{"approve"}},
			{Position: 1, Kind: model.SegmentKindAuto, State: model.SegmentStateRunning, Blocking: true, Attempt: 1, DependsOn: []int{0}, StepNames: []string{"deploy"}},
			{Position: 2, Kind: model.SegmentKindAuto, State: model.SegmentStatePending, Blocking: true, DependsOn: []int{1}, StepNames: []string{"notify"}},
		})
		pl.Status = model.StatusRunning
		require.NoError(t, s.UpdatePipeline(pl))
		require.NoError(t, s.AttemptCreate(&model.SegmentAttempt{
			SegmentID: rows[1].ID, Number: 1, State: model.SegmentStateRunning,
		}))
		require.NoError(t, pipeline.NoteCommandsStarted(s, rows[1].ID, 1, "clone"))
		require.NoError(t, pipeline.NoteCommandsStarted(s, rows[1].ID, 1, "deploy"))
		taskID := model.SegmentTaskID(rows[1].WorkflowID, rows[1].ID, 1)
		require.NoError(t, s.TaskInsert(&model.Task{ID: taskID, PipelineID: pl.ID, AgentID: 4}))

		assert.False(t, pipeline.KeepExpiredTask(s, &model.Task{ID: taskID}, now))
		got := segmentByPosition(t, s, pl.ID, 1)
		assert.Equal(t, model.SegmentStateError, got.State)
		assert.Equal(t, pipeline.ReasonAgentLost, got.Reason)
		assert.Contains(t, got.Error, "may have finished")
		assert.Equal(t, model.SegmentStateSkipped, segmentByPosition(t, s, pl.ID, 2).State)
		assert.Equal(t, model.StatusFailure, reloadPipeline(t, s, pl.ID).Status)
		tasks, err := s.TaskList()
		require.NoError(t, err)
		assert.NotContains(t, taskIDs(tasks), taskID)
		attempts, err := s.AttemptList(rows[1].ID)
		require.NoError(t, err)
		require.Len(t, attempts, 1)
		assert.True(t, attempts[0].StartedCommands)
		assert.Equal(t, model.SegmentStateError, attempts[0].State)

		rec := getSegments(t, s, repo, pl)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"reason":"agent_lost"`)
		assert.Contains(t, rec.Body.String(), "may have finished")
		events, err := s.AuditList(repo.ID)
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Equal(t, pipeline.ReasonAgentLost, events[0].Action)
		assert.Zero(t, events[0].ActorUserID)

		again := callSegment(t, s, repo, pl, true, strItoa(rows[1].ID), "play-after-error", map[string]any{}, PlaySegment)
		assert.Equal(t, http.StatusConflict, again.Code, again.Body.String())
		retried := callSegment(t, s, repo, pl, true, strItoa(rows[1].ID), "retry-1", map[string]any{}, RetrySegment)
		require.Equal(t, http.StatusOK, retried.Code, retried.Body.String())
		retriedAgain := callSegment(t, s, repo, pl, true, strItoa(rows[1].ID), "retry-1", map[string]any{}, RetrySegment)
		require.Equal(t, http.StatusOK, retriedAgain.Code, retriedAgain.Body.String())
		queued := segmentByPosition(t, s, pl.ID, 1)
		assert.Equal(t, model.SegmentStateQueued, queued.State)
		assert.Equal(t, 2, queued.Attempt)
		assert.Empty(t, queued.Reason)
		attempts, err = s.AttemptList(rows[1].ID)
		require.NoError(t, err)
		assert.Len(t, attempts, 2)
	})

	t.Run("a played segment whose commands have not started stays for the lease", func(t *testing.T) {
		_, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindApproval, State: model.SegmentStateSuccess, Blocking: true},
			{Position: 1, Kind: model.SegmentKindManual, State: model.SegmentStateRunning, Blocking: true, Attempt: 1, DependsOn: []int{0}, StepNames: []string{"apply"}},
		})
		require.NoError(t, s.AttemptCreate(&model.SegmentAttempt{
			SegmentID: rows[1].ID, Number: 1, State: model.SegmentStateRunning,
		}))
		taskID := model.SegmentTaskID(rows[1].WorkflowID, rows[1].ID, 1)
		require.NoError(t, s.TaskInsert(&model.Task{ID: taskID, PipelineID: pl.ID, AgentID: 4}))
		startupSegments(t, s, now)
		assert.Equal(t, model.SegmentStateRunning, segmentByPosition(t, s, pl.ID, 1).State)
		assert.NotEqual(t, model.StatusSuccess, reloadPipeline(t, s, pl.ID).Status)
		tasks, err := s.TaskList()
		require.NoError(t, err)
		assert.Contains(t, taskIDs(tasks), taskID)
	})

	t.Run("play after success does not create a second attempt", func(t *testing.T) {
		repo, pl, rows := seedSegments(t, s, []*model.WorkflowSegment{
			{Position: 0, Kind: model.SegmentKindApproval, State: model.SegmentStateWaiting, Blocking: true, StepNames: []string{"approve"}},
		})
		played := callSegment(t, s, repo, pl, true, strItoa(rows[0].ID), "once", map[string]any{}, PlaySegment)
		require.Equal(t, http.StatusOK, played.Code, played.Body.String())
		again := callSegment(t, s, repo, pl, true, strItoa(rows[0].ID), "twice", map[string]any{}, PlaySegment)
		assert.Equal(t, http.StatusConflict, again.Code, again.Body.String())
		startupSegments(t, s, now)
		assert.Equal(t, model.SegmentStateSuccess, segmentByPosition(t, s, pl.ID, 0).State)
		attempts, err := s.AttemptList(rows[0].ID)
		require.NoError(t, err)
		assert.Len(t, attempts, 1)
	})
}

func startupSegments(t *testing.T, s store.Store, now time.Time) {
	t.Helper()
	waiting, err := s.SegmentListByState(model.SegmentStateWaiting)
	require.NoError(t, err)
	_ = model.WaitingSegments(waiting)
	_, err = pipeline.ExpireWaiting(s, now)
	require.NoError(t, err)
	_, err = pipeline.CloseLostAgents(s, now)
	require.NoError(t, err)
}

func taskIDs(tasks []*model.Task) []string {
	ids := make([]string, 0, len(tasks))
	for _, task := range tasks {
		if task != nil {
			ids = append(ids, task.ID)
		}
	}
	return ids
}

func seedSegments(t *testing.T, s store.Store, segments []*model.WorkflowSegment) (*model.Repo, *model.Pipeline, []*model.WorkflowSegment) {
	t.Helper()
	segmentFixtures++
	name := fmt.Sprintf("%s-%d", strings.ReplaceAll(t.Name(), "/", "-"), segmentFixtures)
	repo := &model.Repo{
		UserID:        1,
		ForgeID:       int64(segmentFixtures),
		ForgeRemoteID: model.ForgeRemoteID(strconv.Itoa(segmentFixtures)),
		FullName:      name,
		Owner:         "rushby",
		Name:          name,
	}
	require.NoError(t, s.CreateRepo(repo))
	pipeline := &model.Pipeline{RepoID: repo.ID, Status: model.StatusPending, Event: model.EventPush, Branch: "main", Commit: "abc"}
	require.NoError(t, s.CreatePipeline(pipeline))
	for _, segment := range segments {
		segment.PipelineID = pipeline.ID
		segment.WorkflowID = 1
		require.NoError(t, s.SegmentCreate(segment))
	}
	return repo, pipeline, segments
}

func getSegments(t *testing.T, s store.Store, repo *model.Repo, pipeline *model.Pipeline) *recorded {
	t.Helper()
	tc := newTestContext(t, s)
	withUser(&model.User{ID: 7, Login: "rushby"})(tc)
	withRepo(repo, &model.Perm{Pull: true, Push: true, Admin: true})(tc)
	tc.Ctx.Set("pipeline", pipeline)
	GetSegments(tc.Ctx)
	return &recorded{Code: tc.Recorder.Code, Body: tc.Recorder.Body}
}

func callSegment(t *testing.T, s store.Store, repo *model.Repo, pipeline *model.Pipeline, admin bool, segmentID, key string, body any, handler gin.HandlerFunc) *recorded {
	t.Helper()
	tc := newTestContext(t, s)
	withUser(&model.User{ID: 7, Login: "rushby"})(tc)
	withRepo(repo, &model.Perm{Pull: true, Push: true, Admin: admin})(tc)
	withParam("segment_id", segmentID)(tc)
	withRequest(http.MethodPost, body)(tc)
	if key != "" {
		tc.Ctx.Request.Header.Set("Idempotency-Key", key)
	}
	tc.Ctx.Set("pipeline", pipeline)
	handler(tc.Ctx)
	return &recorded{Code: tc.Recorder.Code, Body: tc.Recorder.Body}
}

func reloadPipeline(t *testing.T, s store.Store, id int64) *model.Pipeline {
	t.Helper()
	pipeline, err := s.GetPipeline(id)
	require.NoError(t, err)
	return pipeline
}

func segmentByPosition(t *testing.T, s store.Store, pipelineID int64, position int) *model.WorkflowSegment {
	t.Helper()
	rows, err := s.SegmentListByPipeline(pipelineID)
	require.NoError(t, err)
	for _, row := range rows {
		if row.Position == position {
			return row
		}
	}
	t.Fatalf("segment position %d not found", position)
	return nil
}

type recorded struct {
	Code int
	Body interface{ String() string }
}
