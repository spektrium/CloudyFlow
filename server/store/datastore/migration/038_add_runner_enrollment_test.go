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

type oldAgent038 struct {
	ID    int64  `xorm:"pk autoincr 'id'"`
	Token string `xorm:"token"`
}

func (oldAgent038) TableName() string { return "agents" }

type keptAgent038 struct {
	ID             int64  `xorm:"pk autoincr 'id'"`
	Token          string `xorm:"token"`
	State          string `xorm:"state"`
	EnrollmentUsed bool   `xorm:"enrollment_used"`
	RepoID         int64  `xorm:"repo_id"`
}

func (keptAgent038) TableName() string { return "agents" }

func TestAddRunnerEnrollmentKeepsTheToken(t *testing.T) {
	engine, closeDB := testDB(t, true)
	defer closeDB()

	sess := engine.NewSession()
	defer sess.Close()
	require.NoError(t, sess.Sync(new(oldAgent038)))
	_, err := sess.Insert(&oldAgent038{Token: "agent-token"})
	require.NoError(t, err)
	require.NoError(t, addRunnerEnrollment.MigrateSession(sess))
	require.NoError(t, sess.Commit())

	var got keptAgent038
	ok, err := engine.Where("token = ?", "agent-token").Get(&got)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, "agent-token", got.Token)
	assert.Empty(t, got.State)
	assert.False(t, got.EnrollmentUsed)
	assert.Zero(t, got.RepoID)
}
