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

package segments

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func blocking() *Manual {
	return &Manual{Enabled: true, Blocking: true}
}

func optional() *Manual {
	return &Manual{Enabled: true, Optional: true}
}

func approval() *Manual {
	return &Manual{Enabled: true, Blocking: true, Approval: true}
}

func names(segments []Segment) [][]string {
	out := make([][]string, len(segments))
	for i, segment := range segments {
		out[i] = segment.StepNames
	}
	return out
}

func TestSplitKeepsAWorkflowWithoutManualAsOneSegment(t *testing.T) {
	got, err := Split([]Step{{Name: "lint"}, {Name: "test"}, {Name: "build"}})
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, KindAuto, got[0].Kind)
	assert.Equal(t, []string{"lint", "test", "build"}, got[0].StepNames)
	assert.True(t, got[0].NeedsAgent)
}

func TestSplitInfrastructurePipeline(t *testing.T) {
	got, err := Split([]Step{
		{Name: "tofu validate"},
		{Name: "ansible lint"},
		{Name: "tofu plan", DependsOn: []string{"tofu validate", "ansible lint"}},
		{Name: "approve", DependsOn: []string{"tofu plan"}, Manual: approval()},
		{Name: "tofu apply", DependsOn: []string{"approve"}},
		{Name: "configure", DependsOn: []string{"approve"}},
	})
	require.NoError(t, err)
	assert.Equal(t, [][]string{
		{"tofu validate", "ansible lint", "tofu plan"},
		{"approve"},
		{"tofu apply", "configure"},
	}, names(got))
	assert.Equal(t, KindApproval, got[1].Kind)
	assert.False(t, got[1].NeedsAgent)
	assert.True(t, got[2].NeedsAgent)
	assert.NotContains(t, got[0].StepNames, "tofu apply")
	assert.True(t, got[0].Ready)
	assert.False(t, got[1].Ready)
	assert.False(t, got[2].Ready)
	assert.Equal(t, []int{0}, got[1].DependsOn)
	assert.Equal(t, []int{1}, got[2].DependsOn)
}

func TestSplitKeepsAnIndependentBranchInTheFirstSegment(t *testing.T) {
	got, err := Split([]Step{
		{Name: "lint"},
		{Name: "test", DependsOn: []string{"lint"}},
		{Name: "docs"},
		{Name: "deploy", DependsOn: []string{"test"}, Manual: blocking()},
	})
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"lint", "test", "docs"}, {"deploy"}}, names(got))
}

func TestSplitDoesNotMergeIndependentManualSteps(t *testing.T) {
	got, err := Split([]Step{
		{Name: "build"},
		{Name: "scan", DependsOn: []string{"build"}, Manual: blocking()},
		{Name: "publish-docs", DependsOn: []string{"build"}, Manual: blocking()},
		{Name: "ship", DependsOn: []string{"scan"}},
	})
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"build"}, {"scan"}, {"publish-docs"}, {"ship"}}, names(got))
}

func TestSplitOptionalManualDoesNotHoldAnIndependentPublish(t *testing.T) {
	got, err := Split([]Step{
		{Name: "test"},
		{Name: "benchmark", DependsOn: []string{"test"}, Manual: optional()},
		{Name: "publish", DependsOn: []string{"test"}},
	})
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"test", "publish"}, {"benchmark"}}, names(got))
	assert.True(t, got[1].Optional)
	assert.False(t, got[1].Blocking)
}

func TestSplitSequentialManualBoundary(t *testing.T) {
	got, err := Split([]Step{
		{Name: "lint"},
		{Name: "test"},
		{Name: "approve", Manual: blocking()},
		{Name: "deploy"},
	})
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"lint", "test"}, {"approve"}, {"deploy"}}, names(got))
	assert.True(t, got[1].NeedsAgent)
}

func TestSplitEnabledManualDefaultsToBlocking(t *testing.T) {
	got, err := Split([]Step{{Name: "approve", Manual: &Manual{Enabled: true}}})
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.True(t, got[0].Blocking)
	assert.False(t, got[0].Optional)
	assert.Equal(t, KindManual, got[0].Kind)
}

func TestSplitRejectsBlockingAndOptionalTogether(t *testing.T) {
	_, err := Split([]Step{{Name: "approve", Manual: &Manual{Enabled: true, Blocking: true, Optional: true}}})
	require.Error(t, err)
}

func TestSplitRejectsACycleAndAMissingName(t *testing.T) {
	_, err := Split([]Step{{Name: "a", DependsOn: []string{"b"}}, {Name: "b", DependsOn: []string{"a"}}})
	require.Error(t, err)

	_, err = Split([]Step{{Name: "a", DependsOn: []string{"missing"}}})
	require.Error(t, err)
}

func TestSplitWorkflowManualWaitsBeforeAnyStep(t *testing.T) {
	got, err := SplitWorkflow(blocking(), []Step{{Name: "lint"}, {Name: "test"}})
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, KindManual, got[0].Kind)
	assert.Empty(t, got[0].StepNames)
	assert.False(t, got[0].NeedsAgent)
	assert.Equal(t, []string{"lint", "test"}, got[1].StepNames)
	assert.Equal(t, 0, got[0].Position)
	assert.Equal(t, 1, got[1].Position)
}
