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

func (m *MockStore) CountAdmins() (int64, error) {
	ret := m.Called()
	if len(ret) == 0 {
		panic("no return value specified for CountAdmins")
	}
	return ret.Get(0).(int64), ret.Error(1)
}

func (m *MockStore) ListPasswordUsers() ([]*model.User, error) {
	ret := m.Called()
	if len(ret) == 0 {
		panic("no return value specified for ListPasswordUsers")
	}
	var users []*model.User
	if ret.Get(0) != nil {
		users = ret.Get(0).([]*model.User)
	}
	return users, ret.Error(1)
}

func (m *MockStore) PersonalTokenCreate(token *model.PersonalToken) error {
	ret := m.Called(token)
	if len(ret) == 0 {
		panic("no return value specified for PersonalTokenCreate")
	}
	return ret.Error(0)
}

func (m *MockStore) PersonalTokenList(userID int64) ([]*model.PersonalToken, error) {
	ret := m.Called(userID)
	if len(ret) == 0 {
		panic("no return value specified for PersonalTokenList")
	}
	var tokens []*model.PersonalToken
	if ret.Get(0) != nil {
		tokens = ret.Get(0).([]*model.PersonalToken)
	}
	return tokens, ret.Error(1)
}

func (m *MockStore) PersonalTokenByHash(hash string) (*model.PersonalToken, error) {
	ret := m.Called(hash)
	if len(ret) == 0 {
		panic("no return value specified for PersonalTokenByHash")
	}
	var token *model.PersonalToken
	if ret.Get(0) != nil {
		token = ret.Get(0).(*model.PersonalToken)
	}
	return token, ret.Error(1)
}

func (m *MockStore) PersonalTokenUpdate(token *model.PersonalToken) error {
	ret := m.Called(token)
	if len(ret) == 0 {
		panic("no return value specified for PersonalTokenUpdate")
	}
	return ret.Error(0)
}
