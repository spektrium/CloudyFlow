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
)

func (s storage) SegmentCreate(segment *model.WorkflowSegment) error {
	return wrapInsert(s.engine.Insert(segment))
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
