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

// WebhookDelivery records one forge delivery. It stores the delivery id and
// the outcome, never the signing secret or the signature header.
type WebhookDelivery struct {
	ID       int64  `json:"id"        xorm:"pk autoincr 'id'"`
	ForgeID  int64  `json:"forge_id"  xorm:"UNIQUE(delivery) INDEX 'forge_id'"`
	RepoID   int64  `json:"repo_id"   xorm:"INDEX 'repo_id'"`
	Delivery string `json:"delivery"  xorm:"UNIQUE(delivery) VARCHAR(250) 'delivery'"`
	Event    string `json:"event"     xorm:"VARCHAR(64) 'event'"`
	Status   string `json:"status"    xorm:"VARCHAR(32) 'status'"`
	Created  int64  `json:"created"   xorm:"created"`
}

// TableName is the migration 037 table.
func (WebhookDelivery) TableName() string { return "webhook_deliveries" }
