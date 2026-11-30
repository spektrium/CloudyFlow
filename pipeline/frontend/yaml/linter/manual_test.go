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

package linter_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml/linter"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml/linter/schema"
)

func lintManual(t *testing.T, data string, opts ...linter.Option) error {
	t.Helper()
	workflow, err := yaml.ParseString(data)
	require.NoError(t, err)
	return linter.New(opts...).Lint([]*linter.WorkflowConfig{{
		File:      ".woodpecker.yaml",
		RawConfig: data,
		Workflow:  workflow,
	}})
}

func TestManualIsRejectedUntilExecutionExists(t *testing.T) {
	err := lintManual(t, `
when:
  event: push
steps:
  build:
    image: golang
    commands: [go test]
  approve:
    image: alpine
    commands: [echo ok]
    manual: true
    depends_on: [build]
`)
	require.Error(t, err)
	assert.ErrorContains(t, err, "not executed yet")
}

func TestManualShapeCanBeAcceptedWithoutExecutingIt(t *testing.T) {
	data := `
when:
  event: push
steps:
  approve:
    manual:
      approval: true
      timeout: 24h
    inputs:
      environment:
        type: select
        options: [dev, staging]
`
	schemaErrors, err := schema.LintString(data)
	require.NoError(t, err, "schema errors: %v", schemaErrors)

	err = lintManual(t, data, linter.WithManualExecution(true))
	require.NoError(t, err)
}

func TestManualRejectsABadTimeoutAndASecretDefault(t *testing.T) {
	err := lintManual(t, `
when:
  event: push
steps:
  approve:
    image: alpine
    commands: [echo ok]
    manual:
      timeout: tomorrow
    inputs:
      token:
        type: secret
        default: hidden
`, linter.WithManualExecution(true))
	require.Error(t, err)
	assert.ErrorContains(t, err, "timeout")
	assert.ErrorContains(t, err, "secret input")
}

func TestOrdinaryConfigStillLints(t *testing.T) {
	err := lintManual(t, `
when:
  event: push
steps:
  build:
    image: golang
    commands: [go test]
`)
	require.NoError(t, err)
}
