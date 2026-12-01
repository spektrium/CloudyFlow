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
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/router/middleware/session"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
	"go.woodpecker-ci.org/woodpecker/v3/server/store/types"
)

type featurePatch struct {
	Enabled bool `json:"enabled"`
}

// GetFeatures lists the registry. The enabled flag includes an administrator
// override. The list does not include fixture data for a preview.
func GetFeatures(c *gin.Context) {
	if !adminUser(c) {
		return
	}
	features, err := loadFeatures(store.FromContext(c))
	if err != nil {
		c.String(http.StatusInternalServerError, "Error reading features. %s", err)
		return
	}
	c.JSON(http.StatusOK, features)
}

// PatchFeature stores an override for a toggleable feature.
// A planned feature is rejected and nothing is written.
func PatchFeature(c *gin.Context) {
	user := session.User(c)
	if user == nil {
		c.String(http.StatusUnauthorized, "User not authorized")
		return
	}
	if !user.Admin {
		c.String(http.StatusForbidden, "User not authorized")
		return
	}
	feature, ok := model.FeatureByKey(c.Param("key"))
	if !ok {
		c.String(http.StatusNotFound, "feature not found")
		return
	}
	if !feature.Toggleable {
		c.String(http.StatusConflict, "feature cannot be toggled")
		return
	}
	var body featurePatch
	if err := c.BindJSON(&body); err != nil {
		c.String(http.StatusBadRequest, "Error parsing request. %s", err)
		return
	}
	value := "false"
	action := "feature_disabled"
	if body.Enabled {
		value = "true"
		action = "feature_enabled"
	}
	_store := store.FromContext(c)
	if err := _store.ServerConfigSet(model.FeatureConfigKey(feature.Key), value); err != nil {
		c.String(http.StatusInternalServerError, "Error saving feature. %s", err)
		return
	}
	if err := _store.AuditCreate(&model.AuditEvent{
		Created:     time.Now().Unix(),
		ActorUserID: user.ID,
		Action:      action,
		ObjectType:  "feature",
		Result:      "success",
		Meta:        map[string]string{"key": feature.Key},
	}); err != nil {
		log.Error().Err(err).Str("feature", feature.Key).Msg("cannot write audit")
	}
	c.JSON(http.StatusOK, model.ApplyFeatureOverride(feature, value, true))
}

// UseFeature is the direct URL of a capability.
// A disabled feature is rejected here even when the caller already knows the path.
// Design preview answers only with the fixture mode. It does not read or write
// environments, artifacts, or analytics.
func UseFeature(c *gin.Context) {
	if !adminUser(c) {
		return
	}
	feature, ok := model.FeatureByKey(c.Param("key"))
	if !ok {
		c.String(http.StatusNotFound, "feature not found")
		return
	}
	applied, err := loadFeature(store.FromContext(c), feature)
	if err != nil {
		c.String(http.StatusInternalServerError, "Error reading feature. %s", err)
		return
	}
	if !applied.Enabled {
		c.String(http.StatusForbidden, "feature is disabled")
		return
	}
	if applied.Key != model.FeatureDesignPreview {
		c.String(http.StatusNotFound, "feature has no preview")
		return
	}
	c.JSON(http.StatusOK, gin.H{"mode": "fixture"})
}

func adminUser(c *gin.Context) bool {
	user := session.User(c)
	if user == nil {
		c.String(http.StatusUnauthorized, "User not authorized")
		return false
	}
	if !user.Admin {
		c.String(http.StatusForbidden, "User not authorized")
		return false
	}
	return true
}

func loadFeatures(s store.Store) ([]model.Feature, error) {
	catalog := model.Features()
	out := make([]model.Feature, 0, len(catalog))
	for _, feature := range catalog {
		applied, err := loadFeature(s, feature)
		if err != nil {
			return nil, err
		}
		out = append(out, applied)
	}
	return out, nil
}

func loadFeature(s store.Store, feature model.Feature) (model.Feature, error) {
	raw, err := s.ServerConfigGet(model.FeatureConfigKey(feature.Key))
	if err != nil && !errors.Is(err, types.ErrRecordNotExist) {
		return model.Feature{}, err
	}
	return model.ApplyFeatureOverride(feature, raw, err == nil), nil
}
