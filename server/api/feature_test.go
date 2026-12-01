// Copyright 2026 Woodpecker Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	store_mocks "go.woodpecker-ci.org/woodpecker/v3/server/store/mocks"
	"go.woodpecker-ci.org/woodpecker/v3/server/store/types"
)

func featureCtx(t *testing.T, method string, key string, body any, admin bool) (*gin.Context, *httptest.ResponseRecorder, *store_mocks.MockStore) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(method, "/", jsonBody(t, body))
	c.Request.Header.Set("Content-Type", "application/json")
	if key != "" {
		c.Params = gin.Params{{Key: "key", Value: key}}
	}
	c.Set("user", &model.User{ID: 4, Admin: admin})
	_store := store_mocks.NewMockStore(t)
	c.Set("store", _store)
	return c, rec, _store
}

func TestFeatureListStartsWithPreviewOff(t *testing.T) {
	c, rec, _store := featureCtx(t, http.MethodGet, "", nil, true)
	_store.On("ServerConfigGet", mock.Anything).Return("", types.ErrRecordNotExist)

	GetFeatures(c)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"key":"design_preview"`)
	assert.Contains(t, rec.Body.String(), `"enabled":false`)
	assert.NotContains(t, rec.Body.String(), "fixture")
}

func TestPlannedFeatureCannotBeEnabled(t *testing.T) {
	c, rec, _store := featureCtx(t, http.MethodPatch, model.FeatureEnvironments, featurePatch{Enabled: true}, true)

	PatchFeature(c)

	assert.Equal(t, http.StatusConflict, rec.Code)
	_store.AssertNotCalled(t, "ServerConfigSet", mock.Anything, mock.Anything)
}

func TestDisabledPreviewRejectsDirectUse(t *testing.T) {
	c, rec, _store := featureCtx(t, http.MethodGet, model.FeatureDesignPreview, nil, true)
	_store.On("ServerConfigGet", model.FeatureConfigKey(model.FeatureDesignPreview)).Return("", types.ErrRecordNotExist)

	UseFeature(c)

	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Contains(t, rec.Body.String(), "feature is disabled")
	assert.NotContains(t, rec.Body.String(), "fixture")
}

func TestEnabledPreviewReturnsFixtureModeOnly(t *testing.T) {
	c, rec, _store := featureCtx(t, http.MethodGet, model.FeatureDesignPreview, nil, true)
	_store.On("ServerConfigGet", model.FeatureConfigKey(model.FeatureDesignPreview)).Return("true", nil)

	UseFeature(c)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"mode":"fixture"}`, rec.Body.String())
}

func TestEnablingPreviewStoresTheFlag(t *testing.T) {
	c, rec, _store := featureCtx(t, http.MethodPatch, model.FeatureDesignPreview, featurePatch{Enabled: true}, true)
	_store.On("ServerConfigSet", model.FeatureConfigKey(model.FeatureDesignPreview), "true").Return(nil)
	_store.On("AuditCreate", mock.Anything).Return(nil)

	PatchFeature(c)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"enabled":true`)
}
