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
	"encoding/json"
	"slices"
	"strconv"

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
			Inputs:    inputSpecs(container.Inputs),
		})
	}
	return SplitWorkflow(segmentManual(workflow.Manual), steps)
}

func segmentManual(manual types.Manual) *Manual {
	if !manual.Enabled {
		return nil
	}
	return &Manual{
		Enabled:   true,
		Blocking:  manual.Blocking,
		Optional:  manual.Optional,
		Approval:  manual.Approval,
		Protected: manual.Protected,
		Timeout:   manual.Timeout,
		Message:   manual.Confirmation,
	}
}

func inputSpecs(inputs map[string]types.Input) []Input {
	if len(inputs) == 0 {
		return nil
	}
	names := make([]string, 0, len(inputs))
	for name := range inputs {
		names = append(names, name)
	}
	slices.Sort(names)
	out := make([]Input, 0, len(names))
	for _, name := range names {
		input := inputs[name]
		out = append(out, Input{
			Name:     name,
			Type:     input.Type,
			Options:  append([]string(nil), input.Options...),
			Default:  formatDefault(input.Default),
			Required: input.Required,
		})
	}
	return out
}

func formatDefault(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case bool:
		return strconv.FormatBool(typed)
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case uint64:
		return strconv.FormatUint(typed, 10)
	case float64:
		if typed == float64(int64(typed)) {
			return strconv.FormatInt(int64(typed), 10)
		}
		return strconv.FormatFloat(typed, 'f', -1, 64)
	default:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return ""
		}
		return string(encoded)
	}
}
