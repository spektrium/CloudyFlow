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

// Package segments splits one workflow into agent tasks at manual boundaries.
// A workflow without manual steps stays one segment, matching today's single task.
package segments

import (
	"fmt"
	"slices"
	"strings"
)

// Kind identifies how a segment is started.
type Kind string

const (
	// KindAuto runs as soon as its dependencies have finished.
	KindAuto Kind = "auto"
	// KindManual waits for play, then runs its steps on an agent.
	KindManual Kind = "manual"
	// KindApproval waits for play and does not create an agent task.
	KindApproval Kind = "approval"
)

// Manual is the normalized manual block. Enabled with neither Blocking nor
// Optional is treated as blocking. Both flags together are rejected.
type Manual struct {
	Enabled   bool
	Blocking  bool
	Optional  bool
	Approval  bool
	Protected bool
	Timeout   string
	Message   string
}

// Input is one value the play request must supply. Secret defaults are rejected
// by the linter, so Default is safe to keep on the segment.
type Input struct {
	Name     string
	Type     string
	Options  []string
	Default  string
	Required bool
}

// Step is one node of the workflow graph. DependsOn uses the compiler rule:
// if no step has a dependency, steps run in slice order.
type Step struct {
	Name      string
	DependsOn []string
	Manual    *Manual
	Inputs    []Input
}

// Segment is one queue item or one waiting gate.
type Segment struct {
	Position   int
	Kind       Kind
	StepNames  []string
	DependsOn  []int
	Blocking   bool
	Optional   bool
	NeedsAgent bool
	Protected  bool
	Timeout    string
	Message    string
	Inputs     []Input
	// Ready is true only for an automatic segment that can be queued immediately.
	Ready bool
}

// Error is a configuration problem found before any segment is returned.
type Error struct {
	Reason     string
	Name       string
	Dependency string
}

func (e *Error) Error() string {
	switch {
	case e.Dependency != "":
		return fmt.Sprintf("%s: %s depends on %s", e.Reason, e.Name, e.Dependency)
	case e.Name != "":
		return fmt.Sprintf("%s: %s", e.Reason, e.Name)
	default:
		return e.Reason
	}
}

// Split cuts steps into segments. It does not change a workflow that has no manual step.
func Split(steps []Step) ([]Segment, error) {
	return SplitWorkflow(nil, steps)
}

// SplitWorkflow prepends a waiting gate when the workflow file itself is manual,
// then cuts the steps at their own manual boundaries.
func SplitWorkflow(workflowManual *Manual, steps []Step) ([]Segment, error) {
	manual, err := normalizeManual(workflowManual)
	if err != nil {
		return nil, err
	}
	prepared, err := prepare(steps)
	if err != nil {
		return nil, err
	}
	body, err := splitPrepared(prepared)
	if err != nil {
		return nil, err
	}
	if manual == nil || !manual.Enabled {
		return body, nil
	}
	gate := manualSegment(*manual, nil, nil)
	gate.Position = 0
	for i := range body {
		body[i].Position = i + 1
		body[i].Ready = false
		shifted := make([]int, 0, len(body[i].DependsOn)+1)
		for _, dep := range body[i].DependsOn {
			shifted = append(shifted, dep+1)
		}
		body[i].DependsOn = append(shifted, 0)
	}
	return append([]Segment{gate}, body...), nil
}

type preparedStep struct {
	Step
	index int
}

func prepare(steps []Step) ([]preparedStep, error) {
	prepared := make([]preparedStep, len(steps))
	seen := make(map[string]struct{}, len(steps))
	explicit := false
	for i, step := range steps {
		if step.Name == "" {
			return nil, &Error{Reason: "step name is empty"}
		}
		if _, ok := seen[step.Name]; ok {
			return nil, &Error{Reason: "duplicate step name", Name: step.Name}
		}
		seen[step.Name] = struct{}{}
		manual, err := normalizeManual(step.Manual)
		if err != nil {
			return nil, &Error{Reason: err.Error(), Name: step.Name}
		}
		step.Manual = manual
		step.DependsOn = append([]string(nil), step.DependsOn...)
		if len(step.DependsOn) > 0 {
			explicit = true
		}
		prepared[i] = preparedStep{Step: step, index: i}
	}
	if !explicit {
		for i := 1; i < len(prepared); i++ {
			prepared[i].DependsOn = []string{prepared[i-1].Name}
		}
	}
	byName := make(map[string]*preparedStep, len(prepared))
	for i := range prepared {
		byName[prepared[i].Name] = &prepared[i]
	}
	for i := range prepared {
		for _, dep := range prepared[i].DependsOn {
			if _, ok := byName[dep]; !ok {
				return nil, &Error{Reason: "missing dependency", Name: prepared[i].Name, Dependency: dep}
			}
			if dep == prepared[i].Name {
				return nil, &Error{Reason: "dependency cycle"}
			}
		}
	}
	if err := detectCycle(prepared); err != nil {
		return nil, err
	}
	return prepared, nil
}

func normalizeManual(manual *Manual) (*Manual, error) {
	if manual == nil || !manual.Enabled {
		return nil, nil
	}
	copyManual := *manual
	if copyManual.Blocking && copyManual.Optional {
		return nil, &Error{Reason: "manual step cannot be both blocking and optional"}
	}
	if !copyManual.Blocking && !copyManual.Optional {
		copyManual.Blocking = true
	}
	return &copyManual, nil
}

func detectCycle(steps []preparedStep) error {
	indegree := make(map[string]int, len(steps))
	outgoing := make(map[string][]string, len(steps))
	for _, step := range steps {
		indegree[step.Name] = len(step.DependsOn)
		for _, dep := range step.DependsOn {
			outgoing[dep] = append(outgoing[dep], step.Name)
		}
	}
	ready := make([]string, 0)
	for _, step := range steps {
		if indegree[step.Name] == 0 {
			ready = append(ready, step.Name)
		}
	}
	seen := 0
	for len(ready) > 0 {
		name := ready[0]
		ready = ready[1:]
		seen++
		for _, child := range outgoing[name] {
			indegree[child]--
			if indegree[child] == 0 {
				ready = append(ready, child)
			}
		}
	}
	if seen != len(steps) {
		return &Error{Reason: "dependency cycle"}
	}
	return nil
}

type group struct {
	id       string
	kind     Kind
	steps    []preparedStep
	minIndex int
	deps     map[string]struct{}
	manual   *Manual
}

func splitPrepared(steps []preparedStep) ([]Segment, error) {
	if len(steps) == 0 {
		return nil, nil
	}
	byName := make(map[string]preparedStep, len(steps))
	for _, step := range steps {
		byName[step.Name] = step
	}
	nearest := nearestManuals(steps, byName)

	groups := map[string]*group{}
	var order []string
	ensure := func(id string, kind Kind, manual *Manual, index int) *group {
		existing, ok := groups[id]
		if ok {
			if index < existing.minIndex {
				existing.minIndex = index
			}
			return existing
		}
		created := &group{
			id:       id,
			kind:     kind,
			minIndex: index,
			deps:     map[string]struct{}{},
			manual:   manual,
		}
		groups[id] = created
		order = append(order, id)
		return created
	}

	for _, step := range steps {
		if isManual(step.Step) {
			continue
		}
		key := gateKey(nearest[step.Name])
		id := "auto:" + key
		item := ensure(id, KindAuto, nil, step.index)
		item.steps = append(item.steps, step)
		for _, manualName := range nearest[step.Name] {
			item.deps["manual:"+manualName] = struct{}{}
		}
	}
	for _, step := range steps {
		if !isManual(step.Step) {
			continue
		}
		id := "manual:" + step.Name
		item := ensure(id, kindOf(*step.Manual), step.Manual, step.index)
		item.steps = append(item.steps, step)
		for _, dep := range step.DependsOn {
			dependency := byName[dep]
			if isManual(dependency.Step) {
				item.deps["manual:"+dependency.Name] = struct{}{}
				continue
			}
			item.deps["auto:"+gateKey(nearest[dependency.Name])] = struct{}{}
		}
	}

	sorted := topoGroups(order, groups)
	positionOf := make(map[string]int, len(sorted))
	for i, id := range sorted {
		positionOf[id] = i
	}
	result := make([]Segment, 0, len(sorted))
	for _, id := range sorted {
		item := groups[id]
		names := make([]string, len(item.steps))
		for i, step := range item.steps {
			names[i] = step.Name
		}
		var segment Segment
		if item.manual != nil {
			segment = manualSegment(*item.manual, names, inputsOf(item.steps))
		} else {
			segment = Segment{
				Kind:       KindAuto,
				StepNames:  names,
				Blocking:   true,
				NeedsAgent: len(names) > 0,
			}
		}
		for dep := range item.deps {
			if pos, ok := positionOf[dep]; ok {
				segment.DependsOn = append(segment.DependsOn, pos)
			}
		}
		slices.Sort(segment.DependsOn)
		segment.Position = len(result)
		segment.Ready = segment.Kind == KindAuto && segment.NeedsAgent && len(segment.DependsOn) == 0
		result = append(result, segment)
	}
	return result, nil
}

func manualSegment(manual Manual, names []string, inputs []Input) Segment {
	kind := KindManual
	// A gate with no steps only waits. Approval never starts a container.
	needsAgent := len(names) > 0
	if manual.Approval {
		kind = KindApproval
		needsAgent = false
	}
	return Segment{
		Kind:       kind,
		StepNames:  names,
		Blocking:   manual.Blocking,
		Optional:   manual.Optional,
		NeedsAgent: needsAgent,
		Protected:  manual.Protected,
		Timeout:    manual.Timeout,
		Message:    manual.Message,
		Inputs:     inputs,
	}
}

func inputsOf(steps []preparedStep) []Input {
	var out []Input
	seen := map[string]struct{}{}
	for _, step := range steps {
		for _, input := range step.Inputs {
			if _, ok := seen[input.Name]; ok {
				continue
			}
			seen[input.Name] = struct{}{}
			out = append(out, input)
		}
	}
	return out
}

func isManual(step Step) bool {
	return step.Manual != nil && step.Manual.Enabled
}

func kindOf(manual Manual) Kind {
	if manual.Approval {
		return KindApproval
	}
	return KindManual
}

func gateKey(names []string) string {
	return strings.Join(names, ",")
}

func nearestManuals(steps []preparedStep, byName map[string]preparedStep) map[string][]string {
	memo := map[string][]string{}
	var walk func(string) []string
	walk = func(name string) []string {
		if cached, ok := memo[name]; ok {
			return cached
		}
		set := map[string]struct{}{}
		for _, dep := range byName[name].DependsOn {
			if isManual(byName[dep].Step) {
				set[dep] = struct{}{}
				continue
			}
			for _, ancestor := range walk(dep) {
				set[ancestor] = struct{}{}
			}
		}
		names := make([]string, 0, len(set))
		for dep := range set {
			names = append(names, dep)
		}
		slices.Sort(names)
		memo[name] = names
		return names
	}
	for _, step := range steps {
		walk(step.Name)
	}
	return memo
}

func topoGroups(insertion []string, groups map[string]*group) []string {
	indegree := make(map[string]int, len(groups))
	for id, item := range groups {
		count := 0
		for dep := range item.deps {
			if _, ok := groups[dep]; ok {
				count++
			}
		}
		indegree[id] = count
	}
	remaining := append([]string(nil), insertion...)
	sorted := make([]string, 0, len(groups))
	for len(remaining) > 0 {
		pick := -1
		for i, id := range remaining {
			if indegree[id] != 0 {
				continue
			}
			if pick == -1 || groups[id].minIndex < groups[remaining[pick]].minIndex {
				pick = i
			}
		}
		if pick == -1 {
			// A cycle between segments means the step cycle check missed a case.
			// Keep the original insertion order rather than dropping steps.
			return insertion
		}
		id := remaining[pick]
		remaining = append(remaining[:pick], remaining[pick+1:]...)
		sorted = append(sorted, id)
		for other, item := range groups {
			if _, ok := item.deps[id]; ok {
				indegree[other]--
			}
		}
	}
	return sorted
}
