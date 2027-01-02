package lint

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yoheimuta/go-protoparser/v4/parser"
	"github.com/yoheimuta/protolint/linter/disablerule"
	"github.com/yoheimuta/protolint/linter/visitor"
)

func validateDirectives(p *parser.Proto, ruleIDs []string) error {
	v := &directiveValidator{ruleIDs: ruleIDs, filename: p.Meta.Filename}
	p.Accept(v)
	return v.err
}

type directiveValidator struct {
	visitor.BaseVisitor
	ruleIDs  []string
	filename string
	err      error
}

func (v *directiveValidator) VisitComment(c *parser.Comment) {
	if v.err != nil {
		return
	}
	for i, line := range c.Lines() {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "*"))
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case disablerule.PrefixDisable, disablerule.PrefixEnable,
			disablerule.PrefixDisableNext, disablerule.PrefixDisableThis:
			for _, id := range fields[1:] {
				// A trailing comment marker can introduce an explanation.
				if id == "//" || id == "*/" {
					break
				}
				if !slices.Contains(v.ruleIDs, id) {
					v.err = fmt.Errorf("%s:%d: unknown rule %q in %s directive",
						v.filename, c.Meta.Pos.Line+i, id, fields[0])
					return
				}
			}
		}
	}
}
