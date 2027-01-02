package config

// FieldNamesExcludeReservedNamesOption represents the option for the FIELD_NAMES_EXCLUDE_RESERVED_NAMES rule.
type FieldNamesExcludeReservedNamesOption struct {
	CustomizableSeverityOption `yaml:",inline"`
	Languages                  []string `yaml:"languages" json:"languages" toml:"languages"`
	ReservedNames              []string `yaml:"reserved_names" json:"reserved_names" toml:"reserved_names"`
	Excludes                   []string `yaml:"excludes" json:"excludes" toml:"excludes"`
}
