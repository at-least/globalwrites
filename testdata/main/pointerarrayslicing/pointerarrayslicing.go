package pointerarrayslicing // want package:"module example.com/main"

var cells = &[3]int{}

func Cells() []int {
	return cells[:] // want `^write to package-level variable cells \(declared at pointerarrayslicing.go:\d+\): slicing through the pointer it holds, which takes its address$`
}
