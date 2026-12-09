package nestedmodule // want package:"module example.com/main"

import "example.com/main/nested"

func Use() {
	nested.Level = 2 // want `^write to package-level variable example.com/main/nested.Level \(declared at nested.go:\d+\): assignment; it is declared outside this module: allow this write with //globalwrites:allow <reason> on the line of the write or of its statement, or alone on the line above$`
	nested.Other = 2 //globalwrites:allow the nested module documents setting it before use
}
