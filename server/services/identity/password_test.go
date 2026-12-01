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

package identity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

func TestPasswordHashRejectsAShortValue(t *testing.T) {
	_, err := HashPassword("short")
	require.ErrorIs(t, err, ErrPasswordRejected)
	hash, err := HashPassword("a-long-password")
	require.NoError(t, err)
	assert.True(t, CheckPassword(hash, "a-long-password"))
	assert.False(t, CheckPassword(hash, "a-long-password-other"))
	assert.NotContains(t, hash, "a-long-password")
}

func TestSameSecretIgnoresEmptyValues(t *testing.T) {
	assert.True(t, SameSecret("setup-secret", "setup-secret"))
	assert.False(t, SameSecret("setup-secret", "other-secret"))
	assert.False(t, SameSecret("", "setup-secret"))
	assert.False(t, SameSecret("setup-secret", ""))
}

func TestFindPasswordUserDoesNotUseAForgeEmail(t *testing.T) {
	local := &model.User{ID: 1, Login: "rushby", Email: "rushby@example.com", AuthMethod: model.AuthMethodLocal, PasswordHash: "hash"}
	forge := &model.User{ID: 2, Login: "other", Email: "rushby@example.com", PasswordHash: "hash"}
	got, err := FindPasswordUser([]*model.User{forge, local}, "rushby@example.com")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, int64(1), got.ID)

	got, err = FindPasswordUser([]*model.User{forge}, "rushby@example.com")
	require.NoError(t, err)
	assert.Nil(t, got)

	got, err = FindPasswordUser([]*model.User{forge, local}, "other")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, int64(2), got.ID)
}

func TestFailureLockClearsAfterSuccess(t *testing.T) {
	user := &model.User{}
	now := time.Unix(1_800_000_000, 0)
	for range FailureLimit - 1 {
		NoteFailure(user, now)
	}
	assert.False(t, Locked(user, now))
	NoteFailure(user, now)
	assert.True(t, Locked(user, now))
	NoteSuccess(user)
	assert.False(t, Locked(user, now))
}
