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
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml/types"
)

// FromWorkflow maps a parsed workflow onto the segment graph.
// It does not enqueue anything.
func FromWorkflow(workflow *types.Workflow) ([]Segment, error) {
	steps := make([]Step, 0, len(workflow.Steps.ContainerList))
	for _, container := range workflow.Steps.ContainerList {
		deps := make([]string, 0, len(container.DependsOn))
		for _, dep := range container.DependsOn {
			deps = append(deps, dep.Name)
		}
		steps = append(steps, Step{
			Name:      container.Name,
			DependsOn: deps,
			Manual:    segmentManual(container.Manual),
		})
	}
	return SplitWorkflow(segmentManual(workflow.Manual), steps)
}

func segmentManual(manual types.Manual) *Manual {
	if !manual.Enabled {
		return nil
	}
	return &Manual{
		Enabled:  true,
		Blocking: manual.Blocking,
		Optional: manual.Optional,
		Approval: manual.Approval,
	}
}
