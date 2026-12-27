package rules_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yoheimuta/protolint/internal/util_test"

	"github.com/yoheimuta/go-protoparser/v4/parser/meta"

	"github.com/yoheimuta/protolint/internal/linter/file"

	"github.com/yoheimuta/protolint/internal/setting_test"

	"github.com/yoheimuta/protolint/internal/addon/rules"
	"github.com/yoheimuta/protolint/linter/report"
	"github.com/yoheimuta/protolint/linter/rule"
)

func TestIndentRule_FieldOptions(t *testing.T) {
	const input = `syntax = "proto3";

message Example {
  string value = 1 [
          // The ] here is part of the comment.
     deprecated = true,
           json_name = "a]b"
         ];
  string inline_value = 2 [deprecated = true];
  map<string, string> labels = 3
      [
      deprecated = true];
  oneof choice {
    string name = 4 [
    deprecated = true
        ];
  }
}

message ClangFormat {
  google.protobuf.UInt32Value input_size_threshold = 3
      [(validate.rules).uint32 = {lte: 524288 gte: 128}];
  google.protobuf.UInt32Value multiline_options = 4
      [
        deprecated = true
      ];
}

enum Status {
  STATUS_UNSPECIFIED = 0 [
      deprecated = true
    ];
}

message Custom {
  string value = 1 [
        (custom_option) = {
      numbers: [
        1, 2
      ]
    },
      deprecated = true
    ];
}
`
	const want = `syntax = "proto3";

message Example {
  string value = 1 [
    // The ] here is part of the comment.
    deprecated = true,
    json_name = "a]b"
  ];
  string inline_value = 2 [deprecated = true];
  map<string, string> labels = 3
      [
        deprecated = true];
  oneof choice {
    string name = 4 [
      deprecated = true
    ];
  }
}

message ClangFormat {
  google.protobuf.UInt32Value input_size_threshold = 3
      [(validate.rules).uint32 = {lte: 524288 gte: 128}];
  google.protobuf.UInt32Value multiline_options = 4
      [
        deprecated = true
      ];
}

enum Status {
  STATUS_UNSPECIFIED = 0 [
    deprecated = true
  ];
}

message Custom {
  string value = 1 [
    (custom_option) = {
      numbers: [
        1, 2
      ]
    },
    deprecated = true
  ];
}
`
	path := filepath.Join(t.TempDir(), "field_options.proto")
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	apply := func(fix bool) []report.Failure {
		t.Helper()
		proto, err := file.NewProtoFile(path, path).Parse(false)
		if err != nil {
			t.Fatal(err)
		}
		failures, err := rules.NewIndentRule(rule.SeverityError, "", false, fix).Apply(proto)
		if err != nil {
			t.Fatal(err)
		}
		return failures
	}

	var lines []int
	for _, failure := range apply(false) {
		lines = append(lines, failure.Pos().Line)
	}
	if want := []int{5, 6, 7, 8, 12, 15, 16, 31, 32, 37, 42, 43}; !reflect.DeepEqual(lines, want) {
		t.Errorf("lint reported lines %v, want %v", lines, want)
	}

	apply(true)
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("autofix produced:\n%s\nwant:\n%s", got, want)
	}
	if failures := apply(false); len(failures) != 0 {
		t.Errorf("autofixed file still reports failures: %v", failures)
	}
}

func TestIndentRule_Apply(t *testing.T) {
	defaultSpace := strings.Repeat(" ", 2)

	tests := []struct {
		name               string
		inputStyle         string
		inputProtoPath     string
		inputInsertNewline bool
		wantFailures       []report.Failure
		wantExistErr       bool
	}{
		{
			name:           "correct syntax",
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "syntax.proto"),
		},
		{
			name:           "incorrect syntax",
			inputStyle:     defaultSpace,
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "incorrect_syntax.proto"),
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_syntax.proto"),
						Offset:   14,
						Line:     2,
						Column:   5,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"    ",
					"",
				),
			},
		},
		{
			name:           "correct enum",
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "enum.proto"),
		},
		{
			name:           "incorrect enum",
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "incorrect_enum.proto"),
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_enum.proto"),
						Offset:   67,
						Line:     4,
						Column:   9,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"        ",
					defaultSpace,
				),
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_enum.proto"),
						Offset:   114,
						Line:     6,
						Column:   6,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"     ",
					defaultSpace,
				),
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_enum.proto"),
						Offset:   162,
						Line:     7,
						Column:   2,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					" ",
					"",
				),
			},
		},
		{
			name:           "correct message",
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "message.proto"),
		},
		{
			name:           "incorrect message",
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "incorrect_message.proto"),
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_message.proto"),
						Offset:   100,
						Line:     6,
						Column:   3,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"  ",
					strings.Repeat(defaultSpace, 2),
				),
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_message.proto"),
						Offset:   156,
						Line:     9,
						Column:   1,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"",
					defaultSpace,
				),
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_message.proto"),
						Offset:   287,
						Line:     14,
						Column:   7,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"      ",
					strings.Repeat(defaultSpace, 2),
				),
			},
		},
		{
			name:           "handle the proto containing extend. Fix https://github.com/yoheimuta/protolint/issues/63",
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "issue_63.proto"),
		},
		{
			name: `handle the case that the last rpc method of a service is having a statement block.
Fix https://github.com/yoheimuta/protolint/issues/74`,
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "issue_74.proto"),
		},
		{
			name: `skip wrong indentations of inner elements on the same line.
Fix https://github.com/yoheimuta/protolint/issues/139`,
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "issue_139.proto"),
		},
		{
			name: `detect only a toplevel indentation mistake and skip other than that on the same line.
Fix https://github.com/yoheimuta/protolint/issues/139`,
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_139.proto"),
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_139.proto"),
						Offset:   222,
						Line:     11,
						Column:   3,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"  ",
					"",
				),
			},
		},
		{
			name: `do not skip wrong indentations of inner elements on the same line.
Fix https://github.com/yoheimuta/protolint/issues/139`,
			inputProtoPath:     setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_139_short.proto"),
			inputInsertNewline: true,
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_139_short.proto"),
						Offset:   82,
						Line:     7,
						Column:   3,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"  ",
					"",
				),
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_139_short.proto"),
						Offset:   104,
						Line:     7,
						Column:   25,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found a possible incorrect indentation style. Inserting a new line is recommended.`,
				),
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_139_short.proto"),
						Offset:   127,
						Line:     7,
						Column:   48,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found a possible incorrect indentation style. Inserting a new line is recommended.`,
				),
			},
		},
		{
			name: `judge a line that starts with a comment attached to its element by the line's indentation.
Fix https://github.com/yoheimuta/protolint/issues/409`,
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_409.proto"),
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_409.proto"),
						Offset:   80,
						Line:     6,
						Column:   18,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"    ",
					"  ",
				),
			},
		},
		{
			name: `recommend a new line between a comment and the element it precedes on the same line.
Fix https://github.com/yoheimuta/protolint/issues/409`,
			inputProtoPath:     setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_409.proto"),
			inputInsertNewline: true,
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_409.proto"),
						Offset:   80,
						Line:     6,
						Column:   18,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found a possible incorrect indentation style. Inserting a new line is recommended.`,
				),
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_409.proto"),
						Offset:   67,
						Line:     6,
						Column:   5,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"    ",
					"  ",
				),
			},
		},
		{
			name: `measure a line's indentation up to its first element, not across a comment before it.
Fix https://github.com/yoheimuta/protolint/issues/349`,
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_349.proto"),
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_349.proto"),
						Offset:   51,
						Line:     3,
						Column:   32,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"  ",
					"",
				),
			},
		},
		{
			name: `report the indentation on the element that starts the line and a new line for the one after it.
Fix https://github.com/yoheimuta/protolint/issues/349`,
			inputProtoPath:     setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_349.proto"),
			inputInsertNewline: true,
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_349.proto"),
						Offset:   51,
						Line:     3,
						Column:   32,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found a possible incorrect indentation style. Inserting a new line is recommended.`,
				),
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "incorrect_issue_349.proto"),
						Offset:   22,
						Line:     3,
						Column:   3,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"  ",
					"",
				),
			},
		},
		{
			name: `handle the case that the proto has a mixture of line ending formats like LF and CRLF.
Fix https://github.com/yoheimuta/protolint/issues/280`,
			inputProtoPath: setting_test.TestDataPath("rules", "indentrule", "issue_280_mix_lineending.proto"),
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{
						Filename: setting_test.TestDataPath("rules", "indentrule", "issue_280_mix_lineending.proto"),
						Offset:   580,
						Line:     27,
						Column:   5,
					},
					"INDENT",
					string(rule.SeverityError),
					`Found an incorrect indentation style "%s". "%s" is correct.`,
					"    ",
					"  ",
				),
			},
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			rule := rules.NewIndentRule(
				rule.SeverityError,
				test.inputStyle,
				!test.inputInsertNewline,
				false,
			)

			proto, err := file.NewProtoFile(test.inputProtoPath, test.inputProtoPath).Parse(false)
			if err != nil {
				t.Errorf("%v", err)
				return
			}

			got, err := rule.Apply(proto)
			if test.wantExistErr {
				if err == nil {
					t.Errorf("got err nil, but want err")
				}
				return
			}
			if err != nil {
				t.Errorf("got err %v, but want nil", err)
				return
			}

			if !reflect.DeepEqual(got, test.wantFailures) {
				t.Errorf("got %v, but want %v", got, test.wantFailures)
				if len(got) != len(test.wantFailures) {
					t.Errorf("len(got) %v, but len(want) %v", len(got), len(test.wantFailures))
					return
				}
				for k, v := range got {
					if !reflect.DeepEqual(v.Pos(), test.wantFailures[k].Pos()) {
						t.Errorf("got[%v].Pos() %v(offset=%v), but want[%v].Pos() %v", k, v.Pos(), v.Pos().Offset, k, test.wantFailures[k].Pos())
						continue
					}
					if !reflect.DeepEqual(v.Message(), test.wantFailures[k].Message()) {
						t.Errorf("got[%v].Message() %v, but want[%v].Message() %v", k, v.Message(), k, test.wantFailures[k].Message())
						continue
					}
					if !reflect.DeepEqual(v, test.wantFailures[k]) {
						t.Errorf("got[%v] %v, but want[%v] %v", k, v, k, test.wantFailures[k])
						continue
					}
				}
			}
		})
	}
}

func newTestIndentData(
	fileName string,
) (util_test.TestData, error) {
	return util_test.NewTestData(setting_test.TestDataPath("rules", "indentrule", fileName))
}

func TestIndentRule_Apply_fix(t *testing.T) {
	space2 := strings.Repeat(" ", 2)

	correctSyntaxPath, err := newTestIndentData("syntax.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	incorrectSyntaxPath, err := newTestIndentData("incorrect_syntax.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	correctEnumPath, err := newTestIndentData("enum.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	incorrectEnumPath, err := newTestIndentData("incorrect_enum.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	correctMessagePath, err := newTestIndentData("message.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	incorrectMessagePath, err := newTestIndentData("incorrect_message.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	correctIssue99Path, err := newTestIndentData("issue_99.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	incorrectIssue99Path, err := newTestIndentData("incorrect_issue_99.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	incorrectIssue139Path, err := newTestIndentData("incorrect_issue_139.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	correctIssue139Path, err := newTestIndentData("issue_139.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	correctIssue139InsertPath, err := newTestIndentData("issue_139_insert_linebreaks.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	incorrectIssue409Path, err := newTestIndentData("incorrect_issue_409.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	correctIssue409Path, err := newTestIndentData("issue_409.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	correctIssue409InsertPath, err := newTestIndentData("issue_409_insert_linebreaks.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	incorrectIssue409MultibytePath, err := newTestIndentData("incorrect_issue_409_multibyte.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	correctIssue409MultibytePath, err := newTestIndentData("issue_409_multibyte.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	correctIssue409MultibyteInsertPath, err := newTestIndentData("issue_409_multibyte_insert_linebreaks.proto")
	if err != nil {
		t.Errorf("got err %v", err)
		return
	}

	tests := []struct {
		name               string
		inputTestData      util_test.TestData
		inputInsertNewline bool
		wantCorrectData    util_test.TestData
	}{
		{
			name:            "correct syntax",
			inputTestData:   correctSyntaxPath,
			wantCorrectData: correctSyntaxPath,
		},
		{
			name:            "incorrect syntax",
			inputTestData:   incorrectSyntaxPath,
			wantCorrectData: correctSyntaxPath,
		},
		{
			name:            "correct enum",
			inputTestData:   correctEnumPath,
			wantCorrectData: correctEnumPath,
		},
		{
			name:            "incorrect enum",
			inputTestData:   incorrectEnumPath,
			wantCorrectData: correctEnumPath,
		},
		{
			name:            "correct message",
			inputTestData:   correctMessagePath,
			wantCorrectData: correctMessagePath,
		},
		{
			name:            "incorrect message",
			inputTestData:   incorrectMessagePath,
			wantCorrectData: correctMessagePath,
		},
		{
			name:            "correct issue_99",
			inputTestData:   correctIssue99Path,
			wantCorrectData: correctIssue99Path,
		},
		{
			name:            "incorrect issue_99",
			inputTestData:   incorrectIssue99Path,
			wantCorrectData: correctIssue99Path,
		},
		{
			name:            "do nothing against inner elements on the same line. Fix https://github.com/yoheimuta/protolint/issues/139",
			inputTestData:   incorrectIssue139Path,
			wantCorrectData: correctIssue139Path,
		},
		{
			name:               "insert linebreaks against inner elements on the same line. Fix https://github.com/yoheimuta/protolint/issues/139",
			inputTestData:      incorrectIssue139Path,
			inputInsertNewline: true,
			wantCorrectData:    correctIssue139InsertPath,
		},
		{
			name:            "re-indent a line that starts with a comment attached to its element. Fix https://github.com/yoheimuta/protolint/issues/409",
			inputTestData:   incorrectIssue409Path,
			wantCorrectData: correctIssue409Path,
		},
		{
			name:               "insert a linebreak between a comment and the element it precedes on the same line. Fix https://github.com/yoheimuta/protolint/issues/409",
			inputTestData:      incorrectIssue409Path,
			inputInsertNewline: true,
			wantCorrectData:    correctIssue409InsertPath,
		},
		{
			name:            "re-indent a line whose leading comment has multibyte characters",
			inputTestData:   incorrectIssue409MultibytePath,
			wantCorrectData: correctIssue409MultibytePath,
		},
		{
			name:               "insert linebreaks at the right byte offsets on a line with multibyte characters",
			inputTestData:      incorrectIssue409MultibytePath,
			inputInsertNewline: true,
			wantCorrectData:    correctIssue409MultibyteInsertPath,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			rule_to_test := rules.NewIndentRule(
				rule.SeverityError,
				space2,
				!test.inputInsertNewline,
				true,
			)

			proto, err := file.NewProtoFile(test.inputTestData.FilePath, test.inputTestData.FilePath).Parse(false)
			if err != nil {
				t.Errorf("%v", err)
				return
			}

			_, err = rule_to_test.Apply(proto)
			if err != nil {
				t.Errorf("got err %v, but want nil", err)
				return
			}

			got, err := test.inputTestData.Data()
			if !reflect.DeepEqual(got, test.wantCorrectData.OriginData) {
				t.Errorf(
					"got %s(%v), but want %s(%v)",
					string(got), got,
					string(test.wantCorrectData.OriginData), test.wantCorrectData.OriginData,
				)
			}

			// restore the file
			defer func() {
				err = test.inputTestData.Restore()
				if err != nil {
					t.Errorf("got err %v", err)
				}
			}()

			// check whether the modified content can pass the lint in the end.
			ruleOnlyCheck := rules.NewIndentRule(
				rule.SeverityError,
				space2,
				!test.inputInsertNewline,
				false,
			)
			proto, err = file.NewProtoFile(test.inputTestData.FilePath, test.inputTestData.FilePath).Parse(false)
			if err != nil {
				t.Errorf("%v", err)
				return
			}
			gotCheck, err := ruleOnlyCheck.Apply(proto)
			if err != nil {
				t.Errorf("got err %v, but want nil", err)
				return
			}
			if 0 < len(gotCheck) {
				t.Errorf("got failures %v, but want no failures", gotCheck)
				return
			}
		})
	}
}
