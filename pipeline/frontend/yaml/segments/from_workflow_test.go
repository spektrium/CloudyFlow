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
    depends_on: [tofu validate, ansible lint]
  approve:
    manual:
      approval: true
    depends_on: [tofu plan]
  tofu apply:
    image: tofu
    commands: [apply]
    depends_on: [approve]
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
