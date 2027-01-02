package config_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v2"

	"github.com/yoheimuta/protolint/internal/linter/config"
	"github.com/yoheimuta/protolint/linter/rule"
)

func TestFieldNamesExcludeReservedNamesOption_Unmarshal(t *testing.T) {
	want := config.FieldNamesExcludeReservedNamesOption{
		CustomizableSeverityOption: config.CustomizableSeverityOption{
			Severity: rule.SeverityWarning,
		},
		Languages:     []string{"c", "cpp"},
		ReservedNames: []string{"custom_keyword"},
		Excludes:      []string{"type"},
	}

	t.Run("YAML", func(t *testing.T) {
		input := []byte(`
field_names_exclude_reserved_names:
  severity: warning
  languages:
    - c
    - cpp
  reserved_names:
    - custom_keyword
  excludes:
    - type
`)
		var got config.RulesOption
		if err := yaml.UnmarshalStrict(input, &got); err != nil {
			t.Fatalf("got err %v, want nil", err)
		}
		if !reflect.DeepEqual(got.FieldNamesExcludeReservedNames, want) {
			t.Errorf("got %+v, want %+v", got.FieldNamesExcludeReservedNames, want)
		}
	})

	t.Run("JSON", func(t *testing.T) {
		input := []byte(`{
  "field_names_exclude_reserved_names": {
    "languages": ["c", "cpp"],
    "reserved_names": ["custom_keyword"],
    "excludes": ["type"]
  }
}`)
		var got config.RulesOption
		if err := json.Unmarshal(input, &got); err != nil {
			t.Fatalf("got err %v, want nil", err)
		}
		wantJSON := want
		wantJSON.Severity = ""
		if !reflect.DeepEqual(got.FieldNamesExcludeReservedNames, wantJSON) {
			t.Errorf("got %+v, want %+v", got.FieldNamesExcludeReservedNames, wantJSON)
		}
	})

	t.Run("TOML", func(t *testing.T) {
		input := []byte(`
[field_names_exclude_reserved_names]
severity = "warning"
languages = ["c", "cpp"]
reserved_names = ["custom_keyword"]
excludes = ["type"]
`)
		var got config.RulesOption
		if err := toml.Unmarshal(input, &got); err != nil {
			t.Fatalf("got err %v, want nil", err)
		}
		if !reflect.DeepEqual(got.FieldNamesExcludeReservedNames, want) {
			t.Errorf("got %+v, want %+v", got.FieldNamesExcludeReservedNames, want)
		}
	})
}
