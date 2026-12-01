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
	"fmt"

	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
)

// Backup before this migration: copy the sqlite file, or dump MySQL/Postgres.
// Restore is replacing that copy. The migration adds agent columns. It does
// not delete agents or rewrite their tokens.

type agentEnrollment038 struct {
	ID                int64  `xorm:"pk autoincr 'id'"`
	State             string `xorm:"VARCHAR(32) 'state'"`
	EnrollmentExpires int64  `xorm:"enrollment_expires"`
	EnrollmentUsed    bool   `xorm:"enrollment_used"`
	RepoID            int64  `xorm:"INDEX 'repo_id'"`
}

func (agentEnrollment038) TableName() string { return "agents" }

var addRunnerEnrollment = xormigrate.Migration{
	ID: "add-runner-enrollment",
	MigrateSession: func(sess *xorm.Session) error {
		if err := sess.Sync(new(agentEnrollment038)); err != nil {
			return fmt.Errorf("sync runner enrollment: %w", err)
		}
		return nil
	},
}
