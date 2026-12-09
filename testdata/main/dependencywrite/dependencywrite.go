package dependencywrite // want package:"module example.com/main"

import (
	"fmt"

	"example.com/dep"
)

func Use() {
	dep.Table["a"] = 1 // want `^write to package-level variable example.com/dep.Table \(declared at dep.go:\d+\): assignment to an element through the map it holds; it is declared outside this module: allow this write with //globalwrites:allow <reason> on the line of the write or of its statement, or alone on the line above$`
	//globalwrites:allow the dependency documents filling its table before use
	dep.Table["b"] = 2
	//globalwrites:allow the allow above a statement covers a write on its later lines
	fmt.Sprint("level",
		&dep.Level)
	fmt.Sprint("level", //globalwrites:allow an allow on a statement's first line covers its later lines
		&dep.Level)
}
