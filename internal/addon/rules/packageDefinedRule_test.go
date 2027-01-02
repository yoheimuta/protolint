package rules_test

import (
	"testing"

	"github.com/yoheimuta/go-protoparser/v4/parser"
	"github.com/yoheimuta/protolint/internal/cmd/subcmds"
	"github.com/yoheimuta/protolint/internal/linter/config"
	"github.com/yoheimuta/protolint/linter/autodisable"
	"github.com/yoheimuta/protolint/linter/rule"
)

func TestPackageDefinedRule_Apply(t *testing.T) {
	registered, err := subcmds.NewAllRules(config.RulesOption{}, false, autodisable.Noop, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	var selected rule.Rule
	for _, r := range registered {
		if r.ID() == "PACKAGE_DEFINED" {
			selected = r
			break
		}
	}
	if selected == nil {
		t.Fatal("PACKAGE_DEFINED not registered")
	}
	if selected.IsOfficial() {
		t.Fatal("PACKAGE_DEFINED must be opt-in")
	}
	cases := []struct {
		name string
		body []parser.Visitee
		want int
	}{
		{"empty proto", nil, 1},
		{"proto2 without package", []parser.Visitee{&parser.Syntax{ProtobufVersion: "proto2"}, &parser.Message{}}, 1},
		{"proto3 without package", []parser.Visitee{&parser.Syntax{ProtobufVersion: "proto3"}, &parser.Option{}}, 1},
		{"package declaration", []parser.Visitee{&parser.Package{Name: "example"}}, 0},
		{"qualified package", []parser.Visitee{&parser.Syntax{ProtobufVersion: "proto3"}, &parser.Package{Name: "example.v1"}, &parser.Message{}}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			failures, err := selected.Apply(&parser.Proto{Meta: &parser.ProtoMeta{Filename: "example.proto"}, ProtoBody: tc.body})
			if err != nil {
				t.Fatal(err)
			}
			if len(failures) != tc.want {
				t.Fatalf("got %v; want %d failures", failures, tc.want)
			}
			if tc.want != 0 {
				f := failures[0]
				if f.RuleID() != "PACKAGE_DEFINED" || f.Pos().Filename != "example.proto" || f.Pos().Line != 1 || f.Pos().Column != 1 {
					t.Fatalf("bad failure: %v", f)
				}
			}
		})
	}
}
