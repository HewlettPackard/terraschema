// (C) Copyright 2024 Hewlett Packard Enterprise Development LP
package jsonschema

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
)

func TestOptionalAttributeDefaults(t *testing.T) {
	t.Parallel()

	result, err := CreateSchema("../../test/modules/optional-defaults", CreateSchemaOptions{AllowAdditionalProperties: true})
	require.NoError(t, err)

	props := result["properties"].(map[string]any)

	cfg := props["cfg"].(map[string]any)["properties"].(map[string]any)
	got := map[string]any{}
	for k, v := range cfg {
		got[k] = v.(map[string]any)["default"]
	}
	want := map[string]any{
		"name":    nil,
		"flag":    true,
		"label":   "x",
		"port":    float64(8080),
		"list":    []any{"a", "b"},
		"set":     []any{float64(1), float64(2)},
		"tuple":   []any{"a", float64(1)},
		"obj":     map[string]any{"a": "v"},
		"map":     map[string]any{"k": float64(1)},
		"nothing": nil,
		"nulled":  nil,
		"nested":  map[string]any{"inner": float64(5)},
		"items":   []any{},
		"pair":    []any{map[string]any{"z": true}},
	}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("defaults mismatch (-want,+got):\n%s", d)
	}

	inner := cfg["nested"].(map[string]any)["properties"].(map[string]any)["inner"].(map[string]any)
	require.InDelta(t, 5, inner["default"], 0)

	itemID := cfg["items"].(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)["id"].(map[string]any)
	require.Equal(t, "none", itemID["default"])

	z := cfg["pair"].(map[string]any)["items"].([]any)[0].(map[string]any)["properties"].(map[string]any)["z"].(map[string]any)
	require.Equal(t, false, z["default"])

	nullable := props["nullable_cfg"].(map[string]any)["oneOf"].([]any)[1].(map[string]any)
	n := nullable["properties"].(map[string]any)["n"].(map[string]any)
	require.InDelta(t, 3, n["default"], 0)
}
