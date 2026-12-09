package globalwrites

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const directive = "//globalwrites:allow"

// allowed marks a package-level variable whose declaration carries the directive with a reason. It is a fact, so a
// write from another package, which sees no comment of the declaring one, is let through too.
type allowed struct{ Reason string }

func (*allowed) AFact() {}

func (a *allowed) String() string { return "allowed: " + a.Reason }

// exportAllows exports an allowed fact for each variable whose declaration carries the directive with a reason, and
// reports a directive with no reason or on no single package-level variable declaration, in a file whose diagnostics
// are reported (not a generated one, which a person does not edit).
func exportAllows(pass *analysis.Pass, file *ast.File, report bool) {
	placed := map[*ast.Comment]bool{}
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			groups := []*ast.CommentGroup{vs.Doc, vs.Comment}
			if !gd.Lparen.IsValid() { // var x = v: its doc comment is the declaration's
				groups = append(groups, gd.Doc)
			}
			for _, c := range directives(groups) {
				placed[c] = true
				reason := strings.TrimSpace(strings.TrimPrefix(c.Text, directive))
				if reason == "" {
					if report {
						pass.Reportf(c.Pos(), "%s needs a reason after it; until it has one, the writes stay reported", directive)
					}
					continue
				}
				for _, name := range vs.Names {
					if v, ok := pass.TypesInfo.Defs[name].(*types.Var); ok && name.Name != "_" {
						pass.ExportObjectFact(v, &allowed{Reason: reason})
					}
				}
			}
		}
	}
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			if report && isDirective(c) && !placed[c] {
				pass.Reportf(c.Pos(), "%s stands on no package-level var declaration: put it on the declaration of the variable it allows", directive)
			}
		}
	}
}

func directives(groups []*ast.CommentGroup) []*ast.Comment {
	var found []*ast.Comment
	for _, cg := range groups {
		if cg == nil {
			continue
		}
		for _, c := range cg.List {
			if isDirective(c) {
				found = append(found, c)
			}
		}
	}
	return found
}

func isDirective(c *ast.Comment) bool {
	rest, ok := strings.CutPrefix(c.Text, directive)
	return ok && (rest == "" || rest[0] == ' ' || rest[0] == '\t')
}
