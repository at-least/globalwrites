package builtinclear // want package:"module example.com/main"

var queue = []int{1}

func Reset() {
	clear(queue) // want `^write to package-level variable queue \(declared at builtinclear.go:\d+\): builtin clear through the slice it holds$`
}
