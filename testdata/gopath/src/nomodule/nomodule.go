package nomodule

import "nomodule/decl"

var own = 1

func Use() {
	decl.Level = 2 // want `^write to package-level variable nomodule/decl.Level \(declared at decl.go:\d+\): assignment; it is declared outside this module: allow this write with //globalwrites:allow <reason> on the line of the write or of its statement, or alone on the line above$`
	decl.Other = 2 //globalwrites:allow set once by the program
	own = 2        // want `^write to package-level variable own \(declared at nomodule.go:\d+\): assignment$`
}

var Exported = 1
