package allowmisplaced // want package:"module example.com/main"

// want +2 `^//globalwrites:allow stands on no package-level var declaration and at no write of a variable declared outside this module$`
//
//globalwrites:allow covers the group
var (
	first  = 1
	second = 2
)

// want +2 `stands on no package-level var declaration`
//
//globalwrites:allow a constant is never written
const limit = 3

func Set() int {
	// want +1 `stands on no package-level var declaration`
	//globalwrites:allow a local variable is no global
	var local = 1
	local++
	first = 2  // want `^write to package-level variable first \(declared at allowmisplaced.go:\d+\): assignment$`
	second = 3 // want `^write to package-level variable second \(declared at allowmisplaced.go:\d+\): assignment$`
	return local + limit
}
