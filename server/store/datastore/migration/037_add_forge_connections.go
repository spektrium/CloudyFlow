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
// Restore is replacing that copy. The migration adds forge columns and the
// delivery table. It does not delete forges or rewrite OAuth secrets.

type forgeConnection037 struct {
	ID        int64  `xorm:"pk autoincr 'id'"`
	Status    string `xorm:"VARCHAR(32) 'status'"`
	LastError string `xorm:"TEXT 'last_error'"`
	Access    string `xorm:"VARCHAR(32) 'access'"`
}

func (forgeConnection037) TableName() string { return "forges" }

type webhookDelivery037 struct {
	ID       int64  `xorm:"pk autoincr 'id'"`
	ForgeID  int64  `xorm:"UNIQUE(delivery) 'forge_id'"`
	RepoID   int64  `xorm:"INDEX 'repo_id'"`
	Delivery string `xorm:"UNIQUE(delivery) VARCHAR(250) 'delivery'"`
	Event    string `xorm:"VARCHAR(64) 'event'"`
	Status   string `xorm:"VARCHAR(32) 'status'"`
	Created  int64  `xorm:"created"`
}

func (webhookDelivery037) TableName() string { return "webhook_deliveries" }

var addForgeConnections = xormigrate.Migration{
	ID: "add-forge-connections",
	MigrateSession: func(sess *xorm.Session) error {
		if err := sess.Sync(new(forgeConnection037), new(webhookDelivery037)); err != nil {
			return fmt.Errorf("sync forge connections: %w", err)
		}
		return nil
	},
}
