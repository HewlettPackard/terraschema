// (C) Copyright 2024 Hewlett Packard Enterprise Development LP
package jsonschema

import (
	"fmt"
	"strconv"

	"github.com/hashicorp/hcl/v2/ext/typeexpr"

	"github.com/HewlettPackard/terraschema/pkg/reader"
)

// applyOptionalDefaults sets "default" on schema properties for optional(<TYPE>, <DEFAULT>) attributes.
// Null defaults are skipped: they would not validate against the non-nullable property.
func applyOptionalDefaults(node map[string]any, defaults *typeexpr.Defaults) error {
	if defaults == nil {
		return nil
	}

	// A nullable variable wraps its schema in oneOf: [null, <schema>].
	if oneOf, ok := node["oneOf"].([]any); ok {
		if inner, ok := oneOf[1].(map[string]any); ok {
			node = inner
		}
	}

	if props, ok := node["properties"].(map[string]any); ok {
		for attr, val := range defaults.DefaultValues {
			prop, ok := props[attr].(map[string]any)
			if !ok || val.IsNull() {
				continue
			}
			// Terraform fills nested optional defaults into the default value.
			if child := defaults.Children[attr]; child != nil {
				val = child.Apply(val)
			}
			def, err := reader.ValueToJSONObject(val)
			if err != nil {
				return fmt.Errorf("default for attribute %q: %w", attr, err)
			}
			prop["default"] = def
		}
		for attr, child := range defaults.Children {
			if prop, ok := props[attr].(map[string]any); ok {
				if err := applyOptionalDefaults(prop, child); err != nil {
					return err
				}
			}
		}
		return nil
	}

	switch items := node["items"].(type) {
	case map[string]any:
		return applyOptionalDefaults(items, defaults.Children[""])
	case []any:
		for i, item := range items {
			if m, ok := item.(map[string]any); ok {
				if err := applyOptionalDefaults(m, defaults.Children[strconv.Itoa(i)]); err != nil {
					return err
				}
			}
		}
	}

	if values, ok := node["additionalProperties"].(map[string]any); ok {
		return applyOptionalDefaults(values, defaults.Children[""])
	}

	return nil
}
