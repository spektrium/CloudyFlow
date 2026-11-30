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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

func TestFinishSegmentOpensTheManualAndLeavesDeployPending(t *testing.T) {
	rows := []*model.WorkflowSegment{
		{ID: 1, Position: 0, Kind: model.SegmentKindAuto, State: model.SegmentStateRunning, StepNames: []string{"lint"}},
		{ID: 2, Position: 1, Kind: model.SegmentKindManual, State: model.SegmentStatePending, StepNames: []string{"approve"}, DependsOn: []int{0}, Blocking: true},
		{ID: 3, Position: 2, Kind: model.SegmentKindAuto, State: model.SegmentStatePending, StepNames: []string{"deploy"}, DependsOn: []int{1}, Blocking: true},
	}

	got, err := FinishSegment(rows, 1, model.SegmentStateSuccess)
	require.NoError(t, err)
	assert.False(t, got.WorkflowDone)
	assert.Equal(t, model.SegmentStateSuccess, rows[0].State)
	assert.Equal(t, model.SegmentStateWaiting, rows[1].State)
	assert.Equal(t, model.SegmentStatePending, rows[2].State)
	_, keepDeploy := got.KeepSteps["deploy"]
	_, keepApprove := got.KeepSteps["approve"]
	assert.True(t, keepDeploy)
	assert.True(t, keepApprove)
}

func TestFinishSegmentFailureSkipsTheRest(t *testing.T) {
	rows := []*model.WorkflowSegment{
		{ID: 1, Position: 0, Kind: model.SegmentKindAuto, State: model.SegmentStateRunning, Blocking: true, StepNames: []string{"lint"}},
		{ID: 2, Position: 1, Kind: model.SegmentKindManual, State: model.SegmentStatePending, Blocking: true, DependsOn: []int{0}},
	}

	got, err := FinishSegment(rows, 1, model.SegmentStateFailure)
	require.NoError(t, err)
	assert.True(t, got.WorkflowDone)
	assert.True(t, got.Failure)
	assert.Equal(t, model.SegmentStateSkipped, rows[1].State)
	assert.Empty(t, got.KeepSteps)
}
