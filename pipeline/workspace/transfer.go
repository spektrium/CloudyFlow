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

package workspace

import (
	"context"
	"io"
	"os"

	"go.woodpecker-ci.org/woodpecker/v3/rpc"
	"go.woodpecker-ci.org/woodpecker/v3/server/services/storage"
)

// Bind prepares restore and publish functions for one task.
// Either function is nil when that direction is not needed.
// A missing store or missing limits is an error: the segment must not run
// with an empty workspace.
func Bind(ctx context.Context, store storage.Store, spec rpc.Workspace) (restore func(string) error, publish func(string) error, err error) {
	if spec.RestoreKey == "" && spec.PublishKey == "" {
		return nil, nil, nil
	}
	if spec.MaxFiles <= 0 || spec.MaxBytes <= 0 {
		return nil, nil, Errorf("limits are missing")
	}
	if store == nil {
		return nil, nil, Errorf("storage is not configured")
	}
	limits := Limits{MaxFiles: spec.MaxFiles, MaxBytes: spec.MaxBytes}
	if spec.RestoreKey != "" {
		key := spec.RestoreKey
		restore = func(dir string) error {
			rc, err := store.Open(ctx, key)
			if err != nil {
				return Errorf("download %s: %v", key, err)
			}
			defer rc.Close()
			if err := Unpack(rc, dir, limits); err != nil {
				if IsErrorText(err.Error()) {
					return err
				}
				return Errorf("unpack %s: %v", key, err)
			}
			return nil
		}
	}
	if spec.PublishKey != "" {
		key := spec.PublishKey
		publish = func(dir string) error {
			tmp, err := os.CreateTemp("", "cloudyflow-workspace-*")
			if err != nil {
				return Errorf("archive: %v", err)
			}
			defer os.Remove(tmp.Name())
			defer tmp.Close()
			if err := Pack(dir, tmp, limits); err != nil {
				if IsErrorText(err.Error()) {
					return err
				}
				return Errorf("archive: %v", err)
			}
			if _, err := tmp.Seek(0, io.SeekStart); err != nil {
				return Errorf("archive: %v", err)
			}
			if err := store.Put(ctx, key, tmp, limits.MaxBytes); err != nil {
				return Errorf("upload %s: %v", key, err)
			}
			return nil
		}
	}
	return restore, publish, nil
}
