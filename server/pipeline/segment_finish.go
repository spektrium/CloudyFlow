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
	"time"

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
	current, err := findSegment(rows, segmentID)
	if err != nil {
		return nil, err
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
		updated = append(updated, openReady(rows)...)
	}
	return finishView(rows, current, outcome, updated), nil
}

// StampWaiting sets the deadline the first time a segment begins to wait.
// A segment without a timeout never expires.
func StampWaiting(row *model.WorkflowSegment, now time.Time) {
	if row == nil || row.State != model.SegmentStateWaiting || row.Timeout == "" || row.TimeoutAt != 0 {
		return
	}
	duration, err := time.ParseDuration(row.Timeout)
	if err != nil || duration <= 0 {
		return
	}
	if now.IsZero() {
		now = time.Now()
	}
	row.TimeoutAt = now.Add(duration).Unix()
}

func segmentOpen(state model.SegmentState) bool {
	switch state {
	case model.SegmentStatePending, model.SegmentStateWaiting, model.SegmentStateQueued, model.SegmentStateRunning:
		return true
	default:
		return false
	}
}

// EndSegment records skip or cancel. Dependents of the closed segment are
// skipped or canceled. An optional segment that does not depend on it is left
// alone. A pending segment whose dependencies are now satisfied is opened.
func EndSegment(rows []*model.WorkflowSegment, segmentID int64, outcome model.SegmentState, reason string) (*SegmentFinish, error) {
	current, err := findSegment(rows, segmentID)
	if err != nil {
		return nil, err
	}
	current.State = outcome
	if reason != "" {
		current.Reason = reason
	}
	updated := []*model.WorkflowSegment{current}
	updated = append(updated, cascadeClosed(rows, reason)...)
	if outcome == model.SegmentStateSkipped || outcome == model.SegmentStateCanceled {
		updated = append(updated, openReady(rows)...)
	}
	return finishView(rows, current, outcome, updated), nil
}

func findSegment(rows []*model.WorkflowSegment, segmentID int64) (*model.WorkflowSegment, error) {
	for _, row := range rows {
		if row != nil && row.ID == segmentID {
			return row, nil
		}
	}
	return nil, fmt.Errorf("segment %d not found", segmentID)
}

func finishView(rows []*model.WorkflowSegment, current *model.WorkflowSegment, outcome model.SegmentState, updated []*model.WorkflowSegment) *SegmentFinish {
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
	}
}

// openReady moves a pending segment to waiting or queued once every dependency
// has succeeded. A skipped or canceled dependency does not count: the dependent
// is closed by cascadeClosed instead of being started.
func openReady(rows []*model.WorkflowSegment) []*model.WorkflowSegment {
	byPosition := indexSegments(rows)
	var updated []*model.WorkflowSegment
	for _, row := range rows {
		if row == nil || row.State != model.SegmentStatePending {
			continue
		}
		ready, blocked := dependencyState(row, byPosition)
		if !ready || blocked {
			continue
		}
		switch row.Kind {
		case model.SegmentKindManual, model.SegmentKindApproval:
			row.State = model.SegmentStateWaiting
		default:
			if len(row.StepNames) == 0 {
				row.State = model.SegmentStateSuccess
			} else {
				row.State = model.SegmentStateQueued
				if row.Attempt < 1 {
					row.Attempt = 1
				}
			}
		}
		updated = append(updated, row)
	}
	return updated
}

func cascadeClosed(rows []*model.WorkflowSegment, reason string) []*model.WorkflowSegment {
	byPosition := indexSegments(rows)
	var updated []*model.WorkflowSegment
	for {
		moved := false
		for _, row := range rows {
			if row == nil || (row.State != model.SegmentStatePending && row.State != model.SegmentStateWaiting) {
				continue
			}
			skipped, canceled := false, false
			for _, dep := range row.DependsOn {
				parent := byPosition[dep]
				if parent == nil {
					continue
				}
				switch parent.State {
				case model.SegmentStateSkipped:
					skipped = true
				case model.SegmentStateCanceled:
					canceled = true
				}
			}
			if !skipped && !canceled {
				continue
			}
			if row.Optional || (skipped && !canceled) {
				row.State = model.SegmentStateSkipped
			} else {
				row.State = model.SegmentStateCanceled
				if row.Reason == "" {
					row.Reason = reason
				}
			}
			updated = append(updated, row)
			moved = true
		}
		if !moved {
			return updated
		}
	}
}

func indexSegments(rows []*model.WorkflowSegment) map[int]*model.WorkflowSegment {
	byPosition := make(map[int]*model.WorkflowSegment, len(rows))
	for _, row := range rows {
		if row != nil {
			byPosition[row.Position] = row
		}
	}
	return byPosition
}

func dependencyState(row *model.WorkflowSegment, byPosition map[int]*model.WorkflowSegment) (ready bool, blocked bool) {
	for _, dep := range row.DependsOn {
		parent := byPosition[dep]
		if parent == nil {
			return false, false
		}
		switch parent.State {
		case model.SegmentStateSuccess:
		case model.SegmentStateSkipped, model.SegmentStateCanceled:
			return false, true
		default:
			return false, false
		}
	}
	return true, false
}
