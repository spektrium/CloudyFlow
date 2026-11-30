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

package storage

import (
	"bytes"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalPutAndOpen(t *testing.T) {
	store, err := NewLocal(t.TempDir())
	require.NoError(t, err)

	err = store.Put(t.Context(), "workspaces/7/9/0", bytes.NewReader([]byte("plan")), 16)
	require.NoError(t, err)

	rc, err := store.Open(t.Context(), "workspaces/7/9/0")
	require.NoError(t, err)
	defer rc.Close()
	body, err := io.ReadAll(rc)
	require.NoError(t, err)
	assert.Equal(t, "plan", string(body))

	require.NoError(t, store.Delete(t.Context(), "workspaces/7/9/0"))
	_, err = store.Open(t.Context(), "workspaces/7/9/0")
	assert.ErrorIs(t, err, ErrNotExist)
}

func TestLocalRejectsEscapingKeysAndOversizeBodies(t *testing.T) {
	store, err := NewLocal(t.TempDir())
	require.NoError(t, err)

	err = store.Put(t.Context(), "../outside", bytes.NewReader([]byte("x")), 16)
	assert.ErrorIs(t, err, ErrBadKey)
	err = store.Put(t.Context(), "/abs", bytes.NewReader([]byte("x")), 16)
	assert.ErrorIs(t, err, ErrBadKey)

	err = store.Put(t.Context(), "workspaces/1/2/0", bytes.NewReader([]byte("hello")), 4)
	assert.ErrorIs(t, err, ErrTooLarge)
	_, err = store.Open(t.Context(), "workspaces/1/2/0")
	assert.ErrorIs(t, err, ErrNotExist)
}
