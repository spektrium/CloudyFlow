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

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

func TestValidateInputsDropsSecretsAndChecksTypes(t *testing.T) {
	schema := []model.SegmentInput{
		{Name: "environment", Type: "select", Required: true, Options: []string{"staging", "prod"}},
		{Name: "token", Type: "secret", Required: true},
		{Name: "debug", Type: "boolean", Default: "false"},
		{Name: "count", Type: "integer"},
	}

	_, _, err := ValidateInputs(schema, map[string]string{"environment": "nope", "token": "secret"})
	require.Error(t, err)

	stored, secrets, err := ValidateInputs(schema, map[string]string{
		"token":       "s3cr3t-token",
		"environment": "staging",
		"count":       "3",
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"environment": "staging", "debug": "false", "count": "3"}, stored)
	assert.Equal(t, map[string]string{"token": "s3cr3t-token"}, secrets)
	assert.NotContains(t, stored, "token")
}

func TestRequestHashIgnoresKeyOrder(t *testing.T) {
	left := requestHash(ActionPlay, map[string]string{"environment": "staging", "count": "1"})
	right := requestHash(ActionPlay, map[string]string{"count": "1", "environment": "staging"})
	assert.Equal(t, left, right)
	assert.NotEqual(t, left, requestHash(ActionSkip, map[string]string{"environment": "staging", "count": "1"}))
}
