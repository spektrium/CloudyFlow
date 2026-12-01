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

package forge

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

func TestProbeUsesTheVersionEndpointWithoutASecret(t *testing.T) {
	var sawAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuth = r.Header.Get("Authorization")
		if r.URL.Path != "/api/v1/version" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"version":"1.22.0"}`))
	}))
	t.Cleanup(srv.Close)

	err := Probe(t.Context(), &model.Forge{Type: model.ForgeTypeGitea, URL: srv.URL, OAuthClientSecret: "secret"})
	require.NoError(t, err)
	assert.Empty(t, sawAuth)

	err = Probe(t.Context(), &model.Forge{Type: model.ForgeTypeGithub, URL: srv.URL})
	require.Error(t, err)
}

func TestVersionEndpointRejectsCredentials(t *testing.T) {
	_, err := versionEndpoint("https://user:secret@git.example")
	require.Error(t, err)
}
