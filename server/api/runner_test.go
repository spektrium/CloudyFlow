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

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRunnerCommandUsesTheRealBinary(t *testing.T) {
	command, note := runnerCommand("https://ci.example", ":9000", "docker", "secret-value")
	assert.Contains(t, command, "WOODPECKER_SERVER=ci.example:9000")
	assert.Contains(t, command, "WOODPECKER_AGENT_SECRET=secret-value")
	assert.Contains(t, command, "WOODPECKER_BACKEND=docker")
	assert.Contains(t, command, "woodpecker-agent")
	assert.NotContains(t, command, "ghcr.io")
	assert.NotContains(t, command, "docker.io")
	assert.Contains(t, note, "docker/Dockerfile.agent.multiarch")
}
