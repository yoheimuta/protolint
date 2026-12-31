package rules

import (
	"sort"
	"strings"
	"unicode"

	"github.com/yoheimuta/go-protoparser/v4/parser"
	"github.com/yoheimuta/go-protoparser/v4/parser/meta"

	"github.com/yoheimuta/protolint/linter/report"
	"github.com/yoheimuta/protolint/linter/rule"
	"github.com/yoheimuta/protolint/linter/visitor"
)

// NoSpaceBeforeSemicolonRule verifies that there is no whitespace before the semicolon that ends an element.
// A semicolon placed on a line of its own is out of scope, because the whitespace before it is indentation.
type NoSpaceBeforeSemicolonRule struct {
	RuleWithSeverity
	fixMode bool
}

// NewNoSpaceBeforeSemicolonRule creates a new NoSpaceBeforeSemicolonRule.
func NewNoSpaceBeforeSemicolonRule(
	severity rule.Severity,
	fixMode bool,
) NoSpaceBeforeSemicolonRule {
	return NoSpaceBeforeSemicolonRule{
		RuleWithSeverity: RuleWithSeverity{severity: severity},
		fixMode:          fixMode,
	}
}

// ID returns the ID of this rule.
func (r NoSpaceBeforeSemicolonRule) ID() string {
	return "NO_SPACE_BEFORE_SEMICOLON"
}

// Purpose returns the purpose of this rule.
func (r NoSpaceBeforeSemicolonRule) Purpose() string {
	return "Verifies that there is no whitespace before semicolons."
}

// IsOfficial decides whether or not this rule belongs to the official guide.
func (r NoSpaceBeforeSemicolonRule) IsOfficial() bool {
	return false
}

// Apply applies the rule to the proto.
func (r NoSpaceBeforeSemicolonRule) Apply(proto *parser.Proto) ([]report.Failure, error) {
	// The source lines are necessary to see the whitespace even when fixMode is false.
	// The file is written only when the content is changed.
	base, err := visitor.NewBaseFixableVisitor(r.ID(), true, proto, string(r.Severity()))
	if err != nil {
		return nil, err
	}

	v := &noSpaceBeforeSemicolonVisitor{
		BaseFixableVisitor: base,
		fixMode:            r.fixMode,
		lines:              base.Fixer.Lines(),
		fixes:              make(map[int][]int),
	}
	return visitor.RunVisitor(v, proto, r.ID())
}

type noSpaceBeforeSemicolonVisitor struct {
	*visitor.BaseFixableVisitor
	fixMode bool
	lines   []string
	// fixes maps a 0-based line index to the columns of the semicolons to fix.
	fixes map[int][]int
}

// Finally removes the whitespace found while visiting.
func (v *noSpaceBeforeSemicolonVisitor) Finally(proto *parser.Proto) error {
	if v.fixMode {
		v.Fixer.ReplaceAll(func(lines []string) []string {
			for i, columns := range v.fixes {
				// Go from right to left to keep the remaining columns valid.
				sort.Sort(sort.Reverse(sort.IntSlice(columns)))
				for _, column := range columns {
					before, after := splitAtColumn(lines[i], column)
					lines[i] = strings.TrimRightFunc(before, unicode.IsSpace) + after
				}
			}
			return lines
		})
	}
	return v.BaseFixableVisitor.Finally(proto)
}

// VisitSyntax checks the syntax.
func (v *noSpaceBeforeSemicolonVisitor) VisitSyntax(s *parser.Syntax) bool {
	v.check(s.Meta.LastPos)
	return true
}

// VisitEdition checks the edition.
func (v *noSpaceBeforeSemicolonVisitor) VisitEdition(e *parser.Edition) bool {
	v.check(e.Meta.LastPos)
	return true
}

// VisitImport checks the import.
func (v *noSpaceBeforeSemicolonVisitor) VisitImport(i *parser.Import) bool {
	v.check(i.Meta.LastPos)
	return true
}

// VisitPackage checks the package.
func (v *noSpaceBeforeSemicolonVisitor) VisitPackage(p *parser.Package) bool {
	v.check(p.Meta.LastPos)
	return true
}

// VisitOption checks the option.
func (v *noSpaceBeforeSemicolonVisitor) VisitOption(o *parser.Option) bool {
	v.check(o.Meta.LastPos)
	return true
}

// VisitMessage checks the message.
func (v *noSpaceBeforeSemicolonVisitor) VisitMessage(m *parser.Message) bool {
	v.check(m.Meta.LastPos)
	return true
}

// VisitField checks the field.
func (v *noSpaceBeforeSemicolonVisitor) VisitField(f *parser.Field) bool {
	v.check(f.Meta.LastPos)
	return true
}

// VisitMapField checks the map field.
func (v *noSpaceBeforeSemicolonVisitor) VisitMapField(m *parser.MapField) bool {
	v.check(m.Meta.LastPos)
	return true
}

// VisitGroupField checks the group field.
func (v *noSpaceBeforeSemicolonVisitor) VisitGroupField(f *parser.GroupField) bool {
	v.check(f.Meta.LastPos)
	return true
}

// VisitOneof checks the oneof.
func (v *noSpaceBeforeSemicolonVisitor) VisitOneof(o *parser.Oneof) bool {
	v.check(o.Meta.LastPos)
	return true
}

// VisitOneofField checks the oneof field.
func (v *noSpaceBeforeSemicolonVisitor) VisitOneofField(f *parser.OneofField) bool {
	v.check(f.Meta.LastPos)
	return true
}

// VisitReserved checks the reserved.
func (v *noSpaceBeforeSemicolonVisitor) VisitReserved(r *parser.Reserved) bool {
	v.check(r.Meta.LastPos)
	return true
}

// VisitExtensions checks the extensions.
func (v *noSpaceBeforeSemicolonVisitor) VisitExtensions(e *parser.Extensions) bool {
	v.check(e.Meta.LastPos)
	return true
}

// VisitExtend checks the extend.
func (v *noSpaceBeforeSemicolonVisitor) VisitExtend(e *parser.Extend) bool {
	v.check(e.Meta.LastPos)
	return true
}

// VisitEnum checks the enum.
func (v *noSpaceBeforeSemicolonVisitor) VisitEnum(e *parser.Enum) bool {
	v.check(e.Meta.LastPos)
	return true
}

// VisitEnumField checks the enum field.
func (v *noSpaceBeforeSemicolonVisitor) VisitEnumField(f *parser.EnumField) bool {
	v.check(f.Meta.LastPos)
	return true
}

// VisitService checks the service.
func (v *noSpaceBeforeSemicolonVisitor) VisitService(s *parser.Service) bool {
	v.check(s.Meta.LastPos)
	return true
}

// VisitRPC checks the rpc and its options, which the parser does not visit by itself.
func (v *noSpaceBeforeSemicolonVisitor) VisitRPC(r *parser.RPC) bool {
	for _, option := range r.Options {
		v.check(option.Meta.LastPos)
	}
	v.check(r.Meta.LastPos)
	return true
}

// check adds a failure when whitespace precedes the semicolon at pos.
// pos is the last position of an element, which is a right curly when a block has no trailing semicolon.
func (v *noSpaceBeforeSemicolonVisitor) check(pos meta.Position) {
	before, after := splitAtColumn(v.lines[pos.Line-1], pos.Column)
	if !strings.HasPrefix(after, ";") {
		return
	}

	trimmed := strings.TrimRightFunc(before, unicode.IsSpace)
	if trimmed == before || trimmed == "" {
		return
	}

	v.AddFailuref(pos, "Found whitespace before the semicolon. It should be removed.")
	v.fixes[pos.Line-1] = append(v.fixes[pos.Line-1], pos.Column)
}

// splitAtColumn splits line just before the 1-based column, which counts runes.
func splitAtColumn(line string, column int) (before, after string) {
	offset := byteOffset(line, column)
	return line[:offset], line[offset:]
}
