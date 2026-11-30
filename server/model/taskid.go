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

package model

import (
	"fmt"
	"strconv"
	"strings"
)

// SegmentTaskID identifies one attempt of one segment.
// The same attempt always produces the same id. A new attempt produces a new id.
// The workflow id is the first field so the queue can still load the workflow.
func SegmentTaskID(workflowID, segmentID int64, attempt int) string {
	if attempt < 1 {
		attempt = 1
	}
	return fmt.Sprintf("%d:%d:%d", workflowID, segmentID, attempt)
}

// WorkflowIDFromTask reads the workflow id from a plain workflow task id
// or from a segment task id.
func WorkflowIDFromTask(taskID string) (int64, error) {
	head, _, _ := strings.Cut(taskID, ":")
	return strconv.ParseInt(head, 10, 64)
}

// ParseSegmentTask reports the segment and attempt when the id belongs to a segment.
// A plain workflow id returns ok false.
func ParseSegmentTask(taskID string) (workflowID, segmentID int64, attempt int, ok bool) {
	parts := strings.Split(taskID, ":")
	if len(parts) != 3 {
		return 0, 0, 0, false
	}
	var err error
	workflowID, err = strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, 0, 0, false
	}
	segmentID, err = strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, 0, 0, false
	}
	attempt, err = strconv.Atoi(parts[2])
	if err != nil || attempt < 1 {
		return 0, 0, 0, false
	}
	return workflowID, segmentID, attempt, true
}
