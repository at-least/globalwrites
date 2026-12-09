package arrayelement // want package:"module example.com/main"

var grid [3]int

func Mark(i int) {
	grid[i] = 1 // want `^write to package-level variable grid \(declared at arrayelement.go:\d+\): assignment to an element$`
}
