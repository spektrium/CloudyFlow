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

package yaml

import (
	"fmt"

	"go.yaml.in/yaml/v4"
)

// rejectRetiredKeys fails when a pipeline file still uses a Woodpecker key that
// this language replaced. The unmarshaler would otherwise drop the key and run
// the steps in a different order, or run a step that was meant to wait.
func rejectRetiredKeys(b []byte) error {
	var doc yaml.Node
	if err := Unmarshal(b, &doc); err != nil {
		return err
	}
	return walkConfig(&doc)
}

func walkConfig(n *yaml.Node) error {
	n = deref(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	if err := rejectDirect(n, "workflow"); err != nil {
		return err
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := n.Content[i].Value
		if key == "steps" || key == "services" || key == "clone" {
			if err := walkSteps(n.Content[i+1], key); err != nil {
				return err
			}
		}
	}
	return nil
}

func walkSteps(n *yaml.Node, area string) error {
	n = deref(n)
	if n == nil {
		return nil
	}
	switch n.Kind {
	case yaml.SequenceNode:
		for _, item := range n.Content {
			if err := rejectDirect(item, area); err != nil {
				return err
			}
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == "<<" {
				continue
			}
			where := area + "." + n.Content[i].Value
			if err := rejectDirect(n.Content[i+1], where); err != nil {
				return err
			}
		}
	}
	return nil
}

func rejectDirect(n *yaml.Node, where string) error {
	n = deref(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		switch n.Content[i].Value {
		case "depends_on":
			return fmt.Errorf("%s: depends_on is not a CloudyFlow pipeline key, use needs", where)
		case "manual":
			return fmt.Errorf("%s: manual is not a CloudyFlow pipeline key, use approval", where)
		}
	}
	return nil
}

func deref(n *yaml.Node) *yaml.Node {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.DocumentNode && len(n.Content) == 1 {
		n = n.Content[0]
	}
	if n.Kind == yaml.AliasNode && n.Alias != nil {
		return deref(n.Alias)
	}
	return n
}
