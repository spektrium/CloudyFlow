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

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"go.woodpecker-ci.org/woodpecker/v3/server"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/pipeline"
	"go.woodpecker-ci.org/woodpecker/v3/server/router/middleware/session"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
)

type segmentResponse struct {
	ID        int64                `json:"id"`
	Workflow  int64                `json:"workflow"`
	Index     int                  `json:"index"`
	Kind      model.SegmentKind    `json:"kind"`
	State     model.SegmentState   `json:"state"`
	Blocking  bool                 `json:"blocking"`
	Optional  bool                 `json:"optional"`
	Protected bool                 `json:"protected"`
	Reason    string               `json:"reason,omitempty"`
	Attempt   int                  `json:"attempt"`
	Started   int64                `json:"started,omitempty"`
	Finished  int64                `json:"finished,omitempty"`
	TimeoutAt int64                `json:"timeout_at,omitempty"`
	Message   string               `json:"message,omitempty"`
	Error     string               `json:"error,omitempty"`
	StepNames []string             `json:"step_names,omitempty"`
	Inputs    []model.SegmentInput `json:"inputs,omitempty"`
}

// GetSegments
//
//	@Summary	List pipeline segments
//	@Router		/repos/{repo_id}/pipelines/{pipeline_number}/segments [get]
//	@Produce	json
//	@Success	200	{array}	segmentResponse
//	@Tags		Pipeline segments
//	@Param		Authorization	header	string	true	"Insert your personal access token"	default(Bearer <personal access token>)
//	@Param		repo_id			path	int		true	"the repository id"
//	@Param		pipeline_number	path	int		true	"the pipeline number"
func GetSegments(c *gin.Context) {
	_store := store.FromContext(c)
	pl := session.Pipeline(c)
	if pl == nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	if err := pipeline.ExpirePipeline(_store, pl, time.Now()); err != nil {
		handleSegmentErr(c, err)
		return
	}
	if err := pipeline.ReconcilePipeline(_store, pl, time.Now()); err != nil {
		handleSegmentErr(c, err)
		return
	}
	rows, err := _store.SegmentListByPipeline(pl.ID)
	if err != nil {
		handleSegmentErr(c, err)
		return
	}
	out := make([]segmentResponse, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		out = append(out, segmentView(row))
	}
	c.JSON(http.StatusOK, out)
}

// PlaySegment
//
//	@Summary	Play a waiting segment
//	@Router		/repos/{repo_id}/pipelines/{pipeline_number}/segments/{segment_id}/play [post]
//	@Produce	json
//	@Success	200	{object}	model.SegmentAttempt
//	@Tags		Pipeline segments
//	@Param		Authorization		header	string	true	"Insert your personal access token"	default(Bearer <personal access token>)
//	@Param		Idempotency-Key		header	string	true	"same key and body return the same attempt"
//	@Param		repo_id				path	int		true	"the repository id"
//	@Param		pipeline_number		path	int		true	"the pipeline number"
//	@Param		segment_id			path	int		true	"the segment id"
func PlaySegment(c *gin.Context) { segmentAct(c, pipeline.ActionPlay) }

// SkipSegment
//
//	@Summary	Skip an optional segment
//	@Router		/repos/{repo_id}/pipelines/{pipeline_number}/segments/{segment_id}/skip [post]
//	@Produce	json
//	@Success	200	{object}	model.SegmentAttempt
//	@Tags		Pipeline segments
//	@Param		Authorization		header	string	true	"Insert your personal access token"
//	@Param		Idempotency-Key		header	string	true	"same key and body return the same attempt"
//	@Param		repo_id				path	int		true	"the repository id"
//	@Param		pipeline_number		path	int		true	"the pipeline number"
//	@Param		segment_id			path	int		true	"the segment id"
func SkipSegment(c *gin.Context) { segmentAct(c, pipeline.ActionSkip) }

// CancelSegment
//
//	@Summary	Cancel a waiting or running segment
//	@Router		/repos/{repo_id}/pipelines/{pipeline_number}/segments/{segment_id}/cancel [post]
//	@Produce	json
//	@Success	200	{object}	segmentResponse
//	@Tags		Pipeline segments
//	@Param		Authorization	header	string	true	"Insert your personal access token"
//	@Param		repo_id			path	int		true	"the repository id"
//	@Param		pipeline_number	path	int		true	"the pipeline number"
//	@Param		segment_id		path	int		true	"the segment id"
func CancelSegment(c *gin.Context) { segmentAct(c, pipeline.ActionCancel) }

// RetrySegment
//
//	@Summary	Retry a failed segment
//	@Router		/repos/{repo_id}/pipelines/{pipeline_number}/segments/{segment_id}/retry [post]
//	@Produce	json
//	@Success	200	{object}	model.SegmentAttempt
//	@Tags		Pipeline segments
//	@Param		Authorization		header	string	true	"Insert your personal access token"
//	@Param		Idempotency-Key		header	string	true	"same key and body return the same attempt"
//	@Param		repo_id				path	int		true	"the repository id"
//	@Param		pipeline_number		path	int		true	"the pipeline number"
//	@Param		segment_id			path	int		true	"the segment id"
func RetrySegment(c *gin.Context) { segmentAct(c, pipeline.ActionRetry) }

func segmentAct(c *gin.Context, action string) {
	_store := store.FromContext(c)
	pl := session.Pipeline(c)
	if pl == nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	segmentID, err := strconv.ParseInt(c.Param("segment_id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "segment id is invalid")
		return
	}
	user := session.User(c)
	if user == nil {
		c.String(http.StatusUnauthorized, "User not authorized")
		return
	}
	inputs, err := readSegmentInputs(c)
	if err != nil {
		c.String(http.StatusBadRequest, "request body is invalid")
		return
	}
	perm := session.Perm(c)
	req := pipeline.SegmentRequest{
		Store:     _store,
		Repo:      session.Repo(c),
		Pipeline:  pl,
		SegmentID: segmentID,
		UserID:    user.ID,
		Admin:     perm != nil && perm.Admin,
		Action:    action,
		Key:       c.GetHeader("Idempotency-Key"),
		Inputs:    inputs,
		Now:       time.Now(),
	}
	if repo := req.Repo; repo != nil && repo.OrgID != 0 {
		if org, orgErr := _store.OrgGet(repo.OrgID); orgErr == nil {
			req.Org = org
		}
	}
	if sched := server.Config.Services.Scheduler; sched != nil {
		req.Publish = func(ctx context.Context, tasks []*model.Task) error {
			return sched.StartPipeline(ctx, req.Repo, pl, tasks)
		}
		req.CancelTask = func(ctx context.Context, ids []string) error {
			return sched.CancelWorkflows(ctx, ids)
		}
	}
	result, err := pipeline.SegmentAction(c.Request.Context(), req)
	if err != nil {
		handleSegmentErr(c, err)
		return
	}
	if len(result.CancelTasks) > 0 && req.CancelTask != nil {
		_ = req.CancelTask(c.Request.Context(), result.CancelTasks)
	}
	if action == pipeline.ActionCancel {
		c.JSON(http.StatusOK, segmentView(result.Segment))
		return
	}
	c.JSON(http.StatusOK, result.Attempt)
}

func readSegmentInputs(c *gin.Context) (map[string]string, error) {
	if c.Request == nil || c.Request.Body == nil {
		return map[string]string{}, nil
	}
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return map[string]string{}, nil
	}
	var body struct {
		Inputs map[string]string `json:"inputs"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	if body.Inputs == nil {
		return map[string]string{}, nil
	}
	return body.Inputs, nil
}

func segmentView(row *model.WorkflowSegment) segmentResponse {
	if row == nil {
		return segmentResponse{}
	}
	return segmentResponse{
		ID:        row.ID,
		Workflow:  row.WorkflowID,
		Index:     row.Position,
		Kind:      row.Kind,
		State:     row.State,
		Blocking:  row.Blocking,
		Optional:  row.Optional,
		Protected: row.Protected,
		Reason:    row.Reason,
		Attempt:   row.Attempt,
		Started:   row.Started,
		Finished:  row.Finished,
		TimeoutAt: row.TimeoutAt,
		Message:   row.Message,
		Error:     row.Error,
		StepNames: row.StepNames,
		Inputs:    row.Inputs,
	}
}

func handleSegmentErr(c *gin.Context, err error) {
	var status *pipeline.StatusError
	if errors.As(err, &status) {
		c.String(status.Status, "%s", status.Message)
		return
	}
	_ = c.AbortWithError(http.StatusInternalServerError, err)
}
