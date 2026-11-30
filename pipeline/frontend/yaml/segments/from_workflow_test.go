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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml"
)

func TestFromWorkflowCutsAtTheParsedManualBoundary(t *testing.T) {
	workflow, err := yaml.ParseString(`
steps:
  tofu validate:
    image: tofu
    commands: [validate]
  ansible lint:
    image: alpine
    commands: [lint]
  tofu plan:
    image: tofu
    commands: [plan]
    needs: [tofu validate, ansible lint]
  approve:
    approval: Confirm the plan
    needs: [tofu plan]
  tofu apply:
    image: tofu
    commands: [apply]
    needs: [approve]
`)
	require.NoError(t, err)

	got, err := FromWorkflow(workflow)
	require.NoError(t, err)
	assert.Equal(t, [][]string{
		{"tofu validate", "ansible lint", "tofu plan"},
		{"approve"},
		{"tofu apply"},
	}, names(got))
	assert.Equal(t, KindApproval, got[1].Kind)
	assert.False(t, got[1].NeedsAgent)
}

func TestFromWorkflowKeepsPlayMetadata(t *testing.T) {
	workflow, err := yaml.ParseString(`
steps:
  - name: approve
    approval:
      message: Применить план?
      timeout: 24h
      protected: true
    inputs:
      environment:
        type: select
        options: [staging, prod]
        required: true
      token:
        type: secret
        required: true
`)
	require.NoError(t, err)

	got, err := FromWorkflow(workflow)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.True(t, got[0].Protected)
	assert.Equal(t, "24h", got[0].Timeout)
	assert.Equal(t, "Применить план?", got[0].Message)
	require.Len(t, got[0].Inputs, 2)
	assert.Equal(t, "environment", got[0].Inputs[0].Name)
	assert.Equal(t, []string{"staging", "prod"}, got[0].Inputs[0].Options)
	assert.Equal(t, "secret", got[0].Inputs[1].Type)
	assert.Empty(t, got[0].Inputs[1].Default)
}
