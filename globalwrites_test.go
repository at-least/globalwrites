package globalwrites_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/newlix/globalwrites"
)

// mainModule is the module the tests analyse; it requires testdata/dep, a module of its own, by a replace directive.
// Each of its packages holds one behaviour, named by the package; its "// want" comments are the diagnostics and facts
// it must give, and a package with none must give none.
const mainModule = "testdata/main"

func TestReportsEachKindOfWrite(t *testing.T) {
	for _, pkg := range []string{
		"assignment",
		"compoundassignment",
		"increment",
		"decrement",
		"rangeassignment",
		"appendassignedback",
		"arrayelement",
		"structfield",
		"mapelement",
		"sliceelement",
		"fieldofsliceelement",
		"pointerdereference",
		"pointerfield",
		"addressof",
		"addressoffield",
		"addressofelement",
		"addressthroughpointer",
		"pointermethodcall",
		"syncvalues",
		"pointermethodonpart",
		"pointermethodembedded",
		"pointermethodvalue",
		"arrayslicing",
		"pointerarrayslicing",
		"slicedarray",
		"pointermethodthroughpointer",
		"builtindelete",
		"builtinclear",
		"builtincopy",
	} {
		t.Run(pkg, func(t *testing.T) {
			analysistest.Run(t, mainModule, globalwrites.Analyzer, "./"+pkg)
		})
	}
}

func TestReportsWritesWhereverTheyAre(t *testing.T) {
	for _, pkg := range []string{
		"otherpackage",            // a variable of another package
		"testseam",                // a test file, of the package and of its external test package
		"writeininit",             // init
		"addressinvarinitializer", // another variable's initializer
		"writeinotherinitializer", // a function literal in another variable's initializer
		"flagregistration",        // a flag registered by the variable's address
		"generatedfile",           // a hand-written file, to a variable a generated file declares
		"spellings",               // parentheses and a dot import
		"cgofile",                 // a hand-written file that imports "C", which cgo rewrites under a generated header
	} {
		t.Run(pkg, func(t *testing.T) {
			analysistest.Run(t, mainModule, globalwrites.Analyzer, "./"+pkg)
		})
	}
}

func TestAllowComment(t *testing.T) {
	for _, pkg := range []string{
		"allowcomment",       // a reason on the declaration lets its writes through
		"allowotherpackage",  // ... from another package too
		"allowintests",       // ... from the package's tests and its external test package, and on a test file's own variable
		"allowingenerated",   // an allow in a generated file holds, and a bare one there is not reported
		"allowwithoutreason", // a bare allow is reported and allows nothing
		"allowmisplaced",     // an allow on a group, a const or a local is reported and allows nothing
	} {
		t.Run(pkg, func(t *testing.T) {
			analysistest.Run(t, mainModule, globalwrites.Analyzer, "./"+pkg)
		})
	}
}

func TestReportsNothingThatIsNoWrite(t *testing.T) {
	for _, pkg := range []string{
		"reads",                // reads, ranges and copies of a variable
		"shadowinglocal",       // a local or parameter named like the variable
		"fieldnamedlikeglobal", // a field named like the variable
		"valuereceiver",        // a value-receiver method called or taken as a value
		"constant",             // a const
		"blankidentifier",      // the blank identifier
		"oncevalue",            // a sync.OnceValue func, called
		"embedded",             // a //go:embed variable, read
		"flagvalue",            // the pointer flag.Int returns, read
		"channel",              // a send, receive and close on a channel the variable holds
	} {
		t.Run(pkg, func(t *testing.T) {
			analysistest.Run(t, mainModule, globalwrites.Analyzer, "./"+pkg)
		})
	}
}

// Writes the analyzer does not see, each named in the README's "What it cannot see": the pointer, interface, map or slice
// the variable holds is passed on as a value, and what writes through it is out of the analyzer's sight.
func TestDoesNotSeeItsLimits(t *testing.T) {
	for _, pkg := range []string{
		"pointerheld",       // a pointer-receiver method called on a pointer the variable holds
		"embeddedpointer",   // ... promoted through an embedded pointer
		"interfaceheld",     // a method called through an interface the variable holds
		"aliasedwrite",      // a map passed to a writer, and written through a copy of it
		"appendintobacking", // append into the backing array of a slice the variable holds
	} {
		t.Run(pkg, func(t *testing.T) {
			analysistest.Run(t, mainModule, globalwrites.Analyzer, "./"+pkg)
		})
	}
}

// A variable declared in another module, the standard library's or a dependency's, cannot carry the allow comment, so
// its write is allowed at the write.
func TestAllowAtTheWrite(t *testing.T) {
	for _, pkg := range []string{
		"stdwrite",                // a standard library variable written: reported, saying where the allow goes
		"stdallowedatwrite",       // an allow with a reason on the write's line or the line above lets it through
		"bareallowatwrite",        // a bare allow at the write is reported and allows nothing
		"atwriteallowsamemodule",  // an allow at a write of this module's variable is reported and allows nothing
		"dependencywrite",         // a dependency module's variable written: reported, and allowed at the write
		"nestedmodule",            // a module nested under this one's path is another module
		"initializerallowatwrite", // an allow on a declaration whose initializer writes another module's variable allows that write
	} {
		t.Run(pkg, func(t *testing.T) {
			analysistest.Run(t, mainModule, globalwrites.Analyzer, "./"+pkg)
		})
	}
}

// With no module information (a GOPATH build, or a driver that gives none), only the package's own variables count as
// editable: a write to another package's variable says where the allow goes and is allowed at the write.
func TestAllowAtTheWriteWithNoModule(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "gopath"), globalwrites.Analyzer, "nomodule")
}
