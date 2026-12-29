package config

import (
	"path"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/yoheimuta/protolint/internal/filepathutil"
)

// Directories represents the target directories.
type Directories struct {
	Exclude         []string `yaml:"exclude" json:"exclude" toml:"exclude"`
	ExcludePatterns []string `yaml:"exclude_patterns" json:"exclude_patterns" toml:"exclude_patterns"`
}

func (d Directories) shouldSkipRule(
	displayPath string,
) bool {
	for _, exclude := range d.Exclude {
		if !strings.HasSuffix(exclude, string(filepathutil.OSPathSeparator)) {
			exclude += string(filepathutil.OSPathSeparator)
		}
		if filepathutil.HasUnixPathPrefix(displayPath, exclude) {
			return true
		}
	}
	if len(d.ExcludePatterns) != 0 {
		parent := path.Dir(slashPath(displayPath))
		for _, pattern := range d.ExcludePatterns {
			// A matched directory excludes all of its descendants.
			if matched, _ := doublestar.Match(strings.TrimRight(pattern, "/")+"/**", parent); matched {
				return true
			}
		}
	}
	return false
}
