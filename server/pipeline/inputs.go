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

package pipeline

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

// ValidateInputs checks a play body against the segment schema.
// stored is safe to persist. secrets must be copied into the agent task and
// then dropped: they are not returned.
func ValidateInputs(schema []model.SegmentInput, raw map[string]string) (stored map[string]string, secrets map[string]string, err error) {
	if raw == nil {
		raw = map[string]string{}
	}
	known := make(map[string]model.SegmentInput, len(schema))
	for _, input := range schema {
		known[input.Name] = input
	}
	for name := range raw {
		if _, ok := known[name]; !ok {
			return nil, nil, fmt.Errorf("unknown input %q", name)
		}
	}

	stored = map[string]string{}
	secrets = map[string]string{}
	for _, input := range schema {
		value, ok := raw[input.Name]
		if !ok && input.Default != "" && input.Type != "secret" {
			value = input.Default
			ok = true
		}
		if !ok || (input.Type == "secret" && value == "") {
			if input.Required {
				return nil, nil, fmt.Errorf("input %q is required", input.Name)
			}
			continue
		}
		canonical, err := canonicalInput(input, value)
		if err != nil {
			return nil, nil, err
		}
		if input.Type == "secret" {
			secrets[input.Name] = canonical
			continue
		}
		stored[input.Name] = canonical
	}
	return stored, secrets, nil
}

func canonicalInput(input model.SegmentInput, value string) (string, error) {
	switch input.Type {
	case "string", "secret":
		return value, nil
	case "boolean":
		switch strings.ToLower(value) {
		case "true", "false":
			return strings.ToLower(value), nil
		default:
			return "", fmt.Errorf("input %q must be true or false", input.Name)
		}
	case "integer":
		if _, err := strconv.ParseInt(value, 10, 64); err != nil {
			return "", fmt.Errorf("input %q must be an integer", input.Name)
		}
		return value, nil
	case "select":
		if !slices.Contains(input.Options, value) {
			return "", fmt.Errorf("input %q must be one of the declared options", input.Name)
		}
		return value, nil
	case "multi-select":
		parts := strings.Split(value, ",")
		chosen := make([]string, 0, len(parts))
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" || !slices.Contains(input.Options, part) {
				return "", fmt.Errorf("input %q must be one of the declared options", input.Name)
			}
			chosen = append(chosen, part)
		}
		return strings.Join(chosen, ","), nil
	default:
		return "", fmt.Errorf("input %q has an unknown type", input.Name)
	}
}

// requestHash identifies one action body. Key order does not change the hash.
// The action is part of the hash so play and skip cannot share a key.
func requestHash(action string, inputs map[string]string) string {
	keys := make([]string, 0, len(inputs))
	for key := range inputs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var body strings.Builder
	body.WriteString(action)
	body.WriteByte('\n')
	for _, key := range keys {
		body.WriteString(key)
		body.WriteByte('=')
		body.WriteString(inputs[key])
		body.WriteByte('\n')
	}
	sum := sha256.Sum256([]byte(body.String()))
	return hex.EncodeToString(sum[:])
}
