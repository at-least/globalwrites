package globalwrites

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const directive = "//globalwrites:allow"

// allowed marks a package-level variable whose declaration carries the directive with a reason. It is a fact, so a
// write from another package, which sees no comment of the declaring one, is let through too.
type allowed struct{ Reason string }

func (*allowed) AFact() {}

func (a *allowed) String() string { return "allowed: " + a.Reason }

// exportAllows exports an allowed fact for each variable whose declaration carries the directive with a reason. A
// directive on a declaration whose initializer writes a variable of another module (writesForeign) stands for that
// write instead, and one on a declaration of blank names alone for nothing. It returns, by line, every directive with a
// reason that allows no declared variable: the checker takes them as allows at a write. A directive with no reason is
// reported wherever it stands, in a file whose diagnostics are reported (not a generated one, which a person does not
// edit), and allows nothing.
func exportAllows(pass *analysis.Pass, file *ast.File, report bool, writesForeign func(ast.Expr) bool) map[int][]*ast.Comment {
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
			found := directives(groups)
			if len(found) == 0 || slices.ContainsFunc(vs.Values, writesForeign) {
				continue
			}
			for _, c := range found {
				reason := reasonOf(c)
				for _, name := range vs.Names {
					if v, ok := pass.TypesInfo.Defs[name].(*types.Var); ok && name.Name != "_" && reason != "" {
						pass.ExportObjectFact(v, &allowed{Reason: reason})
						placed[c] = true
					}
				}
			}
		}
	}
	atWrite := map[int][]*ast.Comment{}
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			switch {
			case !isDirective(c):
			case reasonOf(c) == "":
				if report {
					pass.Reportf(c.Pos(), "%s needs a reason after it; until it has one, the writes stay reported", directive)
				}
			case !placed[c]:
				line := pass.Fset.Position(c.Pos()).Line
				atWrite[line] = append(atWrite[line], c)
			}
		}
	}
	return atWrite
}

func reasonOf(c *ast.Comment) string {
	return strings.TrimSpace(strings.TrimPrefix(c.Text, directive))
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
