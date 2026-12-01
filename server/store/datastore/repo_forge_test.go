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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

func TestTwoForgesKeepTheSameRepoName(t *testing.T) {
	store, closeStore := newTestStore(t, new(model.Repo))
	defer closeStore()

	first := &model.Repo{ForgeID: 1, ForgeRemoteID: "9", Owner: "acme", Name: "demo", FullName: "acme/demo"}
	second := &model.Repo{ForgeID: 2, ForgeRemoteID: "9", Owner: "acme", Name: "demo", FullName: "acme/demo"}
	require.NoError(t, store.CreateRepo(first))
	require.NoError(t, store.CreateRepo(second))
	assert.NotEqual(t, first.ID, second.ID)

	got, err := store.GetRepoForgeID(2, "9")
	require.NoError(t, err)
	assert.Equal(t, second.ID, got.ID)
	assert.Equal(t, "acme/demo", got.FullName)
}
