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

type oldForge037 struct {
	ID                int64  `xorm:"pk autoincr 'id'"`
	URL               string `xorm:"url"`
	OAuthClientSecret string `xorm:"oauth_client_secret"`
}

func (oldForge037) TableName() string { return "forges" }

type keptForge037 struct {
	ID                int64  `xorm:"pk autoincr 'id'"`
	URL               string `xorm:"url"`
	OAuthClientSecret string `xorm:"oauth_client_secret"`
	Status            string `xorm:"status"`
	Access            string `xorm:"access"`
}

func (keptForge037) TableName() string { return "forges" }

func TestAddForgeConnectionsKeepsTheSecret(t *testing.T) {
	engine, closeDB := testDB(t, true)
	defer closeDB()

	sess := engine.NewSession()
	defer sess.Close()
	require.NoError(t, sess.Sync(new(oldForge037)))
	_, err := sess.Insert(&oldForge037{URL: "https://git.example", OAuthClientSecret: "oauth-secret"})
	require.NoError(t, err)
	require.NoError(t, addForgeConnections.MigrateSession(sess))
	require.NoError(t, sess.Commit())

	var got keptForge037
	ok, err := engine.Where("url = ?", "https://git.example").Get(&got)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, "oauth-secret", got.OAuthClientSecret)
	assert.Empty(t, got.Status)
	assert.Empty(t, got.Access)
	exists, err := engine.IsTableExist(new(webhookDelivery037))
	require.NoError(t, err)
	assert.True(t, exists)
}
