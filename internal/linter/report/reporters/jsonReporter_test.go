package reporters_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/yoheimuta/go-protoparser/v4/parser/meta"

	lintreport "github.com/yoheimuta/protolint/internal/linter/report"
	"github.com/yoheimuta/protolint/internal/linter/report/reporters"
	"github.com/yoheimuta/protolint/linter/report"
	"github.com/yoheimuta/protolint/linter/rule"
)

func TestJSONReporter_ReplacesPreviousReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	reporter := lintreport.NewReporterWithOutput(reporters.JSONReporter{}, path)
	failures := []report.Failure{
		report.Failuref(meta.Position{Filename: "example.proto", Line: 1, Column: 1},
			"FILE_NAMES_LOWER_SNAKE_CASE", string(rule.SeverityError), "Invalid file name"),
	}
	if err := reporter.ReportWithFallback(io.Discard, failures); err != nil {
		t.Fatalf("write first report: %v", err)
	}
	if err := reporter.ReportWithFallback(io.Discard, nil); err != nil {
		t.Fatalf("write second report: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read second report: %v", err)
	}
	var result struct {
		Lints []json.RawMessage
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("second report is invalid JSON: %v", err)
	}
	if len(result.Lints) != 0 {
		t.Fatalf("second report contains %d lint failures, want 0", len(result.Lints))
	}
}

func TestJSONReporter_Report(t *testing.T) {
	tests := []struct {
		name          string
		inputFailures []report.Failure
		wantOutput    func(basedir string) string
	}{
		{
			name: "Prints failures in JSON format",
			inputFailures: []report.Failure{
				report.Failuref(
					meta.Position{
						Filename: "example.proto",
						Offset:   100,
						Line:     5,
						Column:   10,
					},
					"ENUM_NAMES_UPPER_CAMEL_CASE",
					string(rule.SeverityError),
					`EnumField name "fIRST_VALUE" must be CAPITALS_WITH_UNDERSCORES`,
				),
				report.Failuref(
					meta.Position{
						Filename: "example.proto",
						Offset:   200,
						Line:     10,
						Column:   20,
					},
					"ENUM_NAMES_UPPER_CAMEL_CASE",
					string(rule.SeverityError),
					`EnumField name "SECOND.VALUE" must be CAPITALS_WITH_UNDERSCORES`,
				),
			},
			wantOutput: func(basedir string) string {
				return `{
  "basedir": "` + basedir + `",
  "lints": [
    {
      "filename": "example.proto",
      "line": 5,
      "column": 10,
      "message": "EnumField name \"fIRST_VALUE\" must be CAPITALS_WITH_UNDERSCORES",
      "rule": "ENUM_NAMES_UPPER_CAMEL_CASE",
      "severity": "error"
    },
    {
      "filename": "example.proto",
      "line": 10,
      "column": 20,
      "message": "EnumField name \"SECOND.VALUE\" must be CAPITALS_WITH_UNDERSCORES",
      "rule": "ENUM_NAMES_UPPER_CAMEL_CASE",
      "severity": "error"
    }
  ]
}
`
			},
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			err := reporters.JSONReporter{}.Report(buf, test.inputFailures)
			if err != nil {
				t.Errorf("got err %v, but want nil", err)
				return
			}

			cwd, err := os.Getwd()
			if err != nil {
				t.Errorf("Failed to get current working directory: %v", err)
				return
			}

			wantedOutput := test.wantOutput(cwd)
			if buf.String() != wantedOutput {
				t.Errorf("got %s, but want %s", buf.String(), wantedOutput)
			}
		})
	}
}
