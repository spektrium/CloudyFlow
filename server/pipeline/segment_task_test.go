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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompileSegmentConfigInjectsInputsAndMasksSecrets(t *testing.T) {
	compiled, err := compileSegmentConfig([]byte(`
steps:
  - name: deploy
    image: alpine
    commands: [echo]
    approval: true
`), []string{"deploy"}, 1)
	require.NoError(t, err)

	applyStepInputs(compiled, []string{"deploy"}, map[string]string{"environment": "staging"}, map[string]string{"token": "s3cr3t-token"})

	var environment, token string
	for _, stage := range compiled.Stages {
		for _, step := range stage.Steps {
			if step.Name != "deploy" {
				continue
			}
			environment = step.Environment["environment"]
			token = step.Environment["token"]
		}
	}
	assert.Equal(t, "staging", environment)
	assert.Equal(t, "s3cr3t-token", token)
	require.NotEmpty(t, compiled.Secrets)
	assert.Equal(t, "token", compiled.Secrets[0].Name)
	assert.Equal(t, "s3cr3t-token", compiled.Secrets[0].Value)
}
