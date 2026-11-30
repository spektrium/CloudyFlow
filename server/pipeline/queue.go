// Copyright 2022 Woodpecker Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package pipeline

import (
	"encoding/json"
	"fmt"
	"maps"
	"time"

	backend_types "go.woodpecker-ci.org/woodpecker/v3/pipeline/backend/types"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/builder"
	"go.woodpecker-ci.org/woodpecker/v3/rpc"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

// pipelineTasks builds the queue tasks for a pipeline's workflow items.
// Enqueuing happens via the scheduler (see scheduler.StartPipeline).
func pipelineTasks(repo *model.Repo, org *model.Org, activePipeline *model.Pipeline, pipelineItems []*builder.Item) ([]*model.Task, error) {
	var tasks []*model.Task
	for _, item := range pipelineItems {
		if len(item.Segments) == 0 {
			task, err := newWorkflowTask(repo, org, activePipeline, item, fmt.Sprint(item.Workflow.ID), item.Config, pipelineItems)
			if err != nil {
				return nil, err
			}
			tasks = append(tasks, task)
			continue
		}
		for _, segment := range item.Segments {
			if !segment.Ready || !segment.NeedsAgent {
				continue
			}
			attempt := segment.Attempt
			if attempt < 1 {
				attempt = 1
			}
			task, err := newWorkflowTask(repo, org, activePipeline, item, model.SegmentTaskID(item.Workflow.ID, segment.ID, attempt), configForReadySegments(item), pipelineItems)
			if err != nil {
				return nil, err
			}
			tasks = append(tasks, task)
		}
	}
	return tasks, nil
}

func newWorkflowTask(repo *model.Repo, org *model.Org, activePipeline *model.Pipeline, item *builder.Item, id string, config *backend_types.Config, pipelineItems []*builder.Item) (*model.Task, error) {
	task := &model.Task{
		ID:         id,
		PID:        item.Workflow.PID,
		Name:       item.Workflow.Name,
		Labels:     make(map[string]string),
		PipelineID: activePipeline.ID,
		RepoID:     repo.ID,
		Created:    activePipeline.Created,
	}
	// fall back to the current time if the pipeline has no creation
	// timestamp, so the queue always has a defined ordering key.
	if task.Created == 0 {
		task.Created = time.Now().Unix()
	}
	maps.Copy(task.Labels, item.Labels)
	if err := task.ApplyLabelsFromRepo(repo); err != nil {
		return nil, err
	}
	task.ApplyLabelsFromOrg(org)
	task.Dependencies = getTaskDependencies(item.DependsOn.Names(), pipelineItems)
	task.RunOn = item.RunsOn
	task.DepStatus = make(map[string]model.StatusValue)

	// Set up the concurrency limit if the workflow opted in.
	if item.ConcurrencyLimit > 0 {
		task.ConcurrencyLimit = item.ConcurrencyLimit

		// If no group assigned, each workflow is it's own unique group,
		// else we use defined group unique per repo.
		if item.ConcurrencyGroup == "" {
			task.ConcurrencyGroup = fmt.Sprintf("%d/%s/", repo.ID, item.Workflow.Name)
		} else {
			task.ConcurrencyGroup = fmt.Sprintf("%d//%s", repo.ID, item.ConcurrencyGroup)
		}
	}

	var err error
	task.Data, err = json.Marshal(rpc.Workflow{
		ID:      id,
		Config:  config,
		Timeout: repo.Timeout,
	})
	if err != nil {
		return nil, err
	}
	return task, nil
}

// configForReadySegments drops steps that belong to a segment which is not queued yet.
// Clone and service steps are kept: their names are not part of a segment.
func configForReadySegments(item *builder.Item) *backend_types.Config {
	if item == nil || item.Config == nil {
		return &backend_types.Config{}
	}
	ready := map[string]struct{}{}
	named := map[string]struct{}{}
	for _, segment := range item.Segments {
		for _, name := range segment.StepNames {
			named[name] = struct{}{}
			if segment.Ready && segment.NeedsAgent {
				ready[name] = struct{}{}
			}
		}
	}
	filtered := *item.Config
	filtered.Stages = nil
	for _, stage := range item.Config.Stages {
		if stage == nil {
			continue
		}
		kept := &backend_types.Stage{}
		for _, step := range stage.Steps {
			if step == nil {
				continue
			}
			_, planned := named[step.Name]
			_, include := ready[step.Name]
			if planned && !include {
				continue
			}
			kept.Steps = append(kept.Steps, step)
		}
		if len(kept.Steps) > 0 {
			filtered.Stages = append(filtered.Stages, kept)
		}
	}
	return &filtered
}

func getTaskDependencies(dependsOn []string, items []*builder.Item) (taskIDs []string) {
	for _, dep := range dependsOn {
		for _, pipelineItem := range items {
			if pipelineItem.Workflow.Name == dep {
				taskIDs = append(taskIDs, queuedTaskIDs(pipelineItem)...)
			}
		}
	}
	return taskIDs
}

// queuedTaskIDs returns the tasks this workflow actually places on the queue.
// A workflow without a manual boundary keeps its workflow id.
// A workflow that is only a waiting gate has no task yet, so dependents keep
// waiting on the workflow id until a later attempt creates one.
func queuedTaskIDs(item *builder.Item) []string {
	if item == nil || item.Workflow == nil {
		return nil
	}
	if len(item.Segments) == 0 {
		return []string{fmt.Sprint(item.Workflow.ID)}
	}
	ids := make([]string, 0, 1)
	for _, segment := range item.Segments {
		if !segment.Ready || !segment.NeedsAgent {
			continue
		}
		attempt := segment.Attempt
		if attempt < 1 {
			attempt = 1
		}
		ids = append(ids, model.SegmentTaskID(item.Workflow.ID, segment.ID, attempt))
	}
	if len(ids) == 0 {
		return []string{fmt.Sprint(item.Workflow.ID)}
	}
	return ids
}
