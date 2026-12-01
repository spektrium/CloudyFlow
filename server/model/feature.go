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

package model

// FeatureStatus is the implementation state of a product capability.
// It is not the same as the enabled flag: a finished capability can be off,
// and a planned one cannot be turned on.
type FeatureStatus string

const (
	FeaturePlanned       FeatureStatus = "planned"
	FeatureInDevelopment FeatureStatus = "in_development"
	FeatureExperimental  FeatureStatus = "experimental"
	FeatureBeta          FeatureStatus = "beta"
	FeatureStable        FeatureStatus = "stable"
	FeatureDeprecated    FeatureStatus = "deprecated"
)

const (
	FeatureDesignPreview    = "design_preview"
	FeatureEnvironments     = "environments"
	FeatureArtifacts        = "artifacts"
	FeatureAnalytics        = "analytics"
	FeatureLocalLogin       = "local_login"
	FeatureForgeConnections = "forge_connections"
	FeatureRunnerEnrollment = "runner_enrollment"
)

// Feature is one row of the in-code registry.
// Name is translated in the UI from Key, so this struct does not carry a label.
type Feature struct {
	Key        string        `json:"key"`
	Status     FeatureStatus `json:"status"`
	Enabled    bool          `json:"enabled"`
	Toggleable bool          `json:"toggleable"`
}

// featureCatalog is the source of truth. Enabled is the default before an
// administrator stores an override. Planned rows are never toggleable.
var featureCatalog = []Feature{
	{Key: FeatureDesignPreview, Status: FeatureExperimental, Enabled: false, Toggleable: true},
	{Key: FeatureEnvironments, Status: FeaturePlanned, Enabled: false, Toggleable: false},
	{Key: FeatureArtifacts, Status: FeaturePlanned, Enabled: false, Toggleable: false},
	{Key: FeatureAnalytics, Status: FeaturePlanned, Enabled: false, Toggleable: false},
	{Key: FeatureLocalLogin, Status: FeatureStable, Enabled: true, Toggleable: false},
	{Key: FeatureForgeConnections, Status: FeatureStable, Enabled: true, Toggleable: false},
	{Key: FeatureRunnerEnrollment, Status: FeatureStable, Enabled: true, Toggleable: false},
}

// Features returns a copy of the catalog so a caller cannot change the defaults.
func Features() []Feature {
	out := make([]Feature, len(featureCatalog))
	copy(out, featureCatalog)
	return out
}

// FeatureByKey returns a catalog copy. The second result is false for an unknown key.
func FeatureByKey(key string) (Feature, bool) {
	for _, feature := range featureCatalog {
		if feature.Key == key {
			return feature, true
		}
	}
	return Feature{}, false
}

// FeatureConfigKey is the server_configs row for an override of one feature.
func FeatureConfigKey(key string) string {
	return "feature:" + key
}

// ApplyFeatureOverride applies a stored "true" or "false" only when the
// feature may be toggled. Planned and stable rows keep their catalog value,
// so a stored flag cannot turn a planned capability on.
func ApplyFeatureOverride(feature Feature, raw string, found bool) Feature {
	if !feature.Toggleable || !found {
		return feature
	}
	feature.Enabled = raw == "true"
	return feature
}
