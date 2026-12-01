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

package mocks

import "go.woodpecker-ci.org/woodpecker/v3/server/model"

func (m *MockStore) DeliveryCreate(row *model.WebhookDelivery) error {
	ret := m.Called(row)
	if len(ret) == 0 {
		panic("no return value specified for DeliveryCreate")
	}
	return ret.Error(0)
}

func (m *MockStore) DeliveryByKey(forgeID int64, key string) (*model.WebhookDelivery, error) {
	ret := m.Called(forgeID, key)
	if len(ret) == 0 {
		panic("no return value specified for DeliveryByKey")
	}
	var row *model.WebhookDelivery
	if ret.Get(0) != nil {
		row = ret.Get(0).(*model.WebhookDelivery)
	}
	return row, ret.Error(1)
}

func (m *MockStore) DeliveryList(forgeID int64) ([]*model.WebhookDelivery, error) {
	ret := m.Called(forgeID)
	if len(ret) == 0 {
		panic("no return value specified for DeliveryList")
	}
	var rows []*model.WebhookDelivery
	if ret.Get(0) != nil {
		rows = ret.Get(0).([]*model.WebhookDelivery)
	}
	return rows, ret.Error(1)
}
