package sliceelement // want package:"module example.com/main"

var steps = []int{1, 2}

func Change() {
	steps[0] = 9 // want `^write to package-level variable steps \(declared at sliceelement.go:\d+\): assignment to an element through the slice it holds$`
}
