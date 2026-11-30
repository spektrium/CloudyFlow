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
	"time"

	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/builder"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml/segments"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
)

// persistSegments writes the segment plan and copies the new ids back onto the
// items so task ids can include them. A workflow without a manual boundary is
// left as one task and gets no rows.
func persistSegments(store store.Store, pipeline *model.Pipeline, items []*builder.Item) error {
	for _, item := range items {
		if item == nil || item.Workflow == nil || len(item.Segments) == 0 {
			continue
		}
		for i := range item.Segments {
			segment := &item.Segments[i]
			state := model.SegmentStatePending
			attempt := 0
			switch {
			case segment.Ready && segment.NeedsAgent:
				state = model.SegmentStateQueued
				attempt = 1
			case len(segment.DependsOn) == 0 && segment.Kind != string(model.SegmentKindAuto):
				state = model.SegmentStateWaiting
			}
			row := &model.WorkflowSegment{
				PipelineID: pipeline.ID,
				WorkflowID: item.Workflow.ID,
				Position:   segment.Position,
				Kind:       model.SegmentKind(segment.Kind),
				State:      state,
				Blocking:   segment.Blocking,
				Optional:   segment.Optional,
				Protected:  segment.Protected,
				Timeout:    segment.Timeout,
				Message:    segment.Message,
				Inputs:     segmentInputs(segment.Inputs),
				StepNames:  segment.StepNames,
				DependsOn:  segment.DependsOn,
				Attempt:    attempt,
			}
			if state == model.SegmentStateWaiting {
				StampWaiting(row, time.Now())
			}
			if err := store.SegmentCreate(row); err != nil {
				return err
			}
			segment.ID = row.ID
			segment.Attempt = attempt
		}
	}
	return nil
}

func segmentInputs(inputs []segments.Input) []model.SegmentInput {
	if len(inputs) == 0 {
		return nil
	}
	out := make([]model.SegmentInput, len(inputs))
	for i, input := range inputs {
		out[i] = model.SegmentInput{
			Name:     input.Name,
			Type:     input.Type,
			Required: input.Required,
			Options:  append([]string(nil), input.Options...),
			Default:  input.Default,
		}
	}
	return out
}
