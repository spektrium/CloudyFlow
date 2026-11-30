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

	"go.woodpecker-ci.org/woodpecker/v3/pipeline/workspace"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/services/storage"
)

// RecordWorkspace checks that a successful segment left its archive when a
// later segment of the same workflow still needs the directory.
// A missing object changes the outcome to error and does not invent a key.
func RecordWorkspace(ctx context.Context, objects storage.Store, rows []*model.WorkflowSegment, segmentID int64, outcome model.SegmentState) (model.SegmentState, string, error) {
	if outcome != model.SegmentStateSuccess {
		return outcome, "", nil
	}
	var current *model.WorkflowSegment
	for _, row := range rows {
		if row != nil && row.ID == segmentID {
			current = row
			break
		}
	}
	if current == nil {
		return outcome, "", nil
	}
	if !segmentRowHasSuccessor(rows, current.Position) {
		return outcome, "", nil
	}
	key := WorkspaceObjectKey(current.PipelineID, current.WorkflowID, current.Position)
	if objects == nil {
		current.Error = "workspace: storage is not configured"
		return model.SegmentStateError, current.Error, nil
	}
	rc, err := objects.Open(ctx, key)
	if err != nil {
		current.Error = "workspace: archive was not stored"
		return model.SegmentStateError, current.Error, nil
	}
	_ = rc.Close()
	current.WorkspaceKey = key
	return outcome, "", nil
}

func segmentRowHasSuccessor(rows []*model.WorkflowSegment, position int) bool {
	for _, row := range rows {
		if row == nil {
			continue
		}
		for _, dep := range row.DependsOn {
			if dep == position {
				return true
			}
		}
	}
	return false
}

// WorkspaceFailure reports an agent error that means the archive was not transferred.
func WorkspaceFailure(msg string) bool {
	return workspace.IsErrorText(msg)
}
