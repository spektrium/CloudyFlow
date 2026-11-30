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
	"errors"
	"fmt"

	backend_types "go.woodpecker-ci.org/woodpecker/v3/pipeline/backend/types"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/builder"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/metadata"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml/compiler"
	yaml_types "go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml/types"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
	"go.woodpecker-ci.org/woodpecker/v3/server/store/types"
)

func taskForSegment(store store.Store, repo *model.Repo, org *model.Org, pipeline *model.Pipeline, rows []*model.WorkflowSegment, row *model.WorkflowSegment, env, secrets map[string]string) (*model.Task, error) {
	if repo == nil || pipeline == nil || row == nil {
		return nil, fmt.Errorf("segment task is missing the repository")
	}
	configs, err := store.ConfigsForPipeline(pipeline.ID)
	if err != nil {
		return nil, err
	}
	data, err := configForSteps(configs, row.StepNames)
	if err != nil {
		return nil, err
	}
	compiled, err := compileSegmentConfig(data, row.StepNames, row.Position)
	if err != nil {
		return nil, err
	}
	applyStepInputs(compiled, row.StepNames, env, secrets)

	workflow, err := store.WorkflowLoad(row.WorkflowID)
	if errors.Is(err, types.ErrRecordNotExist) || workflow == nil {
		workflow = &model.Workflow{ID: row.WorkflowID, PipelineID: pipeline.ID, Name: "workflow"}
	} else if err != nil {
		return nil, err
	}
	item := &builder.Item{
		Workflow: &builder.Workflow{ID: workflow.ID, PID: workflow.PID, Name: workflow.Name},
		Config:   compiled,
		Labels:   map[string]string{},
		Segments: builderSegments(rows, row.ID),
	}
	return newWorkflowTask(repo, org, pipeline, item, model.SegmentTaskID(row.WorkflowID, row.ID, row.Attempt), compiled, nil)
}

func configForSteps(configs []*model.Config, names []string) ([]byte, error) {
	for _, config := range configs {
		if config == nil || len(config.Data) == 0 {
			continue
		}
		parsed, err := yaml.ParseBytes(config.Data)
		if err != nil {
			continue
		}
		if containsSteps(parsed, names) {
			return config.Data, nil
		}
	}
	return nil, fmt.Errorf("pipeline config for this segment was not stored")
}

func containsSteps(workflow *yaml_types.Workflow, names []string) bool {
	if workflow == nil {
		return false
	}
	have := map[string]struct{}{}
	for _, step := range workflow.Steps.ContainerList {
		if step != nil {
			have[step.Name] = struct{}{}
		}
	}
	for _, name := range names {
		if _, ok := have[name]; !ok {
			return false
		}
	}
	return len(names) > 0
}

func compileSegmentConfig(data []byte, stepNames []string, position int) (*backend_types.Config, error) {
	parsed, err := yaml.ParseBytes(data)
	if err != nil {
		return nil, fmt.Errorf("pipeline config could not be read: %w", err)
	}
	workflow := workflowForSegment(parsed, stepNames, position)
	compiled, err := compiler.New(
		compiler.WithMetadata(metadata.Metadata{}),
		compiler.WithPrefix("cloudyflow"),
	).Compile(workflow)
	if err != nil {
		return nil, fmt.Errorf("segment could not be compiled: %w", err)
	}
	if compiled == nil || !hasNamedStep(compiled, stepNames) {
		return nil, fmt.Errorf("segment did not compile any of its steps")
	}
	return compiled, nil
}

func workflowForSegment(src *yaml_types.Workflow, names []string, position int) *yaml_types.Workflow {
	keep := map[string]struct{}{}
	for _, name := range names {
		keep[name] = struct{}{}
	}
	copied := *src
	copied.Manual = yaml_types.Manual{}
	if position > 0 {
		copied.SkipClone = true
		copied.Clone = yaml_types.ContainerList{}
	}
	steps := make([]*yaml_types.Container, 0, len(names))
	for _, step := range src.Steps.ContainerList {
		if step == nil {
			continue
		}
		if _, ok := keep[step.Name]; !ok {
			continue
		}
		clone := *step
		clone.Manual = yaml_types.Manual{}
		steps = append(steps, &clone)
	}
	copied.Steps.ContainerList = steps
	return &copied
}

func applyStepInputs(config *backend_types.Config, names []string, env, secrets map[string]string) {
	if config == nil {
		return
	}
	for name, value := range secrets {
		config.Secrets = append(config.Secrets, &backend_types.Secret{Name: name, Value: value})
	}
	merged := map[string]string{}
	for key, value := range env {
		merged[key] = value
	}
	for key, value := range secrets {
		merged[key] = value
	}
	if len(merged) == 0 {
		return
	}
	want := map[string]struct{}{}
	for _, name := range names {
		want[name] = struct{}{}
	}
	for _, stage := range config.Stages {
		if stage == nil {
			continue
		}
		for _, step := range stage.Steps {
			if step == nil {
				continue
			}
			if _, ok := want[step.Name]; !ok {
				continue
			}
			if step.Environment == nil {
				step.Environment = map[string]string{}
			}
			for key, value := range merged {
				step.Environment[key] = value
			}
		}
	}
}

func hasNamedStep(config *backend_types.Config, names []string) bool {
	want := map[string]struct{}{}
	for _, name := range names {
		want[name] = struct{}{}
	}
	for _, stage := range config.Stages {
		if stage == nil {
			continue
		}
		for _, step := range stage.Steps {
			if step == nil {
				continue
			}
			if _, ok := want[step.Name]; ok {
				return true
			}
		}
	}
	return false
}

func builderSegments(rows []*model.WorkflowSegment, readyID int64) []builder.Segment {
	out := make([]builder.Segment, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		out = append(out, builder.Segment{
			ID:         row.ID,
			Position:   row.Position,
			Kind:       string(row.Kind),
			StepNames:  row.StepNames,
			DependsOn:  row.DependsOn,
			Blocking:   row.Blocking,
			Optional:   row.Optional,
			NeedsAgent: segmentNeedsAgent(row),
			Ready:      row.ID == readyID,
			Attempt:    row.Attempt,
		})
	}
	return out
}
