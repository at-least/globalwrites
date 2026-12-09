package initializerallowatwrite // want package:"module example.com/main"

import "os"

func take(p *[]string) *[]string { return p }

var args = &os.Args //globalwrites:allow the flags read the program's arguments through it

//globalwrites:allow the flags read the program's arguments through it
var also = take(&os.Args)

var _ = take(&os.Args) //globalwrites:allow taken once for the flags

var later = take(
	//globalwrites:allow taken once for the flags
	&os.Args)

// want +2 `^//globalwrites:allow stands on no package-level var declaration and at no write of a variable declared outside this module$`
//
//globalwrites:allow a blank name is never written
var _ = 1

func Reset() {
	args = nil // want `^write to package-level variable args \(declared at initializerallowatwrite.go:\d+\): assignment$`
	also = nil // want `^write to package-level variable also \(declared at initializerallowatwrite.go:\d+\): assignment$`
	_ = later
}
