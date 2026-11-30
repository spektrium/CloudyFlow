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
	"fmt"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

// SegmentFinish is the result of recording one segment attempt.
// WorkflowDone is false while a later segment is still pending or waiting.
type SegmentFinish struct {
	WorkflowDone bool
	Failure      bool
	// KeepSteps are step names that must stay pending. They belong to a segment
	// that has not run.
	KeepSteps map[string]struct{}
	Updated   []*model.WorkflowSegment
}

// FinishSegment applies the outcome of one segment and opens the next manual
// gates whose dependencies have succeeded. It does not enqueue anything.
func FinishSegment(rows []*model.WorkflowSegment, segmentID int64, outcome model.SegmentState) (*SegmentFinish, error) {
	var current *model.WorkflowSegment
	for _, row := range rows {
		if row != nil && row.ID == segmentID {
			current = row
			break
		}
	}
	if current == nil {
		return nil, fmt.Errorf("segment %d not found", segmentID)
	}
	current.State = outcome
	updated := []*model.WorkflowSegment{current}

	if current.Blocking && (outcome == model.SegmentStateFailure || outcome == model.SegmentStateError || outcome == model.SegmentStateCanceled) {
		for _, row := range rows {
			if row == nil || row.ID == current.ID || !segmentOpen(row.State) {
				continue
			}
			row.State = model.SegmentStateSkipped
			updated = append(updated, row)
		}
	}

	if outcome == model.SegmentStateSuccess {
		succeeded := map[int]bool{}
		for _, row := range rows {
			if row == nil {
				continue
			}
			if row.State == model.SegmentStateSuccess || row.State == model.SegmentStateSkipped {
				succeeded[row.Position] = true
			}
		}
		for _, row := range rows {
			if row == nil || row.State != model.SegmentStatePending {
				continue
			}
			if row.Kind != model.SegmentKindManual && row.Kind != model.SegmentKindApproval {
				continue
			}
			if !segmentDepsDone(row, succeeded) {
				continue
			}
			row.State = model.SegmentStateWaiting
			updated = append(updated, row)
		}
	}

	done := true
	keep := map[string]struct{}{}
	for _, row := range rows {
		if row == nil || !segmentOpen(row.State) {
			continue
		}
		done = false
		if row.ID == current.ID {
			continue
		}
		for _, name := range row.StepNames {
			keep[name] = struct{}{}
		}
	}
	return &SegmentFinish{
		WorkflowDone: done,
		Failure:      outcome == model.SegmentStateFailure || outcome == model.SegmentStateError,
		KeepSteps:    keep,
		Updated:      updated,
	}, nil
}

func segmentOpen(state model.SegmentState) bool {
	switch state {
	case model.SegmentStatePending, model.SegmentStateWaiting, model.SegmentStateQueued, model.SegmentStateRunning:
		return true
	default:
		return false
	}
}

func segmentDepsDone(row *model.WorkflowSegment, succeeded map[int]bool) bool {
	for _, dep := range row.DependsOn {
		if !succeeded[dep] {
			return false
		}
	}
	return true
}
