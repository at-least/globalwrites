package allowcomment // want package:"module example.com/main"

//globalwrites:allow set once by main from its flags
var level = 1 // want level:"allowed: set once by main from its flags"

var (
	// cache keeps what was read.
	//globalwrites:allow a cache its callers cannot observe
	cache = map[string]int{} // want cache:"allowed: a cache its callers cannot observe"

	// want +1 mode:"allowed: switched by the tests"
	mode = 2 //globalwrites:allow switched by the tests

	other = 3
)

func Set() {
	level = 2
	cache["a"] = 1
	mode = 3
	other = 4 // want `^write to package-level variable other \(declared at allowcomment.go:\d+\): assignment$`
}
