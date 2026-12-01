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
// Restore is replacing that copy. The migration adds columns and one table.
// It does not delete users, rewrite OAuth tokens, or set a password.

type userLocalLogin036 struct {
	ID           int64  `xorm:"pk autoincr 'id'"`
	AccessToken  string `xorm:"TEXT 'access_token'"`
	PasswordHash string `xorm:"TEXT 'password_hash'"`
	AuthMethod   string `xorm:"'auth_method'"`
	Disabled     bool   `xorm:"disabled"`
	FailedLogins int    `xorm:"failed_logins"`
	LockedUntil  int64  `xorm:"locked_until"`
}

func (userLocalLogin036) TableName() string { return "users" }

type personalToken036 struct {
	ID        int64  `xorm:"pk autoincr 'id'"`
	UserID    int64  `xorm:"INDEX 'user_id'"`
	Name      string `xorm:"name"`
	TokenHash string `xorm:"UNIQUE 'token_hash'"`
	Expires   int64  `xorm:"expires"`
	Revoked   bool   `xorm:"revoked"`
	Created   int64  `xorm:"created"`
}

func (personalToken036) TableName() string { return "personal_tokens" }

var addLocalLogin = xormigrate.Migration{
	ID: "add-local-login",
	MigrateSession: func(sess *xorm.Session) error {
		if err := sess.Sync(new(userLocalLogin036), new(personalToken036)); err != nil {
			return fmt.Errorf("sync local login: %w", err)
		}
		return nil
	},
}
