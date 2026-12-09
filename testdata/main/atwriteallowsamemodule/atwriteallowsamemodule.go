package atwriteallowsamemodule // want package:"module example.com/main"

import "example.com/main/declares"

var count = 1

//globalwrites:allow set by the tests
var allowed = 1 // want allowed:"allowed: set by the tests"

func Use() {
	// want +1 `^//globalwrites:allow at a write allows only a variable declared outside this module; allowed is this module's: put the comment on its declaration \(declared at atwriteallowsamemodule.go:\d+\)$`
	allowed = 2 //globalwrites:allow said twice
	// want +1 `^//globalwrites:allow at a write allows only a variable declared outside this module; count is this module's: put the comment on its declaration \(declared at atwriteallowsamemodule.go:5\)$`
	//globalwrites:allow set by the tests
	count = 2          // want `^write to package-level variable count \(declared at atwriteallowsamemodule.go:\d+\): assignment$`
	declares.Count = 3 //globalwrites:allow set by the tests // want `^write to package-level variable example.com/main/declares.Count \(declared at declares.go:\d+\): assignment$` `^//globalwrites:allow at a write allows only a variable declared outside this module; example.com/main/declares.Count is this module's`
}
