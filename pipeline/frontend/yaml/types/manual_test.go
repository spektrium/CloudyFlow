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

package types_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml"
)

func TestParseManualShorthandAndObject(t *testing.T) {
	workflow, err := yaml.ParseString(`
steps:
  plan:
    image: tofu
    commands: [plan]
  approve:
    manual:
      approval: true
      confirmation: Apply infrastructure changes?
      timeout: 24h
    depends_on: [plan]
  apply:
    image: tofu
    commands: [apply]
    manual: true
    depends_on: [approve]
    inputs:
      environment:
        type: select
        options: [dev, staging]
        default: dev
`)
	require.NoError(t, err)
	require.Len(t, workflow.Steps.ContainerList, 3)

	plan := workflow.Steps.ContainerList[0]
	assert.False(t, plan.Manual.Enabled)

	approve := workflow.Steps.ContainerList[1]
	assert.True(t, approve.Manual.Enabled)
	assert.True(t, approve.Manual.Blocking)
	assert.True(t, approve.Manual.Approval)
	assert.Equal(t, "24h", approve.Manual.Timeout)
	assert.Equal(t, "Apply infrastructure changes?", approve.Manual.Confirmation)

	apply := workflow.Steps.ContainerList[2]
	assert.True(t, apply.Manual.Enabled)
	assert.True(t, apply.Manual.Blocking)
	assert.False(t, apply.Manual.Optional)
	assert.Equal(t, "select", apply.Inputs["environment"].Type)
}

func TestParseWorkflowManual(t *testing.T) {
	workflow, err := yaml.ParseString(`
manual:
  optional: true
steps:
  lint:
    image: alpine
    commands: [lint]
`)
	require.NoError(t, err)
	assert.True(t, workflow.Manual.Enabled)
	assert.True(t, workflow.Manual.Optional)
	assert.False(t, workflow.Manual.Blocking)
}

func TestParseRejectsBlockingAndOptionalManual(t *testing.T) {
	_, err := yaml.ParseString(`
steps:
  approve:
    image: alpine
    commands: [echo]
    manual:
      blocking: true
      optional: true
`)
	require.Error(t, err)
}

func TestParseConfigWithoutManualIsUnchanged(t *testing.T) {
	workflow, err := yaml.ParseString(`
steps:
  build:
    image: golang
    commands: [go test]
`)
	require.NoError(t, err)
	require.Len(t, workflow.Steps.ContainerList, 1)
	assert.False(t, workflow.Manual.Enabled)
	assert.False(t, workflow.Steps.ContainerList[0].Manual.Enabled)
}
