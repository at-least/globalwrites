// Package globalwrites defines an analyzer that reports every write to a package-level variable after its declaration.
package globalwrites

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports each write to a package-level variable, in the package that declares it or any other.
var Analyzer = &analysis.Analyzer{
	Name: "globalwrites",
	Doc: `report every write to a package-level variable

A package-level variable is fixed where it is declared and never written after.
Reported, in the declaring package or any other, tests and init included:
assignment (=, op=, ++, --, range), an element or field of the variable,
a write through the map, slice or pointer it holds, taking its address
(&x, &x.f, &x[i], slicing an array variable, a pointer-receiver method
called or taken as a value on it), and the builtins delete, clear and copy.
A declaration may carry "//globalwrites:allow <reason>" to let its writes through;
a write to a variable of another module is allowed by the same comment at the write.
Generated files are skipped.`,
	URL:       "https://github.com/newlix/globalwrites",
	Run:       run,
	FactTypes: []analysis.Fact{(*allowed)(nil), (*inModule)(nil)},
}

// inModule records the module a package belongs to, as its driver gave it, for the packages that import it: a
// package's path alone does not tell a module nested under another from the other.
type inModule struct{ Path string }

func (*inModule) AFact() {}

func (m *inModule) String() string { return "module " + m.Path }

func run(pass *analysis.Pass) (any, error) {
	if module := modulePath(pass); module != "" && !testMain(pass.Pkg) {
		pass.ExportPackageFact(&inModule{Path: module})
	}
	checkers := []*checker{}
	for _, file := range pass.Files {
		hand := !generated(pass.Fset, file)
		atWrite := exportAllows(pass, file, hand, newChecker(pass, nil, nil).writesForeign)
		if hand {
			checkers = append(checkers, newChecker(pass, file, atWrite))
		}
	}
	for _, c := range checkers {
		ast.Inspect(c.file, c.visit)
		c.reportUnusedAllows()
	}
	return nil, nil
}

// testMain reports whether pkg is the main package go test generates for a test binary, which no package imports.
func testMain(pkg *types.Package) bool {
	return pkg.Name() == "main" && strings.HasSuffix(pkg.Path(), ".test")
}

func newChecker(pass *analysis.Pass, file *ast.File, atWrite map[int][]*ast.Comment) *checker {
	return &checker{
		pass: pass, file: file, atWrite: atWrite,
		called: map[ast.Expr]bool{}, written: map[ast.Expr]bool{}, code: map[int]token.Pos{},
		used: map[*ast.Comment]bool{}, misplaced: map[*ast.Comment]*types.Var{},
	}
}

func modulePath(pass *analysis.Pass) string {
	if pass.Module == nil {
		return ""
	}
	return pass.Module.Path
}

// writesForeign reports whether an expression writes a variable of another module. It reports nothing: it tells a
// declaration's allow comment, which may stand for a write in the declaration's initializer, from one for the declared
// variable.
func (c *checker) writesForeign(e ast.Expr) bool {
	c.scanOnly = true
	ast.Inspect(e, c.visit)
	return c.foreignWritten
}

// generated reports whether a file's header marks it generated, unless it is a hand-written file cgo rewrote: that
// rewrite carries cgo's generated header and a //line directive back to the file it was written in.
func generated(fset *token.FileSet, file *ast.File) bool {
	return ast.IsGenerated(file) && fset.Position(file.Package).Filename == fset.PositionFor(file.Package, false).Filename
}

type checker struct {
	pass    *analysis.Pass
	file    *ast.File
	called  map[ast.Expr]bool // the function expression of each call seen
	written map[ast.Expr]bool // the parts of each expression already reported as written
	stack   []ast.Node        // the nodes enclosing the one visited
	code    map[int]token.Pos // by line, the first position of code seen on it

	atWrite   map[int][]*ast.Comment      // allow directives standing on no declaration, by line
	used      map[*ast.Comment]bool       // ... that allowed a write
	misplaced map[*ast.Comment]*types.Var // ... that stand at a write of a variable of this module

	scanOnly       bool // report nothing: only note whether a variable of another module is written
	foreignWritten bool
}

// op is a kind of write: its name alone, or its name, prep and the path's outermost step ("increment of a field").
type op struct {
	name, prep string
	note       string // said last, after the path
}

var (
	opAssign      = op{name: "assignment", prep: "to"}
	opRange       = op{name: "range assignment", prep: "to"}
	opIncrement   = op{name: "increment", prep: "of"}
	opDecrement   = op{name: "decrement", prep: "of"}
	opAddress     = op{name: "address taken", prep: "of"}
	opSlicing     = op{name: "slicing", prep: "of", note: ", which takes its address"}
	opDelete      = op{name: "builtin delete", prep: "from"}
	opClear       = op{name: "builtin clear", prep: "of"}
	opCopy        = op{name: "builtin copy", prep: "into"}
	builtinWrites = map[string]op{"delete": opDelete, "clear": opClear, "copy": opCopy}
)

// path is how a written expression reaches its variable.
type path struct {
	step    string // the outermost step: "", "a field", "an element" or "elements" (slicing)
	through string // the indirection nearest the variable: "", "map", "slice" or "pointer"
}

func (o op) describe(p path) string {
	s := o.name
	if p.step != "" {
		s += " " + o.prep + " " + p.step
	}
	if p.through != "" {
		s += " through the " + p.through + " it holds"
	}
	return s + o.note
}

func (c *checker) visit(n ast.Node) bool {
	if n == nil {
		c.stack = c.stack[:len(c.stack)-1]
		return true
	}
	c.stack = append(c.stack, n)
	switch n.(type) {
	case *ast.Comment, *ast.CommentGroup: // a doc comment is no code before the comment below it
	default:
		c.seeCode(n.Pos())
		c.seeCode(n.End() - 1)
	}
	switch n := n.(type) {
	case *ast.AssignStmt:
		if n.Tok == token.DEFINE {
			break
		}
		o := opAssign
		if n.Tok != token.ASSIGN {
			o = op{name: n.Tok.String() + " assignment", prep: "to"}
		}
		for _, lhs := range n.Lhs {
			c.write(lhs, o)
		}
	case *ast.IncDecStmt:
		o := opIncrement
		if n.Tok == token.DEC {
			o = opDecrement
		}
		c.write(n.X, o)
	case *ast.RangeStmt:
		if n.Tok != token.ASSIGN {
			break
		}
		for _, e := range []ast.Expr{n.Key, n.Value} {
			if e != nil {
				c.write(e, opRange)
			}
		}
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			c.write(n.X, opAddress)
		}
	case *ast.CallExpr:
		c.called[ast.Unparen(n.Fun)] = true
		if o, ok := c.builtinWrite(n); ok {
			c.writeElements(n.Args[0], o)
		}
	case *ast.SelectorExpr:
		c.method(n)
	case *ast.SliceExpr:
		c.slicing(n)
	}
	return true
}

func (c *checker) builtinWrite(call *ast.CallExpr) (op, bool) {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return op{}, false
	}
	b, ok := c.pass.TypesInfo.Uses[id].(*types.Builtin)
	if !ok {
		return op{}, false
	}
	o, ok := builtinWrites[b.Name()]
	return o, ok
}

// method reports a method with a pointer receiver called on, or taken as a value of, an addressable variable or a part of
// it: Go takes the receiver's address implicitly, as &x.
func (c *checker) method(sel *ast.SelectorExpr) {
	s := c.pass.TypesInfo.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal {
		return
	}
	fn, isFunc := s.Obj().(*types.Func)
	if !isFunc || !isPointer(fn.Signature().Recv().Type()) {
		return
	}
	// Follow the embedded fields from sel.X to the one whose method this is.
	t, through := s.Recv(), ""
	index := s.Index()
	for _, i := range index[:len(index)-1] {
		if ptr, isPtr := t.Underlying().(*types.Pointer); isPtr {
			through, t = "pointer", ptr.Elem()
		}
		st, isStruct := t.Underlying().(*types.Struct)
		if !isStruct {
			return
		}
		t = st.Field(i).Type()
	}
	if isPointer(t) {
		return // the receiver is a pointer the variable holds, passed as it is
	}
	v, p, ok := c.root(sel.X)
	if !ok {
		return
	}
	if p.through == "" {
		p.through = through
	}
	c.markWritten(sel.X)
	o := op{name: "call of pointer-receiver method " + sel.Sel.Name, prep: "on", note: ", which takes its address"}
	if !c.called[sel] {
		o = op{name: "method value " + sel.Sel.Name + " with a pointer receiver", prep: "of", note: ", which takes its address"}
	}
	c.report(sel.X, v, o, p)
}

// slicing reports an array variable, an array in its own storage or one it points to, sliced: the slice shares the
// array, as &x would.
func (c *checker) slicing(e *ast.SliceExpr) {
	if c.written[e] {
		return
	}
	through := ""
	switch t := c.pass.TypesInfo.TypeOf(e.X).Underlying().(type) {
	case *types.Array:
	case *types.Pointer:
		if _, ok := t.Elem().Underlying().(*types.Array); !ok {
			return
		}
		through = "pointer"
	default:
		return
	}
	if v, reach, ok := c.root(e.X); ok {
		if reach.through == "" {
			reach.through = through
		}
		c.report(e.X, v, opSlicing, reach)
	}
}

func (c *checker) write(e ast.Expr, o op) {
	if v, p, ok := c.root(e); ok {
		c.markWritten(e)
		c.report(e, v, o, p)
	}
}

// writeElements reports a builtin that writes the elements of the map or slice e.
func (c *checker) writeElements(e ast.Expr, o op) {
	v, reach, ok := c.root(e)
	if !ok {
		return
	}
	c.markWritten(e)
	if reach.through == "" {
		reach.through = c.holds(e)
	}
	c.report(e, v, o, reach)
}

func (c *checker) markWritten(e ast.Expr) {
	for x := e; x != nil; x = operand(x) {
		c.written[x] = true
	}
}

// operand is the expression an lvalue's outermost step is taken from, or nil.
func operand(e ast.Expr) ast.Expr {
	switch x := e.(type) {
	case *ast.ParenExpr:
		return x.X
	case *ast.SelectorExpr:
		return x.X
	case *ast.IndexExpr:
		return x.X
	case *ast.SliceExpr:
		return x.X
	case *ast.StarExpr:
		return x.X
	}
	return nil
}

// root returns the package-level variable an expression is a part of, reached by fields, indexes, slicing and
// dereferences, and how it is reached.
func (c *checker) root(e ast.Expr) (*types.Var, path, bool) {
	info := c.pass.TypesInfo
	var reach path
	outermost := true
	for {
		word, through := "", ""
		switch x := ast.Unparen(e).(type) {
		case *ast.Ident:
			v, ok := packageVar(info.Uses[x])
			return v, reach, ok
		case *ast.SelectorExpr:
			s := info.Selections[x]
			if s == nil { // a qualified identifier, pkg.X
				v, ok := packageVar(info.Uses[x.Sel])
				return v, reach, ok
			}
			if s.Kind() != types.FieldVal {
				return nil, path{}, false
			}
			word = "a field"
			if s.Indirect() {
				through = "pointer"
			}
			e = x.X
		case *ast.IndexExpr:
			word, through, e = "an element", c.holds(x.X), x.X
		case *ast.SliceExpr:
			word, through, e = "elements", c.holds(x.X), x.X
		case *ast.StarExpr:
			through, e = "pointer", x.X
		default:
			return nil, path{}, false
		}
		if outermost {
			reach.step, outermost = word, false
		}
		if through != "" {
			reach.through = through
		}
	}
}

// holds names what the elements of e are reached through: its map, slice or pointer, or nothing for an array, or for a
// slice of an array, whose elements are the array's own.
func (c *checker) holds(e ast.Expr) string {
	if s, ok := ast.Unparen(e).(*ast.SliceExpr); ok {
		if _, ok := c.pass.TypesInfo.TypeOf(s.X).Underlying().(*types.Array); ok {
			return ""
		}
	}
	switch c.pass.TypesInfo.TypeOf(e).Underlying().(type) {
	case *types.Map:
		return "map"
	case *types.Slice:
		return "slice"
	case *types.Pointer:
		return "pointer"
	}
	return ""
}

func isPointer(t types.Type) bool {
	_, ok := t.Underlying().(*types.Pointer)
	return ok
}

func packageVar(obj types.Object) (*types.Var, bool) {
	v, ok := obj.(*types.Var)
	if !ok || v.Pkg() == nil || v.IsField() || v.Pkg().Scope().Lookup(v.Name()) != v {
		return nil, false
	}
	return v, true
}

func (c *checker) report(at ast.Expr, v *types.Var, o op, reach path) {
	foreign := c.foreign(v)
	if c.scanOnly {
		c.foreignWritten = c.foreignWritten || foreign
		return
	}
	for _, d := range c.allowsAt(at.Pos()) {
		if foreign {
			c.used[d] = true
			return
		}
		c.misplaced[d] = v
	}
	if c.pass.ImportObjectFact(v, new(allowed)) {
		return
	}
	hint := ""
	if foreign {
		hint = "; it is declared outside this module: allow this write with " + directive +
			" <reason> on the line of the write or of its statement, or alone on the line above"
	}
	c.pass.Reportf(at.Pos(), "write to package-level variable %s%s: %s%s", c.name(v), c.declaredAt(v), o.describe(reach), hint)
}

func (c *checker) name(v *types.Var) string {
	if v.Pkg() == c.pass.Pkg {
		return v.Name()
	}
	return v.Pkg().Path() + "." + v.Name()
}

// foreign reports whether v is declared in another module than the package analysed, so that its declaration cannot
// carry an allow comment written by this module: the module its package recorded differs, or, where it recorded none
// (the standard library), its path is neither this module's path nor under it. With no module information for the
// package analysed (a GOPATH build), every package but the analysed one and its external test package counts as
// foreign.
func (c *checker) foreign(v *types.Var) bool {
	path := v.Pkg().Path()
	if path == strings.TrimSuffix(c.pass.Pkg.Path(), "_test") {
		return false
	}
	module := modulePath(c.pass)
	if module == "" {
		return true
	}
	if declaring := new(inModule); c.pass.ImportPackageFact(v.Pkg(), declaring) {
		return declaring.Path != module
	}
	return path != module && !strings.HasPrefix(path, module+"/")
}

// allowsAt returns the allow directives standing at a write: on the line of the write or of its statement, or alone on
// the line above either.
func (c *checker) allowsAt(pos token.Pos) []*ast.Comment {
	lines := []int{c.pass.Fset.Position(pos).Line}
	if stmt := c.statement(); stmt != nil {
		if line := c.pass.Fset.Position(stmt.Pos()).Line; line != lines[0] {
			lines = append(lines, line)
		}
	}
	var found []*ast.Comment
	for _, line := range lines {
		found = append(found, c.atWrite[line]...)
		for _, d := range c.atWrite[line-1] {
			if first, ok := c.code[line-1]; !ok || first > d.Pos() {
				found = append(found, d)
			}
		}
	}
	return found
}

// statement is the innermost statement, or package-level var spec, enclosing the node visited.
func (c *checker) statement() ast.Node {
	for _, n := range slices.Backward(c.stack) {
		switch n.(type) {
		case ast.Stmt, *ast.ValueSpec:
			return n
		}
	}
	return nil
}

func (c *checker) seeCode(pos token.Pos) {
	line := c.pass.Fset.Position(pos).Line
	if first, ok := c.code[line]; !ok || pos < first {
		c.code[line] = pos
	}
}

func (c *checker) reportUnusedAllows() {
	var all []*ast.Comment
	for _, ds := range c.atWrite {
		all = append(all, ds...)
	}
	slices.SortFunc(all, func(a, b *ast.Comment) int { return cmp.Compare(a.Pos(), b.Pos()) })
	for _, d := range all {
		switch v := c.misplaced[d]; {
		case c.used[d]:
		case v != nil:
			c.pass.Reportf(d.Pos(), "%s at a write allows only a variable declared outside this module; %s is this module's: put the comment on its declaration%s", directive, c.name(v), c.declaredAt(v))
		default:
			c.pass.Reportf(d.Pos(), "%s stands on no package-level var declaration and at no write of a variable declared outside this module", directive)
		}
	}
}

func (c *checker) declaredAt(v *types.Var) string {
	if pos := c.pass.Fset.Position(v.Pos()); pos.IsValid() {
		return fmt.Sprintf(" (declared at %s:%d)", filepath.Base(pos.Filename), pos.Line)
	}
	return ""
}
