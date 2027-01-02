package rules_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yoheimuta/go-protoparser/v4/parser"
	"github.com/yoheimuta/go-protoparser/v4/parser/meta"

	"github.com/yoheimuta/protolint/internal/addon/rules"
	"github.com/yoheimuta/protolint/internal/linter/file"
	"github.com/yoheimuta/protolint/linter/autodisable"
	"github.com/yoheimuta/protolint/linter/report"
	"github.com/yoheimuta/protolint/linter/rule"
)

func TestFieldNamesExcludeReservedNamesRule_Metadata(t *testing.T) {
	r := rules.NewFieldNamesExcludeReservedNamesRule(rule.SeverityError, nil, nil, nil, autodisable.Noop)
	if got := r.ID(); got != "FIELD_NAMES_EXCLUDE_RESERVED_NAMES" {
		t.Errorf("ID() = %q, want %q", got, "FIELD_NAMES_EXCLUDE_RESERVED_NAMES")
	}
	if r.IsOfficial() {
		t.Error("IsOfficial() = true, want false")
	}
	if got := r.Purpose(); got == "" {
		t.Error("Purpose() should not be empty")
	}
}

func TestFieldNamesExcludeReservedNamesRule_Apply(t *testing.T) {
	tests := []struct {
		name               string
		inputLanguages     []string
		inputReservedNames []string
		inputExcludes      []string
		inputProto         *parser.Proto
		wantFailures       []report.Failure
		wantErrContains    string
	}{
		{
			name: "no failures for empty proto",
			inputProto: &parser.Proto{
				ProtoBody: []parser.Visitee{},
			},
		},
		{
			name:           "no failures for non-reserved and compound field names",
			inputLanguages: []string{"c", "cpp"},
			inputProto: &parser.Proto{
				ProtoBody: []parser.Visitee{
					&parser.Message{
						MessageName: "Config",
						MessageBody: []parser.Visitee{
							&parser.Field{FieldName: "default_value"},
							&parser.Field{FieldName: "class_name"},
							&parser.MapField{MapName: "return_codes"},
							&parser.Oneof{
								OneofName: "choice",
								OneofFields: []*parser.OneofField{
									{FieldName: "auto_detect"},
								},
							},
						},
					},
				},
			},
		},
		{
			name:           "failures for reserved names in field, map, oneof, and nested message for c/cpp",
			inputLanguages: []string{"c", "cpp"},
			inputProto: &parser.Proto{
				ProtoBody: []parser.Visitee{
					&parser.Message{
						MessageName: "Outer",
						MessageBody: []parser.Visitee{
							&parser.Field{
								FieldName: "default",
								Meta: meta.Meta{
									Pos: meta.Position{Filename: "example.proto", Line: 4, Column: 3},
								},
							},
							&parser.MapField{
								MapName: "class",
								Meta: meta.Meta{
									Pos: meta.Position{Filename: "example.proto", Line: 5, Column: 3},
								},
							},
							&parser.Oneof{
								OneofName: "payload",
								OneofFields: []*parser.OneofField{
									{
										FieldName: "return",
										Meta: meta.Meta{
											Pos: meta.Position{Filename: "example.proto", Line: 7, Column: 5},
										},
									},
								},
							},
							&parser.Message{
								MessageName: "Inner",
								MessageBody: []parser.Visitee{
									&parser.Field{
										FieldName: "namespace",
										Meta: meta.Meta{
											Pos: meta.Position{Filename: "example.proto", Line: 10, Column: 5},
										},
									},
								},
							},
						},
					},
				},
			},
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{Filename: "example.proto", Line: 4, Column: 3},
					"FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
					string(rule.SeverityError),
					`Field name "default" is a reserved keyword in c, cpp`,
				),
				report.Failuref(
					meta.Position{Filename: "example.proto", Line: 5, Column: 3},
					"FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
					string(rule.SeverityError),
					`Field name "class" is a reserved keyword in cpp`,
				),
				report.Failuref(
					meta.Position{Filename: "example.proto", Line: 7, Column: 5},
					"FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
					string(rule.SeverityError),
					`Field name "return" is a reserved keyword in c, cpp`,
				),
				report.Failuref(
					meta.Position{Filename: "example.proto", Line: 10, Column: 5},
					"FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
					string(rule.SeverityError),
					`Field name "namespace" is a reserved keyword in cpp`,
				),
			},
		},
		{
			name: "defaults to all built-in languages when both languages and reserved_names are empty",
			inputProto: &parser.Proto{
				ProtoBody: []parser.Visitee{
					&parser.Message{
						MessageName: "Item",
						MessageBody: []parser.Visitee{
							&parser.Field{
								FieldName: "default",
								Meta: meta.Meta{
									Pos: meta.Position{Filename: "example.proto", Line: 3, Column: 3},
								},
							},
						},
					},
				},
			},
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{Filename: "example.proto", Line: 3, Column: 3},
					"FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
					string(rule.SeverityError),
					`Field name "default" is a reserved keyword in c, cpp, csharp, go, java, javascript, php, typescript`,
				),
			},
		},
		{
			name:           "language aliases are normalized and deduplicated",
			inputLanguages: []string{"C++", "cpp", "Py", "golang", "rs", "js", "ts", "c#", "rb"},
			inputProto: &parser.Proto{
				ProtoBody: []parser.Visitee{
					&parser.Message{
						MessageName: "Sample",
						MessageBody: []parser.Visitee{
							&parser.Field{
								FieldName: "lambda",
								Meta: meta.Meta{
									Pos: meta.Position{Filename: "example.proto", Line: 3, Column: 3},
								},
							},
							&parser.Field{
								FieldName: "crate",
								Meta: meta.Meta{
									Pos: meta.Position{Filename: "example.proto", Line: 4, Column: 3},
								},
							},
							&parser.Field{
								FieldName: "defer",
								Meta: meta.Meta{
									Pos: meta.Position{Filename: "example.proto", Line: 5, Column: 3},
								},
							},
						},
					},
				},
			},
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{Filename: "example.proto", Line: 3, Column: 3},
					"FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
					string(rule.SeverityError),
					`Field name "lambda" is a reserved keyword in python`,
				),
				report.Failuref(
					meta.Position{Filename: "example.proto", Line: 4, Column: 3},
					"FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
					string(rule.SeverityError),
					`Field name "crate" is a reserved keyword in rust`,
				),
				report.Failuref(
					meta.Position{Filename: "example.proto", Line: 5, Column: 3},
					"FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
					string(rule.SeverityError),
					`Field name "defer" is a reserved keyword in go`,
				),
			},
		},
		{
			name:           "language scoping avoids flagging keywords from other languages",
			inputLanguages: []string{"python"},
			inputProto: &parser.Proto{
				ProtoBody: []parser.Visitee{
					&parser.Message{
						MessageName: "Sample",
						MessageBody: []parser.Visitee{
							&parser.Field{FieldName: "default"},
							&parser.Field{FieldName: "struct"},
							&parser.Field{
								FieldName: "def",
								Meta: meta.Meta{
									Pos: meta.Position{Filename: "example.proto", Line: 5, Column: 3},
								},
							},
						},
					},
				},
			},
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{Filename: "example.proto", Line: 5, Column: 3},
					"FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
					string(rule.SeverityError),
					`Field name "def" is a reserved keyword in python`,
				),
			},
		},
		{
			name:               "custom reserved_names without languages only checks custom names",
			inputReservedNames: []string{"descriptor", "prototype"},
			inputProto: &parser.Proto{
				ProtoBody: []parser.Visitee{
					&parser.Message{
						MessageName: "Sample",
						MessageBody: []parser.Visitee{
							&parser.Field{FieldName: "default"},
							&parser.Field{
								FieldName: "descriptor",
								Meta: meta.Meta{
									Pos: meta.Position{Filename: "example.proto", Line: 4, Column: 3},
								},
							},
						},
					},
				},
			},
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{Filename: "example.proto", Line: 4, Column: 3},
					"FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
					string(rule.SeverityError),
					`Field name "descriptor" is a reserved name`,
				),
			},
		},
		{
			name:               "excludes skips configured reserved field names",
			inputLanguages:     []string{"cpp"},
			inputReservedNames: []string{"custom_kw"},
			inputExcludes:      []string{"default", "custom_kw"},
			inputProto: &parser.Proto{
				ProtoBody: []parser.Visitee{
					&parser.Message{
						MessageName: "Sample",
						MessageBody: []parser.Visitee{
							&parser.Field{FieldName: "default"},
							&parser.Field{FieldName: "custom_kw"},
							&parser.Field{
								FieldName: "class",
								Meta: meta.Meta{
									Pos: meta.Position{Filename: "example.proto", Line: 5, Column: 3},
								},
							},
						},
					},
				},
			},
			wantFailures: []report.Failure{
				report.Failuref(
					meta.Position{Filename: "example.proto", Line: 5, Column: 3},
					"FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
					string(rule.SeverityError),
					`Field name "class" is a reserved keyword in cpp`,
				),
			},
		},
		{
			name:            "returns error for unsupported language",
			inputLanguages:  []string{"cpp", "unknownlang"},
			inputProto:      &parser.Proto{},
			wantErrContains: `unsupported language "unknownlang"`,
		},
		{
			name:           "honors protolint:disable:this and protolint:disable:next comments",
			inputLanguages: []string{"cpp"},
			inputProto: &parser.Proto{
				ProtoBody: []parser.Visitee{
					&parser.Message{
						MessageName: "Sample",
						MessageBody: []parser.Visitee{
							&parser.Field{
								FieldName: "default",
								InlineComment: &parser.Comment{
									Raw: "// protolint:disable:this FIELD_NAMES_EXCLUDE_RESERVED_NAMES",
								},
							},
							&parser.Field{
								FieldName: "class",
								Comments: []*parser.Comment{
									{Raw: "// protolint:disable:next FIELD_NAMES_EXCLUDE_RESERVED_NAMES"},
								},
							},
						},
					},
				},
			},
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			r := rules.NewFieldNamesExcludeReservedNamesRule(
				rule.SeverityError,
				test.inputLanguages,
				test.inputReservedNames,
				test.inputExcludes,
				autodisable.Noop,
			)
			got, err := r.Apply(test.inputProto)
			if test.wantErrContains != "" {
				if err == nil {
					t.Fatalf("got err nil, want error containing %q", test.wantErrContains)
				}
				if !strings.Contains(err.Error(), test.wantErrContains) {
					t.Fatalf("got err %q, want containing %q", err.Error(), test.wantErrContains)
				}
				return
			}
			if err != nil {
				t.Fatalf("got err %v, want nil", err)
			}
			if !reflect.DeepEqual(got, test.wantFailures) {
				t.Errorf("got %v, want %v", got, test.wantFailures)
			}
		})
	}
}

func TestFieldNamesExcludeReservedNamesRule_Apply_AutoDisable(t *testing.T) {
	input := `syntax = "proto3";

message Sample {
  string default = 1;
}
`
	wantNext := `syntax = "proto3";

message Sample {
  // protolint:disable:next FIELD_NAMES_EXCLUDE_RESERVED_NAMES
  string default = 1;
}
`
	wantThis := `syntax = "proto3";

message Sample {
  string default = 1; // protolint:disable:this FIELD_NAMES_EXCLUDE_RESERVED_NAMES
}
`

	tests := []struct {
		name            string
		autoDisableType autodisable.PlacementType
		want            string
	}{
		{
			name:            "auto disable next",
			autoDisableType: autodisable.Next,
			want:            wantNext,
		},
		{
			name:            "auto disable this",
			autoDisableType: autodisable.ThisThenNext,
			want:            wantThis,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sample.proto")
			if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
				t.Fatalf("write proto: %v", err)
			}

			proto, err := file.NewProtoFile(path, path).Parse(false)
			if err != nil {
				t.Fatalf("parse proto: %v", err)
			}

			r := rules.NewFieldNamesExcludeReservedNamesRule(
				rule.SeverityError,
				[]string{"cpp"},
				nil,
				nil,
				test.autoDisableType,
			)
			if _, applyErr := r.Apply(proto); applyErr != nil {
				t.Fatalf("Apply: %v", applyErr)
			}

			gotBytes, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read proto: %v", err)
			}
			if string(gotBytes) != test.want {
				t.Errorf("got:\n%s\nwant:\n%s", string(gotBytes), test.want)
			}
		})
	}
}
