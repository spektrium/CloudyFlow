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

package datastore

import (
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/store/types"
)

func (s storage) DeliveryCreate(row *model.WebhookDelivery) error {
	return wrapInsert(s.engine.Insert(row))
}

func (s storage) DeliveryByKey(forgeID int64, key string) (*model.WebhookDelivery, error) {
	if key == "" {
		return nil, types.ErrRecordNotExist
	}
	row := new(model.WebhookDelivery)
	err := wrapGet(s.engine.Where("forge_id = ? AND delivery = ?", forgeID, key).Get(row))
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (s storage) DeliveryList(forgeID int64) ([]*model.WebhookDelivery, error) {
	rows := make([]*model.WebhookDelivery, 0)
	return rows, s.engine.Where("forge_id = ?", forgeID).Desc("id").Limit(50).Find(&rows)
}
