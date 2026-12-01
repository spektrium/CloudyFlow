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

import "testing"

func TestDesignPreviewStartsDisabled(t *testing.T) {
	feature, ok := FeatureByKey(FeatureDesignPreview)
	if !ok {
		t.Fatal("design preview is missing from the catalog")
	}
	if feature.Enabled {
		t.Fatal("design preview is on before an administrator enables it")
	}
	if !feature.Toggleable {
		t.Fatal("design preview cannot be enabled by an administrator")
	}
	if feature.Status != FeatureExperimental {
		t.Fatalf("status %s", feature.Status)
	}
}

func TestPlannedFeatureIgnoresAStoredEnable(t *testing.T) {
	feature, ok := FeatureByKey(FeatureEnvironments)
	if !ok {
		t.Fatal("environments is missing from the catalog")
	}
	applied := ApplyFeatureOverride(feature, "true", true)
	if applied.Enabled || applied.Toggleable {
		t.Fatalf("planned feature became enabled: %+v", applied)
	}
}

func TestDesignPreviewOverride(t *testing.T) {
	feature, _ := FeatureByKey(FeatureDesignPreview)
	if !ApplyFeatureOverride(feature, "true", true).Enabled {
		t.Fatal("stored true did not enable design preview")
	}
	if ApplyFeatureOverride(feature, "false", true).Enabled {
		t.Fatal("stored false left design preview enabled")
	}
	if ApplyFeatureOverride(feature, "yes", true).Enabled {
		t.Fatal("a value other than true enabled design preview")
	}
}

func TestStableLoginStaysOn(t *testing.T) {
	feature, ok := FeatureByKey(FeatureLocalLogin)
	if !ok {
		t.Fatal("local login is missing from the catalog")
	}
	applied := ApplyFeatureOverride(feature, "false", true)
	if !applied.Enabled || applied.Toggleable {
		t.Fatalf("stable login followed a stored flag: %+v", applied)
	}
}
