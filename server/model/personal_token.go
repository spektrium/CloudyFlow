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

// PersonalToken is a revocable API credential for one user.
// The token value is stored only as a hash. It does not grant admin by itself.
type PersonalToken struct {
	ID        int64  `json:"id"                  xorm:"pk autoincr 'id'"`
	UserID    int64  `json:"-"                   xorm:"INDEX 'user_id'"`
	Name      string `json:"name"                xorm:"name"`
	TokenHash string `json:"-"                   xorm:"UNIQUE 'token_hash'"`
	Expires   int64  `json:"expires,omitempty"   xorm:"expires"`
	Revoked   bool   `json:"revoked,omitempty"   xorm:"revoked"`
	Created   int64  `json:"created,omitempty"   xorm:"created"`
}

// TableName returns the personal token table.
func (PersonalToken) TableName() string {
	return "personal_tokens"
}
