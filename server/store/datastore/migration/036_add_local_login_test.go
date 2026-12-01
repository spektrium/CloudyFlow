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

package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddLocalLoginKeepsTheOAuthToken(t *testing.T) {
	engine, closeDB := testDB(t, true)
	defer closeDB()

	sess := engine.NewSession()
	defer sess.Close()
	require.NoError(t, sess.Sync(new(oldUser036)))
	_, err := sess.Insert(&oldUser036{Login: "forge-user", AccessToken: "oauth-token"})
	require.NoError(t, err)
	require.NoError(t, addLocalLogin.MigrateSession(sess))
	require.NoError(t, sess.Commit())

	var got keptUser036
	ok, err := engine.Where("login = ?", "forge-user").Get(&got)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, "oauth-token", got.AccessToken)
	assert.Empty(t, got.PasswordHash)
	assert.Empty(t, got.AuthMethod)

	exists, err := engine.IsTableExist("personal_tokens")
	require.NoError(t, err)
	assert.True(t, exists)
}

type oldUser036 struct {
	ID          int64  `xorm:"pk autoincr 'id'"`
	Login       string `xorm:"login"`
	AccessToken string `xorm:"TEXT 'access_token'"`
}

func (oldUser036) TableName() string { return "users" }

type keptUser036 struct {
	Login        string `xorm:"login"`
	AccessToken  string `xorm:"TEXT 'access_token'"`
	PasswordHash string `xorm:"TEXT 'password_hash'"`
	AuthMethod   string `xorm:"'auth_method'"`
}

func (keptUser036) TableName() string { return "users" }
