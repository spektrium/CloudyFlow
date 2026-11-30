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

// Frozen copy of audit_events. Later fields are added by syncAll.
type auditEvent035 struct {
	ID          int64             `xorm:"pk autoincr 'id'"`
	Created     int64             `xorm:"INDEX 'created'"`
	ActorUserID int64             `xorm:"actor_user_id"`
	Action      string            `xorm:"INDEX 'action'"`
	RepoID      int64             `xorm:"INDEX 'repo_id'"`
	ObjectType  string            `xorm:"object_type"`
	ObjectID    int64             `xorm:"object_id"`
	Result      string            `xorm:"result"`
	RequestID   string            `xorm:"request_id"`
	Meta        map[string]string `xorm:"json 'meta'"`
}

func (auditEvent035) TableName() string { return "audit_events" }

var addAuditEvents = xormigrate.Migration{
	ID: "add-audit-events",
	MigrateSession: func(sess *xorm.Session) error {
		if err := sess.Sync(new(auditEvent035)); err != nil {
			return fmt.Errorf("sync audit events: %w", err)
		}
		return nil
	},
}
