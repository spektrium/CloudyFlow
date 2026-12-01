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

func (s storage) PersonalTokenCreate(token *model.PersonalToken) error {
	return wrapInsert(s.engine.Insert(token))
}

func (s storage) PersonalTokenList(userID int64) ([]*model.PersonalToken, error) {
	tokens := make([]*model.PersonalToken, 0)
	return tokens, s.engine.Where("user_id = ?", userID).OrderBy("id").Find(&tokens)
}

func (s storage) PersonalTokenByHash(hash string) (*model.PersonalToken, error) {
	if hash == "" {
		return nil, types.ErrRecordNotExist
	}
	token := new(model.PersonalToken)
	return token, wrapGet(s.engine.Where("token_hash = ?", hash).Get(token))
}

func (s storage) PersonalTokenUpdate(token *model.PersonalToken) error {
	return retryWrite(func() error {
		return wrapUpdate(s.engine.ID(token.ID).AllCols().Update(token))
	})
}
