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

// Package storage is the object store shared by workspace archives and,
// later, artifacts and cache. The server chooses the key. Callers pass a size limit.
package storage

import (
	"context"
	"errors"
	"io"
)

// ErrNotExist is returned when the key has no object.
var ErrNotExist = errors.New("storage object not found")

// ErrTooLarge is returned when the object is larger than the limit passed to Put.
var ErrTooLarge = errors.New("storage object exceeds the size limit")

// ErrBadKey is returned when a key is absolute, empty, or escapes the store root.
var ErrBadKey = errors.New("storage key is not allowed")

// Store reads and writes opaque objects. Implementations must not treat the key
// as a path supplied by a pipeline file.
type Store interface {
	// Put writes the whole object. maxBytes is the largest accepted size.
	// A larger stream is rejected and not left in place of a previous object.
	Put(ctx context.Context, key string, r io.Reader, maxBytes int64) error
	// Open returns the object body. The caller closes it.
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	// Delete removes the object. A missing object is not an error.
	Delete(ctx context.Context, key string) error
}
