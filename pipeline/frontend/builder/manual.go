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

package builder

import (
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml/segments"
	yaml_types "go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml/types"
)

func hasManualBoundary(plan []segments.Segment) bool {
	for _, segment := range plan {
		if segment.Kind != segments.KindAuto {
			return true
		}
	}
	return false
}

func segmentPlans(plan []segments.Segment) []Segment {
	out := make([]Segment, len(plan))
	for i, segment := range plan {
		out[i] = Segment{
			Position:   segment.Position,
			Kind:       string(segment.Kind),
			StepNames:  append([]string(nil), segment.StepNames...),
			DependsOn:  append([]int(nil), segment.DependsOn...),
			Blocking:   segment.Blocking,
			Optional:   segment.Optional,
			NeedsAgent: segment.NeedsAgent,
			Protected:  segment.Protected,
			Timeout:    segment.Timeout,
			Message:    segment.Message,
			Inputs:     append([]segments.Input(nil), segment.Inputs...),
			Ready:      segment.Ready,
		}
	}
	return out
}

func stepDepends(workflow *yaml_types.Workflow) map[string][]string {
	depends := make(map[string][]string, len(workflow.Steps.ContainerList))
	for _, step := range workflow.Steps.ContainerList {
		depends[step.Name] = step.DependsOn.Names()
	}
	return depends
}

// workflowWithoutUnreadySteps returns a workflow the compiler can run.
// Steps that wait on a manual boundary are absent, and no manual flag remains.
func workflowWithoutUnreadySteps(src *yaml_types.Workflow, plan []segments.Segment) *yaml_types.Workflow {
	ready := map[string]struct{}{}
	for _, segment := range plan {
		if !segment.Ready {
			continue
		}
		for _, name := range segment.StepNames {
			ready[name] = struct{}{}
		}
	}
	copied := *src
	copied.Manual = yaml_types.Manual{}
	steps := make([]*yaml_types.Container, 0, len(ready))
	for _, step := range src.Steps.ContainerList {
		if _, ok := ready[step.Name]; !ok {
			continue
		}
		clone := *step
		clone.Manual = yaml_types.Manual{}
		steps = append(steps, &clone)
	}
	copied.Steps.ContainerList = steps
	return &copied
}

func hasReadySteps(plan []segments.Segment) bool {
	for _, segment := range plan {
		if segment.Ready && len(segment.StepNames) > 0 {
			return true
		}
	}
	return false
}
