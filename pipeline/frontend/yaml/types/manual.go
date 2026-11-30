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

package types

import (
	"fmt"
	"slices"
	"time"

	"go.yaml.in/yaml/v4"
)

// Manual is a wait-for-play boundary. `manual: true` means enabled and blocking.
// An object without `enabled: false` is enabled. Blocking and optional together
// are rejected. The scheduler does not execute this yet.
type Manual struct {
	Enabled      bool   `yaml:"enabled,omitempty"`
	Blocking     bool   `yaml:"blocking,omitempty"`
	Optional     bool   `yaml:"optional,omitempty"`
	Approval     bool   `yaml:"approval,omitempty"`
	Confirmation string `yaml:"confirmation,omitempty"`
	Timeout      string `yaml:"timeout,omitempty"`
	Protected    bool   `yaml:"protected,omitempty"`
}

// IsZero reports a manual block that does not wait.
func (m Manual) IsZero() bool {
	return !m.Enabled
}

// UnmarshalYAML accepts `manual: true` and the object form.
func (m *Manual) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.DocumentNode && len(value.Content) == 1 {
		value = value.Content[0]
	}
	if value.Kind == yaml.AliasNode {
		value = value.Alias
	}

	switch value.Kind {
	case yaml.ScalarNode:
		var enabled bool
		if err := value.Decode(&enabled); err != nil {
			return fmt.Errorf("manual must be a boolean or a mapping: %w", err)
		}
		if enabled {
			*m = Manual{Enabled: true, Blocking: true}
		}
		return nil
	case yaml.MappingNode:
		type manualAlias Manual
		var decoded manualAlias
		if err := value.Decode(&decoded); err != nil {
			return fmt.Errorf("manual mapping is invalid: %w", err)
		}
		enabled := true
		for i := 0; i+1 < len(value.Content); i += 2 {
			if value.Content[i].Value == "enabled" {
				enabled = decoded.Enabled
			}
		}
		decoded.Enabled = enabled
		if decoded.Enabled && decoded.Blocking && decoded.Optional {
			return fmt.Errorf("manual cannot be both blocking and optional")
		}
		if decoded.Enabled && !decoded.Blocking && !decoded.Optional {
			decoded.Blocking = true
		}
		*m = Manual(decoded)
		return nil
	default:
		return fmt.Errorf("manual must be a boolean or a mapping")
	}
}

// Check reports shape problems that are independent of whether execution is enabled.
func (m Manual) Check() error {
	if !m.Enabled {
		return nil
	}
	if m.Blocking && m.Optional {
		return fmt.Errorf("manual cannot be both blocking and optional")
	}
	if m.Timeout != "" {
		if _, err := time.ParseDuration(m.Timeout); err != nil {
			return fmt.Errorf("manual timeout must be a duration such as 24h: %w", err)
		}
	}
	return nil
}

// Input is one typed value supplied when a manual step is played.
type Input struct {
	Type     string   `yaml:"type"`
	Options  []string `yaml:"options,omitempty"`
	Default  any      `yaml:"default,omitempty"`
	Required bool     `yaml:"required,omitempty"`
}

// AllowedInputTypes are the types a manual input may declare.
var AllowedInputTypes = []string{"string", "boolean", "integer", "select", "multi-select", "secret"}

// Check reports an input definition the play API would not be able to enforce.
func (in Input) Check() error {
	if !slices.Contains(AllowedInputTypes, in.Type) {
		return fmt.Errorf("input type must be one of string, boolean, integer, select, multi-select, secret")
	}
	if (in.Type == "select" || in.Type == "multi-select") && len(in.Options) == 0 {
		return fmt.Errorf("input type %s requires options", in.Type)
	}
	if in.Type == "secret" && in.Default != nil {
		return fmt.Errorf("secret input cannot declare a default")
	}
	return nil
}
