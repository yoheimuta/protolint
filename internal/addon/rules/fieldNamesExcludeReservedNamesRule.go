package rules

import (
	"fmt"
	"sort"
	"strings"

	"github.com/yoheimuta/go-protoparser/v4/parser"
	"github.com/yoheimuta/go-protoparser/v4/parser/meta"

	"github.com/yoheimuta/protolint/linter/autodisable"
	"github.com/yoheimuta/protolint/linter/report"
	"github.com/yoheimuta/protolint/linter/rule"
	"github.com/yoheimuta/protolint/linter/visitor"
)

var languageAliases = map[string]string{
	"c":          "c",
	"cpp":        "cpp",
	"c++":        "cpp",
	"csharp":     "csharp",
	"c#":         "csharp",
	"cs":         "csharp",
	"go":         "go",
	"golang":     "go",
	"java":       "java",
	"javascript": "javascript",
	"js":         "javascript",
	"php":        "php",
	"python":     "python",
	"py":         "python",
	"ruby":       "ruby",
	"rb":         "ruby",
	"rust":       "rust",
	"rs":         "rust",
	"typescript": "typescript",
	"ts":         "typescript",
}

var reservedKeywordsByLanguage = map[string][]string{
	"c": {
		"auto", "break", "case", "char", "const", "continue", "default", "do",
		"double", "else", "enum", "extern", "float", "for", "goto", "if",
		"inline", "int", "long", "register", "restrict", "return", "short",
		"signed", "sizeof", "static", "struct", "switch", "typedef", "union",
		"unsigned", "void", "volatile", "while",
		"_Alignas", "_Alignof", "_Atomic", "_Bool", "_Complex", "_Generic",
		"_Imaginary", "_Noreturn", "_Static_assert", "_Thread_local",
	},
	"cpp": {
		"alignas", "alignof", "and", "and_eq", "asm", "auto", "bitand", "bitor",
		"bool", "break", "case", "catch", "char", "char8_t", "char16_t", "char32_t",
		"class", "compl", "concept", "const", "consteval", "constexpr", "constinit",
		"const_cast", "continue", "co_await", "co_return", "co_yield", "decltype",
		"default", "delete", "do", "double", "dynamic_cast", "else", "enum",
		"explicit", "export", "extern", "false", "float", "for", "friend", "goto",
		"if", "inline", "int", "long", "mutable", "namespace", "new", "noexcept",
		"not", "not_eq", "nullptr", "operator", "or", "or_eq", "private",
		"protected", "public", "register", "reinterpret_cast", "requires", "return",
		"short", "signed", "sizeof", "static", "static_assert", "static_cast",
		"struct", "switch", "template", "this", "thread_local", "throw", "true",
		"try", "typedef", "typeid", "typename", "union", "unsigned", "using",
		"virtual", "void", "volatile", "wchar_t", "while", "xor", "xor_eq",
	},
	"csharp": {
		"abstract", "as", "base", "bool", "break", "byte", "case", "catch",
		"char", "checked", "class", "const", "continue", "decimal", "default",
		"delegate", "do", "double", "else", "enum", "event", "explicit", "extern",
		"false", "finally", "fixed", "float", "for", "foreach", "goto", "if",
		"implicit", "in", "int", "interface", "internal", "is", "lock", "long",
		"namespace", "new", "null", "object", "operator", "out", "override",
		"params", "private", "protected", "public", "readonly", "ref", "return",
		"sbyte", "sealed", "short", "sizeof", "stackalloc", "static", "string",
		"struct", "switch", "this", "throw", "true", "try", "typeof", "uint",
		"ulong", "unchecked", "unsafe", "ushort", "using", "virtual", "void",
		"volatile", "while",
	},
	"go": {
		"break", "case", "chan", "const", "continue", "default", "defer", "else",
		"fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
		"map", "package", "range", "return", "select", "struct", "switch", "type",
		"var",
	},
	"java": {
		"abstract", "assert", "boolean", "break", "byte", "case", "catch", "char",
		"class", "const", "continue", "default", "do", "double", "else", "enum",
		"extends", "false", "final", "finally", "float", "for", "goto", "if",
		"implements", "import", "instanceof", "int", "interface", "long", "native",
		"new", "null", "package", "private", "protected", "public", "return",
		"short", "static", "strictfp", "super", "switch", "synchronized", "this",
		"throw", "throws", "transient", "true", "try", "void", "volatile", "while",
	},
	"javascript": {
		"await", "break", "case", "catch", "class", "const", "continue", "debugger",
		"default", "delete", "do", "else", "enum", "export", "extends", "false",
		"finally", "for", "function", "if", "implements", "import", "in",
		"instanceof", "interface", "let", "new", "null", "package", "private",
		"protected", "public", "return", "static", "super", "switch", "this",
		"throw", "true", "try", "typeof", "var", "void", "while", "with", "yield",
	},
	"php": {
		"abstract", "and", "array", "as", "break", "callable", "case", "catch",
		"class", "clone", "const", "continue", "declare", "default", "die", "do",
		"echo", "else", "elseif", "empty", "enddeclare", "endfor", "endforeach",
		"endif", "endswitch", "endwhile", "eval", "exit", "extends", "final",
		"finally", "fn", "for", "foreach", "function", "global", "goto", "if",
		"implements", "include", "include_once", "instanceof", "insteadof",
		"interface", "isset", "list", "match", "namespace", "new", "or", "print",
		"private", "protected", "public", "readonly", "require", "require_once",
		"return", "static", "switch", "throw", "trait", "try", "unset", "use",
		"var", "while", "xor", "yield",
	},
	"python": {
		"False", "None", "True", "and", "as", "assert", "async", "await", "break",
		"class", "continue", "def", "del", "elif", "else", "except", "finally",
		"for", "from", "global", "if", "import", "in", "is", "lambda", "nonlocal",
		"not", "or", "pass", "raise", "return", "try", "while", "with", "yield",
	},
	"ruby": {
		"BEGIN", "END", "alias", "and", "begin", "break", "case", "class", "def",
		"do", "else", "elsif", "end", "ensure", "false", "for", "if",
		"in", "module", "next", "nil", "not", "or", "redo", "rescue", "retry",
		"return", "self", "super", "then", "true", "undef", "unless", "until",
		"when", "while", "yield",
	},
	"rust": {
		"Self", "abstract", "as", "async", "await", "become", "box", "break",
		"const", "continue", "crate", "do", "dyn", "else", "enum", "extern",
		"false", "final", "fn", "for", "if", "impl", "in", "let", "loop", "macro",
		"match", "mod", "move", "mut", "override", "priv", "pub", "ref", "return",
		"self", "static", "struct", "super", "trait", "true", "try", "type",
		"typeof", "unsafe", "unsized", "use", "virtual", "where", "while", "yield",
	},
	"typescript": {
		"await", "break", "case", "catch", "class", "const", "continue", "debugger",
		"default", "delete", "do", "else", "enum", "export", "extends", "false",
		"finally", "for", "function", "if", "implements", "import", "in",
		"instanceof", "interface", "let", "new", "null", "package", "private",
		"protected", "public", "return", "static", "super", "switch", "this",
		"throw", "true", "try", "typeof", "var", "void", "while", "with", "yield",
	},
}

func supportedLanguages() []string {
	langs := make([]string, 0, len(reservedKeywordsByLanguage))
	for lang := range reservedKeywordsByLanguage {
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	return langs
}

// FieldNamesExcludeReservedNamesRule verifies that all field names don't use reserved keywords
// for configured programming languages or custom reserved names.
type FieldNamesExcludeReservedNamesRule struct {
	RuleWithSeverity
	languages       []string
	reservedNames   []string
	excludes        []string
	autoDisableType autodisable.PlacementType
}

// NewFieldNamesExcludeReservedNamesRule creates a new FieldNamesExcludeReservedNamesRule.
func NewFieldNamesExcludeReservedNamesRule(
	severity rule.Severity,
	languages []string,
	reservedNames []string,
	excludes []string,
	autoDisableType autodisable.PlacementType,
) FieldNamesExcludeReservedNamesRule {
	return FieldNamesExcludeReservedNamesRule{
		RuleWithSeverity: RuleWithSeverity{severity: severity},
		languages:        languages,
		reservedNames:    reservedNames,
		excludes:         excludes,
		autoDisableType:  autoDisableType,
	}
}

// ID returns the ID of this rule.
func (r FieldNamesExcludeReservedNamesRule) ID() string {
	return "FIELD_NAMES_EXCLUDE_RESERVED_NAMES"
}

// Purpose returns the purpose of this rule.
func (r FieldNamesExcludeReservedNamesRule) Purpose() string {
	return "Verifies that all field names don't use reserved keywords for configured programming languages."
}

// IsOfficial decides whether or not this rule belongs to the official guide.
func (r FieldNamesExcludeReservedNamesRule) IsOfficial() bool {
	return false
}

// Apply applies the rule to the proto.
func (r FieldNamesExcludeReservedNamesRule) Apply(proto *parser.Proto) ([]report.Failure, error) {
	resolvedLangs, err := r.resolveLanguages()
	if err != nil {
		return nil, err
	}

	keywordLangs := make(map[string][]string)
	for _, lang := range resolvedLangs {
		for _, kw := range reservedKeywordsByLanguage[lang] {
			keywordLangs[kw] = append(keywordLangs[kw], lang)
		}
	}

	customReserved := make(map[string]struct{}, len(r.reservedNames))
	for _, name := range r.reservedNames {
		if len(name) > 0 {
			customReserved[name] = struct{}{}
		}
	}

	excludes := make(map[string]struct{}, len(r.excludes))
	for _, name := range r.excludes {
		excludes[name] = struct{}{}
	}

	v := &fieldNamesExcludeReservedNamesVisitor{
		BaseAddVisitor: visitor.NewBaseAddVisitor(r.ID(), string(r.Severity())),
		keywordLangs:   keywordLangs,
		customReserved: customReserved,
		excludes:       excludes,
	}
	return visitor.RunVisitorAutoDisable(v, proto, r.ID(), r.autoDisableType)
}

func (r FieldNamesExcludeReservedNamesRule) resolveLanguages() ([]string, error) {
	if len(r.languages) == 0 {
		if len(r.reservedNames) > 0 {
			return nil, nil
		}
		return supportedLanguages(), nil
	}

	seen := make(map[string]struct{}, len(r.languages))
	resolved := make([]string, 0, len(r.languages))
	for _, raw := range r.languages {
		canonical, ok := languageAliases[strings.ToLower(strings.TrimSpace(raw))]
		if !ok {
			return nil, fmt.Errorf(
				"unsupported language %q for %s; supported languages: %s",
				raw,
				r.ID(),
				strings.Join(supportedLanguages(), ", "),
			)
		}
		if _, dup := seen[canonical]; dup {
			continue
		}
		seen[canonical] = struct{}{}
		resolved = append(resolved, canonical)
	}
	sort.Strings(resolved)
	return resolved, nil
}

type fieldNamesExcludeReservedNamesVisitor struct {
	*visitor.BaseAddVisitor
	keywordLangs   map[string][]string
	customReserved map[string]struct{}
	excludes       map[string]struct{}
}

func (v *fieldNamesExcludeReservedNamesVisitor) checkFieldName(pos meta.Position, name string) {
	if _, excluded := v.excludes[name]; excluded {
		return
	}
	if langs, ok := v.keywordLangs[name]; ok {
		v.AddFailuref(pos, "Field name %q is a reserved keyword in %s", name, strings.Join(langs, ", "))
		return
	}
	if _, ok := v.customReserved[name]; ok {
		v.AddFailuref(pos, "Field name %q is a reserved name", name)
	}
}

// VisitField checks the field.
func (v *fieldNamesExcludeReservedNamesVisitor) VisitField(field *parser.Field) bool {
	v.checkFieldName(field.Meta.Pos, field.FieldName)
	return false
}

// VisitMapField checks the map field.
func (v *fieldNamesExcludeReservedNamesVisitor) VisitMapField(field *parser.MapField) bool {
	v.checkFieldName(field.Meta.Pos, field.MapName)
	return false
}

// VisitOneofField checks the oneof field.
func (v *fieldNamesExcludeReservedNamesVisitor) VisitOneofField(field *parser.OneofField) bool {
	v.checkFieldName(field.Meta.Pos, field.FieldName)
	return false
}
