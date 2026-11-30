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

// Manual is a wait-for-play boundary. The pipeline file writes it as `approval`.
// `approval: true` means enabled and blocking. A string is the confirmation
// message and is also blocking. Blocking and optional together are rejected.
// Approval is set for a gate that does not start a container; NormalizeApproval
// on the workflow decides that from the step image. Play records the decision
// and queues a step that has an image.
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

// approvalFile is the object form of the approval key. It is separate from
// Manual so decoding does not call UnmarshalYAML again.
type approvalFile struct {
	Message   string `yaml:"message,omitempty"`
	Blocking  bool   `yaml:"blocking,omitempty"`
	Optional  bool   `yaml:"optional,omitempty"`
	Timeout   string `yaml:"timeout,omitempty"`
	Protected bool   `yaml:"protected,omitempty"`
}

// UnmarshalYAML accepts `approval: true`, `approval: "message"`, and the object form.
func (m *Manual) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.DocumentNode && len(value.Content) == 1 {
		value = value.Content[0]
	}
	if value.Kind == yaml.AliasNode && value.Alias != nil {
		value = value.Alias
	}

	switch value.Kind {
	case yaml.ScalarNode:
		var enabled bool
		if err := value.Decode(&enabled); err == nil {
			if enabled {
				*m = Manual{Enabled: true, Blocking: true}
			}
			return nil
		}
		var message string
		if err := value.Decode(&message); err != nil {
			return fmt.Errorf("approval must be a boolean, a message, or a mapping: %w", err)
		}
		if message != "" {
			*m = Manual{Enabled: true, Blocking: true, Confirmation: message}
		}
		return nil
	case yaml.MappingNode:
		allowed := map[string]bool{
			"message": true, "blocking": true, "optional": true, "timeout": true, "protected": true,
		}
		for i := 0; i+1 < len(value.Content); i += 2 {
			key := value.Content[i].Value
			if !allowed[key] {
				return fmt.Errorf("approval field %q is not part of the pipeline language", key)
			}
		}
		var decoded approvalFile
		if err := value.Decode(&decoded); err != nil {
			return fmt.Errorf("approval mapping is invalid: %w", err)
		}
		if decoded.Blocking && decoded.Optional {
			return fmt.Errorf("approval cannot be both blocking and optional")
		}
		manual := Manual{
			Enabled:      true,
			Blocking:     decoded.Blocking || !decoded.Optional,
			Optional:     decoded.Optional,
			Confirmation: decoded.Message,
			Timeout:      decoded.Timeout,
			Protected:    decoded.Protected,
		}
		*m = manual
		return nil
	default:
		return fmt.Errorf("approval must be a boolean, a message, or a mapping")
	}
}

// Check reports shape problems that are independent of whether execution is enabled.
func (m Manual) Check() error {
	if !m.Enabled {
		return nil
	}
	if m.Blocking && m.Optional {
		return fmt.Errorf("approval cannot be both blocking and optional")
	}
	if m.Timeout != "" {
		if _, err := time.ParseDuration(m.Timeout); err != nil {
			return fmt.Errorf("approval timeout must be a duration such as 24h: %w", err)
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
