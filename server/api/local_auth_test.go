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

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/server"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/router/middleware/session"
	"go.woodpecker-ci.org/woodpecker/v3/server/services/identity"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
)

func TestLocalLoginBootstrapAndToken(t *testing.T) {
	s := newTestStore(t)
	previousToken := server.Config.Server.BootstrapToken
	previousSession := server.Config.Server.SessionExpires
	t.Cleanup(func() {
		server.Config.Server.BootstrapToken = previousToken
		server.Config.Server.SessionExpires = previousSession
	})
	server.Config.Server.BootstrapToken = ""
	server.Config.Server.SessionExpires = time.Hour
	const password = "correct-horse-1"

	closed := callLocal(t, s, nil, http.MethodGet, nil, nil, GetSetup)
	assert.Equal(t, http.StatusOK, closed.Code)
	assert.Contains(t, closed.Body.String(), `"bootstrap":false`)

	missing := callLocal(t, s, nil, http.MethodPost, map[string]any{
		"token": "secret", "login": "rushby", "email": "rushby@example.com", "password": password,
	}, nil, PostSetup)
	assert.Equal(t, http.StatusNotFound, missing.Code)
	count, err := s.GetUserCount()
	require.NoError(t, err)
	assert.Zero(t, count)

	server.Config.Server.BootstrapToken = "setup-secret"
	open := callLocal(t, s, nil, http.MethodGet, nil, nil, GetSetup)
	assert.Contains(t, open.Body.String(), `"bootstrap":true`)
	assert.NotContains(t, open.Body.String(), "setup-secret")

	rejected := callLocal(t, s, nil, http.MethodPost, map[string]any{
		"token": "wrong-secret", "login": "rushby", "email": "rushby@example.com", "password": password,
	}, nil, PostSetup)
	assert.Equal(t, http.StatusForbidden, rejected.Code)
	count, err = s.GetUserCount()
	require.NoError(t, err)
	assert.Zero(t, count)

	require.NoError(t, s.CreateUser(&model.User{
		ForgeID: 4, ForgeRemoteID: "44", Login: "forge", Email: "rushby@example.com",
		AccessToken: "oauth-token", Hash: "forge-hash",
	}))

	created := callLocal(t, s, nil, http.MethodPost, map[string]any{
		"token": "setup-secret", "login": "rushby", "email": "rushby@example.com", "password": password,
	}, nil, PostSetup)
	require.Equal(t, http.StatusOK, created.Code, created.Body.String())
	assert.NotContains(t, created.Body.String(), password)
	assert.NotContains(t, created.Body.String(), "setup-secret")
	assert.Contains(t, created.Body.String(), `"admin":true`)
	again := callLocal(t, s, nil, http.MethodPost, map[string]any{
		"token": "setup-secret", "login": "second", "email": "second@example.com", "password": password,
	}, nil, PostSetup)
	assert.Equal(t, http.StatusConflict, again.Code)
	hidden := callLocal(t, s, nil, http.MethodGet, nil, nil, GetSetup)
	assert.Contains(t, hidden.Body.String(), `"bootstrap":false`)

	signedIn := callLocal(t, s, nil, http.MethodPost, map[string]any{"login": "rushby@example.com", "password": password}, nil, PostLocalLogin)
	require.Equal(t, http.StatusOK, signedIn.Code, signedIn.Body.String())
	assert.Contains(t, signedIn.Body.String(), `"login":"rushby"`)
	assert.NotContains(t, signedIn.Body.String(), "oauth-token")
	self := callProtected(t, s, func(req *http.Request) {
		for _, cookie := range signedIn.Result().Cookies() {
			req.AddCookie(cookie)
		}
	})
	require.Equal(t, http.StatusOK, self.Code, self.Body.String())
	assert.Contains(t, self.Body.String(), `"login":"rushby"`)

	forge, err := s.GetUserByLogin(4, "forge")
	require.NoError(t, err)
	assert.Equal(t, "oauth-token", forge.AccessToken)
	assert.Empty(t, forge.PasswordHash)

	hash, err := identity.HashPassword(password)
	require.NoError(t, err)
	member := &model.User{
		ForgeID: model.LocalForgeID, ForgeRemoteID: "local:member", Login: "member",
		Email: "member@example.com", AuthMethod: model.AuthMethodLocal, PasswordHash: hash, Hash: "member-hash",
	}
	require.NoError(t, s.CreateUser(member))
	for range identity.FailureLimit {
		wrong := callLocal(t, s, nil, http.MethodPost, map[string]any{"login": "member", "password": "wrong-password"}, nil, PostLocalLogin)
		assert.Equal(t, http.StatusUnauthorized, wrong.Code)
	}
	locked := callLocal(t, s, nil, http.MethodPost, map[string]any{"login": "member", "password": password}, nil, PostLocalLogin)
	assert.Equal(t, http.StatusTooManyRequests, locked.Code, locked.Body.String())

	recovered := callLocal(t, s, nil, http.MethodPost, map[string]any{"token": "setup-secret", "login": "rushby", "password": "replacement-pw"}, nil, PostRecover)
	require.Equal(t, http.StatusNoContent, recovered.Code, recovered.Body.String())
	old := callLocal(t, s, nil, http.MethodPost, map[string]any{"login": "rushby", "password": password}, nil, PostLocalLogin)
	assert.Equal(t, http.StatusUnauthorized, old.Code)
	fresh := callLocal(t, s, nil, http.MethodPost, map[string]any{"login": "rushby", "password": "replacement-pw"}, nil, PostLocalLogin)
	require.Equal(t, http.StatusOK, fresh.Code, fresh.Body.String())
	forge, err = s.GetUserByLogin(4, "forge")
	require.NoError(t, err)
	assert.Equal(t, "oauth-token", forge.AccessToken)

	admin, err := s.GetUserByLogin(model.LocalForgeID, "rushby")
	require.NoError(t, err)
	admin.Disabled = true
	require.NoError(t, s.UpdateUser(admin))
	disabled := callLocal(t, s, nil, http.MethodPost, map[string]any{"login": "rushby", "password": "replacement-pw"}, nil, PostLocalLogin)
	assert.Equal(t, http.StatusForbidden, disabled.Code)
	blocked := callProtected(t, s, func(req *http.Request) {
		for _, cookie := range fresh.Result().Cookies() {
			req.AddCookie(cookie)
		}
	})
	assert.Equal(t, http.StatusUnauthorized, blocked.Code)
	admin.Disabled = false
	require.NoError(t, s.UpdateUser(admin))

	issued := callLocal(t, s, member, http.MethodPost, map[string]string{"name": "laptop"}, nil, PostPersonalToken)
	require.Equal(t, http.StatusOK, issued.Code, issued.Body.String())
	assert.Contains(t, issued.Body.String(), `"token":"cf_`)
	plain := tokenFrom(t, issued.Body.String())
	listed := callLocal(t, s, member, http.MethodGet, nil, nil, GetPersonalTokens)
	require.Equal(t, http.StatusOK, listed.Code, listed.Body.String())
	assert.NotContains(t, listed.Body.String(), plain)
	assert.False(t, member.Admin)
	authed := callProtected(t, s, func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+plain)
	})
	require.Equal(t, http.StatusOK, authed.Code, authed.Body.String())
	assert.Contains(t, authed.Body.String(), `"login":"member"`)
	assert.NotContains(t, authed.Body.String(), `"admin":true`)

	var createdToken personalTokenCreated
	require.NoError(t, json.Unmarshal(issued.Body.Bytes(), &createdToken))
	revoked := callLocal(t, s, member, http.MethodDelete, nil, map[string]string{"token_id": strItoa(createdToken.ID)}, DeletePersonalToken)
	require.Equal(t, http.StatusNoContent, revoked.Code, revoked.Body.String())
	after := callProtected(t, s, func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+plain)
	})
	assert.Equal(t, http.StatusUnauthorized, after.Code)

	events, err := s.AuditList(0)
	require.NoError(t, err)
	require.NotEmpty(t, events)
	for _, event := range events {
		assert.NotContains(t, event.Action, password)
		for _, value := range event.Meta {
			assert.NotContains(t, value, password)
			assert.NotContains(t, value, "setup-secret")
		}
	}
}

func callLocal(t *testing.T, s store.Store, user *model.User, method string, body any, params map[string]string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	tc := newTestContext(t, s)
	if user != nil {
		withUser(user)(tc)
	}
	withRequest(method, body)(tc)
	for key, value := range params {
		withParam(key, value)(tc)
	}
	handler(tc.Ctx)
	return tc.Recorder
}

func callProtected(t *testing.T, s store.Store, prepare func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		store.ToContext(c, s)
		c.Next()
	})
	engine.Use(session.SetUser())
	engine.GET("/api/user", session.MustUser(), GetSelf)
	req := httptest.NewRequest(http.MethodGet, "/api/user", nil)
	prepare(req)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func tokenFrom(t *testing.T, body string) string {
	t.Helper()
	const marker = `"token":"`
	start := strings.Index(body, marker)
	require.NotEqual(t, -1, start)
	rest := body[start+len(marker):]
	end := strings.Index(rest, `"`)
	require.NotEqual(t, -1, end)
	return rest[:end]
}
