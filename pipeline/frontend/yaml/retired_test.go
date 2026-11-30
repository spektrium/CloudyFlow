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

package yaml_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml"
)

func TestParseRejectsRetiredPipelineKeys(t *testing.T) {
	_, err := yaml.ParseString(`
steps:
  build:
    image: alpine
    commands: [echo]
    depends_on: [lint]
`)
	require.ErrorContains(t, err, "use needs")

	_, err = yaml.ParseString(`
steps:
  build:
    image: alpine
    commands: [echo]
    manual: true
`)
	require.ErrorContains(t, err, "use approval")
}

func TestParseKeepsManualPipelineEvent(t *testing.T) {
	workflow, err := yaml.ParseString(`
when:
  event: manual
steps:
  build:
    image: alpine
    commands: [echo]
`)
	require.NoError(t, err)
	require.False(t, workflow.Steps.ContainerList[0].Manual.Enabled)
}
