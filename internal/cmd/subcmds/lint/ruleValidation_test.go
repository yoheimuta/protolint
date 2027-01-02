package lint_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yoheimuta/protolint/internal/addon/plugin/proto"
	"github.com/yoheimuta/protolint/internal/addon/plugin/shared"
	"github.com/yoheimuta/protolint/internal/cmd/subcmds/lint"
	"github.com/yoheimuta/protolint/internal/osutil"
)

func TestCmdLint_ValidateRuleIDs(t *testing.T) {
	const content = "syntax = \"proto3\";\n\nmessage Example {\n    string name = 1;\n}\n"
	tests := []struct {
		name, configuration, wantText string
		wantCode                      osutil.ExitCode
	}{
		{"unknown add", "lint:\n  rules:\n    no_default: true\n    add: [INDNENT]\n", "INDNENT", osutil.ExitInternalFailure},
		{"trailing whitespace", "lint:\n  rules:\n    no_default: true\n    add: ['INDENT ']\n", "INDENT ", osutil.ExitInternalFailure},
		{"unknown remove", "lint:\n  rules:\n    remove: [INDNENT]\n", "INDNENT", osutil.ExitInternalFailure},
		{"known nondefault and removal", "lint:\n  rules:\n    no_default: true\n    add: [INDENT, FILE_HAS_COMMENT]\n    remove: [INDENT, FILE_HAS_COMMENT]\n  ignores:\n    - id: INDENT\n      files: [absent.proto]\n", "", osutil.ExitSuccess},
		{"known enabled rule runs", "lint:\n  rules:\n    no_default: true\n    add: [INDENT]\n", "incorrect indentation style", osutil.ExitLintFailure},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			filePath := filepath.Join(dir, "example.proto")
			configPath := filepath.Join(dir, "protolint.yaml")
			if err := os.WriteFile(filePath, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(configPath, []byte(tc.configuration), 0600); err != nil {
				t.Fatal(err)
			}
			flags, err := lint.NewFlags([]string{"-config_path", configPath, filePath})
			if err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			cmd, err := lint.NewCmdLint(flags, &stdout, &stderr)
			if err != nil {
				t.Fatal(err)
			}
			if got := cmd.Run(); got != tc.wantCode {
				t.Errorf("got exit code %v, want %v; stderr: %s", got, tc.wantCode, stderr.String())
			}
			if !strings.Contains(stderr.String(), tc.wantText) {
				t.Errorf("expected stderr to contain %q, got %q", tc.wantText, stderr.String())
			}
		})
	}
}

func TestCmdLint_ValidateDirectiveRuleIDs(t *testing.T) {
	tests := []struct {
		name, content, wantText string
		wantCode                osutil.ExitCode
	}{
		{"unknown disable", "syntax = \"proto3\";\n// protolint:disable INDNENT\nmessage Example {\n}\n", "INDNENT", osutil.ExitInternalFailure},
		{"unknown enable", "syntax = \"proto3\";\n// protolint:enable INDNENT\nmessage Example {\n}\n", "INDNENT", osutil.ExitInternalFailure},
		{"unknown next second ID", "syntax = \"proto3\";\n// protolint:disable:next INDENT INDNENT\nmessage Example {\n}\n", "INDNENT", osutil.ExitInternalFailure},
		{"unknown this", "syntax = \"proto3\";\nmessage Example {\n  string name = 1; // protolint:disable:this INDNENT\n}\n", "INDNENT", osutil.ExitInternalFailure},
		{"known directive still suppresses selected rule", "syntax = \"proto3\";\n// protolint:disable INDENT\nmessage Example {\n    string name = 1;\n}\n", "", osutil.ExitSuccess},
		{"known nondefault", "syntax = \"proto3\";\n// protolint:disable FILE_HAS_COMMENT\nmessage Example {\n}\n", "", osutil.ExitSuccess},
		{"known block", "syntax = \"proto3\";\n/* protolint:disable INDENT */\nmessage Example {\n}\n", "", osutil.ExitSuccess},
		{"unknown multiline block", "syntax = \"proto3\";\n/*\n * protolint:disable:next INDNENT\n */\nmessage Example {\n}\n", "INDNENT", osutil.ExitInternalFailure},
		{"known explanation marker", "syntax = \"proto3\";\n// protolint:disable INDENT // reason\nmessage Example {\n}\n", "", osutil.ExitSuccess},
		{"ordinary string", "syntax = \"proto3\";\noption java_package = \"protolint:disable INDNENT\";\n", "", osutil.ExitSuccess},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			filePath := filepath.Join(dir, "example.proto")
			configPath := filepath.Join(dir, "protolint.yaml")
			if err := os.WriteFile(filePath, []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(configPath, []byte("lint:\n  rules:\n    no_default: true\n    add: [INDENT]\n"), 0600); err != nil {
				t.Fatal(err)
			}
			flags, err := lint.NewFlags([]string{"-config_path", configPath, filePath})
			if err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			cmd, err := lint.NewCmdLint(flags, &stdout, &stderr)
			if err != nil {
				t.Fatal(err)
			}
			if got := cmd.Run(); got != tc.wantCode {
				t.Errorf("got exit %v, want %v; stderr %s", got, tc.wantCode, stderr.String())
			}
			if !strings.Contains(stderr.String(), tc.wantText) {
				t.Errorf("stderr %q missing %q", stderr.String(), tc.wantText)
			}
		})
	}
}

type validationPlugin struct {
	applied bool
}

func (p *validationPlugin) ListRules(*proto.ListRulesRequest) (*proto.ListRulesResponse, error) {
	return &proto.ListRulesResponse{Rules: []*proto.ListRulesResponse_Rule{{Id: "CUSTOM_RULE", Purpose: "Test plugin registry"}}}, nil
}

func (p *validationPlugin) Apply(*proto.ApplyRequest) (*proto.ApplyResponse, error) {
	p.applied = true
	return &proto.ApplyResponse{}, nil
}

func TestCmdLint_ValidatePluginRuleIDs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "example.proto")
	conf := filepath.Join(dir, "protolint.yaml")
	if err := os.WriteFile(path, []byte("syntax = \"proto3\";\n// protolint:disable CUSTOM_RULE\nmessage Example {\n}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(conf, []byte("lint:\n  rules:\n    no_default: true\n    add: [CUSTOM_RULE]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	flags, err := lint.NewFlags([]string{"-config_path", conf, path})
	if err != nil {
		t.Fatal(err)
	}
	p := &validationPlugin{}
	flags.Plugins = []shared.RuleSet{p}
	var stdout, stderr bytes.Buffer
	cmd, err := lint.NewCmdLint(flags, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if got := cmd.Run(); got != osutil.ExitSuccess {
		t.Errorf("exit %v; stderr %s", got, stderr.String())
	}
	if !p.applied {
		t.Error("expected registered plugin rule to run")
	}
}

func TestCmdLint_UnknownRuleEmbeddedConfig(t *testing.T) {
	tests := []struct{ name, config string }{
		{"package.json", `{"name":"example","protolint":{"rules":{"add":["INDNENT"]}}}`},
		{"pyproject.toml", "[tools.protolint.rules]\nadd = [\"INDNENT\"]\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "example.proto")
			conf := filepath.Join(dir, tc.name)
			if err := os.WriteFile(path, []byte("syntax = \"proto3\";\n"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(conf, []byte(tc.config), 0600); err != nil {
				t.Fatal(err)
			}
			flags, err := lint.NewFlags([]string{"-config_path", conf, path})
			if err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			cmd, err := lint.NewCmdLint(flags, &stdout, &stderr)
			if err != nil {
				t.Fatal(err)
			}
			if got := cmd.Run(); got != osutil.ExitInternalFailure {
				t.Errorf("exit %v; stderr %s", got, stderr.String())
			}
			if !strings.Contains(stderr.String(), "INDNENT") {
				t.Errorf("expected unknown rule error, got %s", stderr.String())
			}
		})
	}
}
