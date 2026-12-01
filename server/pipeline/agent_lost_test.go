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

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

func TestRerunExpiredOnlyAfterTheManualBoundary(t *testing.T) {
	plan := &model.WorkflowSegment{Position: 0, Kind: model.SegmentKindAuto}
	approval := &model.WorkflowSegment{Position: 1, Kind: model.SegmentKindApproval, DependsOn: []int{0}}
	deploy := &model.WorkflowSegment{Position: 2, Kind: model.SegmentKindAuto, DependsOn: []int{1}}
	manual := &model.WorkflowSegment{Position: 1, Kind: model.SegmentKindManual, DependsOn: []int{0}}
	rows := []*model.WorkflowSegment{plan, approval, deploy}

	assert.True(t, RerunExpired(plan, rows, true))
	assert.True(t, RerunExpired(deploy, rows, false))
	assert.False(t, RerunExpired(deploy, rows, true))
	assert.False(t, RerunExpired(manual, rows, true))
	assert.True(t, RerunExpired(manual, rows, false))
	assert.False(t, RerunExpired(approval, rows, true))
	assert.True(t, RerunExpired(nil, rows, true))
}
