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

package datastore

import (
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/store/types"
)

func (s storage) SegmentCreate(segment *model.WorkflowSegment) error {
	return wrapInsert(s.engine.Insert(segment))
}

func (s storage) SegmentGet(id int64) (*model.WorkflowSegment, error) {
	segment := new(model.WorkflowSegment)
	return segment, wrapGet(s.engine.ID(id).Get(segment))
}

func (s storage) SegmentListByPipeline(pipelineID int64) ([]*model.WorkflowSegment, error) {
	segments := make([]*model.WorkflowSegment, 0)
	return segments, s.engine.Where("pipeline_id = ?", pipelineID).OrderBy("workflow_id, position").Find(&segments)
}

func (s storage) SegmentListByState(state model.SegmentState) ([]*model.WorkflowSegment, error) {
	segments := make([]*model.WorkflowSegment, 0)
	return segments, s.engine.Where("state = ?", state).Find(&segments)
}

func (s storage) SegmentUpdate(segment *model.WorkflowSegment) error {
	_, err := s.engine.ID(segment.ID).AllCols().Update(segment)
	return err
}

func (s storage) AttemptCreate(attempt *model.SegmentAttempt) error {
	return wrapInsert(s.engine.Insert(attempt))
}

func (s storage) AttemptUpdate(attempt *model.SegmentAttempt) error {
	_, err := s.engine.ID(attempt.ID).AllCols().Update(attempt)
	return err
}

func (s storage) AttemptByKey(segmentID int64, key string) (*model.SegmentAttempt, error) {
	if key == "" {
		return nil, types.ErrRecordNotExist
	}
	attempt := new(model.SegmentAttempt)
	return attempt, wrapGet(s.engine.Where("segment_id = ? AND idempotency_key = ?", segmentID, key).Get(attempt))
}

func (s storage) AttemptList(segmentID int64) ([]*model.SegmentAttempt, error) {
	attempts := make([]*model.SegmentAttempt, 0)
	return attempts, s.engine.Where("segment_id = ?", segmentID).OrderBy("number").Find(&attempts)
}

func (s storage) DecisionCreate(decision *model.ManualDecision) error {
	return wrapInsert(s.engine.Insert(decision))
}

func (s storage) DecisionList(segmentID int64) ([]*model.ManualDecision, error) {
	decisions := make([]*model.ManualDecision, 0)
	return decisions, s.engine.Where("segment_id = ?", segmentID).OrderBy("id").Find(&decisions)
}
