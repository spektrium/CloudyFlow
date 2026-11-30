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
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/services/storage"
)

func TestMissingWorkspaceDoesNotOpenTheNextSegment(t *testing.T) {
	root := t.TempDir()
	store, err := storage.NewLocal(root)
	require.NoError(t, err)
	rows := []*model.WorkflowSegment{
		{ID: 1, PipelineID: 42, WorkflowID: 9, Position: 0, Kind: model.SegmentKindAuto, State: model.SegmentStateRunning, StepNames: []string{"lint"}},
		{ID: 2, PipelineID: 42, WorkflowID: 9, Position: 1, Kind: model.SegmentKindManual, State: model.SegmentStatePending, StepNames: []string{"approve"}, DependsOn: []int{0}, Blocking: true},
		{ID: 3, PipelineID: 42, WorkflowID: 9, Position: 2, Kind: model.SegmentKindAuto, State: model.SegmentStatePending, StepNames: []string{"deploy"}, DependsOn: []int{1}, Blocking: true},
	}

	outcome, msg, err := RecordWorkspace(t.Context(), store, rows, 1, model.SegmentStateSuccess)
	require.NoError(t, err)
	assert.Equal(t, model.SegmentStateError, outcome)
	assert.Equal(t, "workspace: archive was not stored", msg)

	got, err := FinishSegment(rows, 1, outcome)
	require.NoError(t, err)
	assert.False(t, got.WorkflowDone)
	assert.Equal(t, model.SegmentStateError, rows[0].State)
	assert.Equal(t, model.SegmentStatePending, rows[1].State)
	assert.Equal(t, model.SegmentStatePending, rows[2].State)
	assert.Empty(t, rows[0].WorkspaceKey)
}

func TestRecordedWorkspaceLetsTheManualOpen(t *testing.T) {
	store, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	key := WorkspaceObjectKey(42, 9, 0)
	require.NoError(t, store.Put(t.Context(), key, bytes.NewReader([]byte("zip")), 16))
	rows := []*model.WorkflowSegment{
		{ID: 1, PipelineID: 42, WorkflowID: 9, Position: 0, Kind: model.SegmentKindAuto, State: model.SegmentStateRunning},
		{ID: 2, PipelineID: 42, WorkflowID: 9, Position: 1, Kind: model.SegmentKindManual, State: model.SegmentStatePending, DependsOn: []int{0}, Blocking: true},
	}

	outcome, msg, err := RecordWorkspace(t.Context(), store, rows, 1, model.SegmentStateSuccess)
	require.NoError(t, err)
	assert.Empty(t, msg)
	assert.Equal(t, model.SegmentStateSuccess, outcome)
	assert.Equal(t, key, rows[0].WorkspaceKey)

	got, err := FinishSegment(rows, 1, outcome)
	require.NoError(t, err)
	assert.Equal(t, model.SegmentStateWaiting, rows[1].State)
	assert.False(t, got.WorkflowDone)
}
