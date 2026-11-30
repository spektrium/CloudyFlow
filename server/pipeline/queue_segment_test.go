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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backend_types "go.woodpecker-ci.org/woodpecker/v3/pipeline/backend/types"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/builder"
	"go.woodpecker-ci.org/woodpecker/v3/rpc"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

func TestPipelineTasksWithoutManualStaysOneWorkflowTask(t *testing.T) {
	repo := &model.Repo{ID: 7}
	active := &model.Pipeline{ID: 42, Created: 10}
	item := &builder.Item{Workflow: &builder.Workflow{ID: 9, Name: "build"}}

	tasks, err := pipelineTasks(repo, nil, active, []*builder.Item{item})
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	assert.Equal(t, "9", tasks[0].ID)
}

func TestPipelineTasksStopsAtAManualBoundary(t *testing.T) {
	repo := &model.Repo{ID: 7}
	active := &model.Pipeline{ID: 42, Created: 10}
	item := &builder.Item{
		Workflow: &builder.Workflow{ID: 9, Name: "deploy"},
		Config: &backend_types.Config{Stages: []*backend_types.Stage{{Steps: []*backend_types.Step{
			{Name: "lint"},
			{Name: "approve"},
			{Name: "deploy"},
		}}}},
		Segments: []builder.Segment{
			{ID: 3, Position: 0, Kind: "auto", StepNames: []string{"lint"}, NeedsAgent: true, Ready: true, Attempt: 1},
			{ID: 4, Position: 1, Kind: "manual", StepNames: []string{"approve"}, NeedsAgent: true, Blocking: true, DependsOn: []int{0}},
			{ID: 5, Position: 2, Kind: "auto", StepNames: []string{"deploy"}, NeedsAgent: true, DependsOn: []int{1}},
		},
	}

	tasks, err := pipelineTasks(repo, nil, active, []*builder.Item{item})
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	assert.Equal(t, "9:3:1", tasks[0].ID)

	again, err := pipelineTasks(repo, nil, active, []*builder.Item{item})
	require.NoError(t, err)
	require.Len(t, again, 1)
	assert.Equal(t, tasks[0].ID, again[0].ID)

	var workflow rpc.Workflow
	require.NoError(t, json.Unmarshal(tasks[0].Data, &workflow))
	assert.Equal(t, "9:3:1", workflow.ID)
	names := make([]string, 0)
	for _, stage := range workflow.Config.Stages {
		for _, step := range stage.Steps {
			names = append(names, step.Name)
		}
	}
	assert.Equal(t, []string{"lint"}, names)
	require.NotNil(t, workflow.Workspace)
	assert.Equal(t, "workspaces/42/9/0", workflow.Workspace.PublishKey)
	assert.Empty(t, workflow.Workspace.RestoreKey)
	assert.Equal(t, 10000, workflow.Workspace.MaxFiles)
	assert.Equal(t, int64(512<<20), workflow.Workspace.MaxBytes)
}

func TestPipelineTasksRestoresTheArchiveFromTheSegmentThatRan(t *testing.T) {
	repo := &model.Repo{ID: 7}
	active := &model.Pipeline{ID: 42, Created: 10}
	item := &builder.Item{
		Workflow: &builder.Workflow{ID: 9, Name: "deploy"},
		Config: &backend_types.Config{Stages: []*backend_types.Stage{{Steps: []*backend_types.Step{
			{Name: "deploy"},
		}}}},
		Segments: []builder.Segment{
			{ID: 3, Position: 0, Kind: "auto", StepNames: []string{"lint"}, NeedsAgent: true},
			{ID: 4, Position: 1, Kind: "manual", StepNames: []string{"approve"}, NeedsAgent: false, DependsOn: []int{0}},
			{ID: 5, Position: 2, Kind: "auto", StepNames: []string{"deploy"}, NeedsAgent: true, Ready: true, Attempt: 1, DependsOn: []int{1}},
		},
	}

	tasks, err := pipelineTasks(repo, nil, active, []*builder.Item{item})
	require.NoError(t, err)
	require.Len(t, tasks, 1)

	var workflow rpc.Workflow
	require.NoError(t, json.Unmarshal(tasks[0].Data, &workflow))
	require.NotNil(t, workflow.Workspace)
	assert.Equal(t, "workspaces/42/9/0", workflow.Workspace.RestoreKey)
	assert.Empty(t, workflow.Workspace.PublishKey)
}

func TestPipelineTasksQueuesNothingWhileTheWorkflowManualWaits(t *testing.T) {
	repo := &model.Repo{ID: 7}
	active := &model.Pipeline{ID: 42, Created: 10}
	item := &builder.Item{
		Workflow: &builder.Workflow{ID: 9, Name: "nightly"},
		Config:   &backend_types.Config{Stages: []*backend_types.Stage{{Steps: []*backend_types.Step{{Name: "test"}}}}},
		Segments: []builder.Segment{
			{ID: 1, Position: 0, Kind: "manual", NeedsAgent: false, Blocking: true},
			{ID: 2, Position: 1, Kind: "auto", StepNames: []string{"test"}, NeedsAgent: true, DependsOn: []int{0}},
		},
	}

	tasks, err := pipelineTasks(repo, nil, active, []*builder.Item{item})
	require.NoError(t, err)
	assert.Empty(t, tasks)
}
