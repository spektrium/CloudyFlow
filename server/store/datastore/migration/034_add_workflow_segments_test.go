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

package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddWorkflowSegments(t *testing.T) {
	engine, closeDB := testDB(t, true)
	defer closeDB()

	sess := engine.NewSession()
	defer sess.Close()
	require.NoError(t, addWorkflowSegments.MigrateSession(sess))
	require.NoError(t, sess.Commit())

	for _, table := range []string{"workflow_segments", "segment_attempts", "manual_decisions"} {
		exists, err := engine.IsTableExist(table)
		require.NoError(t, err)
		assert.Truef(t, exists, "table %s", table)
	}

	_, err := engine.Insert(&workflowSegment034{
		PipelineID: 9,
		WorkflowID: 3,
		Position:   1,
		Kind:       "manual",
		State:      "waiting",
		Blocking:   true,
		StepNames:  []string{"approve"},
	}, &workflowSegment034{
		PipelineID: 9,
		WorkflowID: 3,
		Position:   0,
		Kind:       "auto",
		State:      "success",
		StepNames:  []string{"plan"},
	})
	require.NoError(t, err)

	// A second session is the restart. Only the waiting row comes back.
	var waiting []workflowSegment034
	require.NoError(t, engine.Where("state = ?", "waiting").Find(&waiting))
	require.Len(t, waiting, 1)
	assert.Equal(t, []string{"approve"}, waiting[0].StepNames)

	_, err = engine.Insert(&workflowSegment034{
		PipelineID: 9,
		WorkflowID: 3,
		Position:   1,
		Kind:       "manual",
		State:      "waiting",
	})
	require.Error(t, err)
}
