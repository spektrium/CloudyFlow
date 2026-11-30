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

package runtime

import (
	"fmt"

	backend_types "go.woodpecker-ci.org/woodpecker/v3/pipeline/backend/types"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/workspace"
)

// Workspace runs around the user steps of one segment.
// Restore runs after the backend creates the directory and before the steps.
// Publish runs after the steps succeed and before the directory is removed.
type Workspace struct {
	Restore func(dir string) error
	Publish func(dir string) error
}

// WithWorkspace attaches the archive restore and publish hooks.
func WithWorkspace(transfer Workspace) Option {
	return func(r *Runtime) {
		r.workspace = transfer
	}
}

func (r *Runtime) useWorkspace(fn func(string) error) error {
	if fn == nil {
		return nil
	}
	provider, ok := r.engine.(backend_types.WorkspaceDir)
	if !ok {
		return workspace.Errorf("backend %s has no workspace directory", r.engine.Name())
	}
	dir, err := provider.WorkspaceDir(r.taskUUID)
	if err != nil || dir == "" {
		return workspace.Errorf("workspace directory: %v", err)
	}
	if err := fn(dir); err != nil {
		if workspace.IsErrorText(err.Error()) {
			return err
		}
		return workspace.Errorf("%v", err)
	}
	return nil
}

// publishWorkspace stores the directory when the steps succeeded.
func (r *Runtime) publishWorkspace() error {
	if r.workspace.Publish == nil || r.err.Get() != nil || r.canceled() {
		return nil
	}
	if err := r.useWorkspace(r.workspace.Publish); err != nil {
		return fmt.Errorf("%w", err)
	}
	return nil
}
