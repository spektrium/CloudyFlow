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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSegmentTaskIDStaysStableForTheSameAttempt(t *testing.T) {
	first := SegmentTaskID(9, 3, 1)
	second := SegmentTaskID(9, 3, 1)
	assert.Equal(t, "9:3:1", first)
	assert.Equal(t, first, second)
	assert.NotEqual(t, first, SegmentTaskID(9, 3, 2))
}

func TestWorkflowIDFromTaskReadsBothShapes(t *testing.T) {
	plain, err := WorkflowIDFromTask("9")
	require.NoError(t, err)
	assert.Equal(t, int64(9), plain)

	segment, err := WorkflowIDFromTask("9:3:1")
	require.NoError(t, err)
	assert.Equal(t, int64(9), segment)

	_, segmentID, attempt, ok := ParseSegmentTask("9:3:1")
	assert.True(t, ok)
	assert.Equal(t, int64(3), segmentID)
	assert.Equal(t, 1, attempt)
	_, _, _, ok = ParseSegmentTask("9")
	assert.False(t, ok)
}
