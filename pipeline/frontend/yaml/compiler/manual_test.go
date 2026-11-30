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

package compiler

import (
	"testing"

	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/metadata"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml"
)

func TestCompileRejectsManualUntilSegmentsRun(t *testing.T) {
	workflow, err := yaml.ParseString(`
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
	require.NoError(t, err)

	compiler := New(WithMetadata(metadata.Metadata{}), WithPrefix("test"))
	_, err = compiler.Compile(workflow)
	require.ErrorContains(t, err, "not executed yet")
}

func TestCompileStillBuildsAWorkflowWithoutManual(t *testing.T) {
	workflow, err := yaml.ParseString(`
steps:
  build:
    image: golang
    commands: [go test]
`)
	require.NoError(t, err)

	compiler := New(WithMetadata(metadata.Metadata{}), WithPrefix("test"))
	config, err := compiler.Compile(workflow)
	require.NoError(t, err)
	require.NotNil(t, config)
}
