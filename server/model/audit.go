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

package model

// AuditEvent records who did what. Meta must not hold secret values, tokens,
// or the body of a secret input.
type AuditEvent struct {
	ID          int64             `xorm:"pk autoincr 'id'" json:"id"`
	Created     int64             `xorm:"INDEX 'created'"  json:"created"`
	ActorUserID int64             `xorm:"actor_user_id"    json:"actor_user_id"`
	Action      string            `xorm:"INDEX 'action'"   json:"action"`
	RepoID      int64             `xorm:"INDEX 'repo_id'"  json:"repo_id"`
	ObjectType  string            `xorm:"object_type"      json:"object_type"`
	ObjectID    int64             `xorm:"object_id"        json:"object_id"`
	Result      string            `xorm:"result"           json:"result"`
	RequestID   string            `xorm:"request_id"       json:"request_id"`
	Meta        map[string]string `xorm:"json 'meta'"      json:"meta,omitempty"`
}

// TableName is the migration 035 table.
func (AuditEvent) TableName() string { return "audit_events" }
