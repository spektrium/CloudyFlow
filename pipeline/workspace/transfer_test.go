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

//go:build test

package workspace_test

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/pipeline/backend/dummy"
	backend_types "go.woodpecker-ci.org/woodpecker/v3/pipeline/backend/types"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/runtime"
	"go.woodpecker-ci.org/woodpecker/v3/pipeline/workspace"
	"go.woodpecker-ci.org/woodpecker/v3/rpc"
	"go.woodpecker-ci.org/woodpecker/v3/server/services/storage"
)

func TestDummySegmentPassesAFileToTheNextSegment(t *testing.T) {
	store, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	limits := rpc.Workspace{MaxFiles: 20, MaxBytes: 1 << 20}

	publish := limits
	publish.PublishKey = "workspaces/1/2/0"
	require.NoError(t, runSegment(t, store, publish, "plan", map[string]string{
		dummy.EnvKeyWorkspaceWrite: "plan.txt",
		dummy.EnvKeyWorkspaceBody:  "tofu-plan",
	}))

	restore := limits
	restore.RestoreKey = "workspaces/1/2/0"
	require.NoError(t, runSegment(t, store, restore, "apply", map[string]string{
		dummy.EnvKeyWorkspaceRead:   "plan.txt",
		dummy.EnvKeyWorkspaceExpect: "tofu-plan",
	}))
}

func TestFailedWorkspaceUploadDoesNotStartTheNextSegment(t *testing.T) {
	store, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	spec := rpc.Workspace{
		PublishKey: "workspaces/1/2/0",
		MaxFiles:   20,
		MaxBytes:   1 << 20,
	}

	err = runSegment(t, rejectPut{Store: store}, spec, "plan", map[string]string{
		dummy.EnvKeyWorkspaceWrite: "plan.txt",
		dummy.EnvKeyWorkspaceBody:  "tofu-plan",
	})
	require.Error(t, err)
	assert.True(t, workspace.IsErrorText(err.Error()))
	_, openErr := store.Open(t.Context(), spec.PublishKey)
	assert.ErrorIs(t, openErr, storage.ErrNotExist)
}

func runSegment(t *testing.T, store storage.Store, spec rpc.Workspace, name string, env map[string]string) error {
	t.Helper()
	restore, publish, err := workspace.Bind(t.Context(), store, spec)
	require.NoError(t, err)
	engine := dummy.New()
	rt := runtime.New(
		&backend_types.Config{Stages: []*backend_types.Stage{{Steps: []*backend_types.Step{{
			Name:        name,
			UUID:        name + "-id",
			Type:        backend_types.StepTypeCommands,
			OnSuccess:   true,
			Environment: env,
			Commands:    []string{"true"},
		}}}}},
		engine,
		runtime.WithTaskUUID(name),
		runtime.WithLogger(func(_ *backend_types.Step, rc io.ReadCloser) error {
			defer rc.Close()
			_, _ = io.Copy(io.Discard, rc)
			return nil
		}),
		runtime.WithWorkspace(runtime.Workspace{Restore: restore, Publish: publish}),
	)
	return rt.Run(context.Background())
}

type rejectPut struct {
	storage.Store
}

func (rejectPut) Put(context.Context, string, io.Reader, int64) error {
	return errors.New("disk full")
}
