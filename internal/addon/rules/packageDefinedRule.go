package rules

import (
	"github.com/yoheimuta/go-protoparser/v4/parser"
	"github.com/yoheimuta/protolint/linter/report"
	"github.com/yoheimuta/protolint/linter/rule"
	"github.com/yoheimuta/protolint/linter/visitor"
)

// PackageDefinedRule verifies that a file declares a package.
type PackageDefinedRule struct {
	RuleWithSeverity
}

// NewPackageDefinedRule creates a new PackageDefinedRule.
func NewPackageDefinedRule(severity rule.Severity) PackageDefinedRule {
	return PackageDefinedRule{RuleWithSeverity: RuleWithSeverity{severity: severity}}
}

// ID returns the ID of this rule.
func (r PackageDefinedRule) ID() string { return "PACKAGE_DEFINED" }

// Purpose returns the purpose of this rule.
func (r PackageDefinedRule) Purpose() string { return "Verifies that a file declares a package." }

// IsOfficial decides whether or not this rule belongs to the official guide.
func (r PackageDefinedRule) IsOfficial() bool { return false }

// Apply applies the rule to the proto.
func (r PackageDefinedRule) Apply(proto *parser.Proto) ([]report.Failure, error) {
	v := &packageDefinedVisitor{BaseAddVisitor: visitor.NewBaseAddVisitor(r.ID(), string(r.Severity()))}
	return visitor.RunVisitor(v, proto, r.ID())
}

type packageDefinedVisitor struct {
	*visitor.BaseAddVisitor
	defined bool
}

func (v *packageDefinedVisitor) VisitPackage(*parser.Package) bool {
	v.defined = true
	return false
}

func (v *packageDefinedVisitor) Finally(proto *parser.Proto) error {
	if !v.defined {
		v.AddFailurefWithProtoMeta(proto.Meta, "File should declare a package.")
	}
	return nil
}
