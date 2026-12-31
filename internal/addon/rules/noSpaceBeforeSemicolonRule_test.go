package rules_test

import (
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/yoheimuta/protolint/internal/addon/rules"
	"github.com/yoheimuta/protolint/internal/linter/file"
	"github.com/yoheimuta/protolint/internal/setting_test"
	"github.com/yoheimuta/protolint/linter/rule"
)

func TestNoSpaceBeforeSemicolonRule_Apply(t *testing.T) {
	tests := []struct {
		name          string
		inputFilename string
		// wantPositions are the "line:column" of the semicolons in visiting order.
		wantPositions []string
	}{
		{
			name:          "no failures for semicolons without whitespace, on their own line, in comments or in strings, and for a block without a semicolon",
			inputFilename: "valid.proto",
		},
		{
			name:          "failures for every kind of element that ends with a semicolon",
			inputFilename: "invalid.proto",
			wantPositions: []string{
				"1:19",  // syntax
				"3:18",  // package
				"5:22",  // import, preceded by a tab
				"7:31",  // option
				"8:39",  // option with an aggregate value
				"30:3",  // message
				"12:28", // message option
				"13:28", // field
				"14:48", // field after multibyte characters
				"15:35", // map field
				"16:17", // reserved numbers
				"17:20", // reserved names
				"18:25", // extensions
				"20:21", // oneof field
				"21:41", // oneof field with an option
				"25:5",  // group
				"24:29", // field in a group
				"26:25", // two fields on one line
				"26:50",
				"27:37", // after a block comment
				"29:25", // field over multiple lines
				"35:3",  // enum
				"33:11", // enum field
				"34:32", // enum field with an option
				"39:3",  // extend
				"38:30", // extend field
				"46:3",  // service
				"42:34", // rpc
				"44:30", // rpc option
				"45:5",  // rpc with a body
			},
		},
		{
			name:          "failures for a file with CRLF",
			inputFilename: "invalid_crlf.proto",
			wantPositions: []string{"1:19", "4:19"},
		},
		{
			name:          "no failures for fields with disable comments",
			inputFilename: "disabled.proto",
			wantPositions: []string{"7:23"},
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			path := setting_test.TestDataPath("rules", "noSpaceBeforeSemicolon", test.inputFilename)
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			proto, err := file.NewProtoFile(path, path).Parse(false)
			if err != nil {
				t.Fatal(err)
			}

			failures, err := rules.NewNoSpaceBeforeSemicolonRule(rule.SeverityError, false).Apply(proto)
			if err != nil {
				t.Fatalf("got err %v, but want nil", err)
			}

			var got []string
			for _, f := range failures {
				if f.RuleID() != "NO_SPACE_BEFORE_SEMICOLON" || f.Message() != "Found whitespace before the semicolon. It should be removed." {
					t.Errorf("got unexpected failure %v", f)
				}
				got = append(got, fmt.Sprintf("%d:%d", f.Pos().Line, f.Pos().Column))
			}
			if !reflect.DeepEqual(got, test.wantPositions) {
				t.Errorf("got %v, but want %v", got, test.wantPositions)
			}

			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, after) {
				t.Errorf("the file was changed without the fix mode")
			}
		})
	}
}

func TestNoSpaceBeforeSemicolonRule_Apply_fix(t *testing.T) {
	tests := []struct {
		name          string
		inputFilename string
		wantFilename  string
	}{
		{
			name:          "no fix for a correct proto",
			inputFilename: "valid.proto",
			wantFilename:  "valid.proto",
		},
		{
			name:          "fix for an incorrect proto",
			inputFilename: "invalid.proto",
			wantFilename:  "fixed.proto",
		},
		{
			name:          "no fix for an already fixed proto",
			inputFilename: "fixed.proto",
			wantFilename:  "fixed.proto",
		},
		{
			name:          "fix for a file with CRLF",
			inputFilename: "invalid_crlf.proto",
			wantFilename:  "fixed_crlf.proto",
		},
		{
			name:          "no fix for fields with disable comments",
			inputFilename: "disabled.proto",
			wantFilename:  "disabled_fixed.proto",
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			r := rules.NewNoSpaceBeforeSemicolonRule(rule.SeverityError, true)
			testApplyFix(t, r, test.inputFilename, test.wantFilename)
		})
	}
}
