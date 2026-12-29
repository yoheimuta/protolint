package config

import (
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/yoheimuta/protolint/internal/filepathutil"
	"github.com/yoheimuta/protolint/internal/stringsutil"
)

// Files represents the target files.
type Files struct {
	Exclude         []string `yaml:"exclude" json:"exclude" toml:"exclude"`
	ExcludePatterns []string `yaml:"exclude_patterns" json:"exclude_patterns" toml:"exclude_patterns"`
}

func (d Files) shouldSkipRule(
	displayPath string,
) bool {
	if stringsutil.ContainsCrossPlatformPathInSlice(displayPath, d.Exclude) {
		return true
	}
	if len(d.ExcludePatterns) != 0 {
		name := slashPath(displayPath)
		for _, pattern := range d.ExcludePatterns {
			if matched, _ := doublestar.Match(pattern, name); matched {
				return true
			}
		}
	}
	return false
}

func slashPath(name string) string {
	return strings.ReplaceAll(name, string(filepathutil.OSPathSeparator), "/")
}
