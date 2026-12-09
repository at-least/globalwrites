package addressofelement // want package:"module example.com/main"

var grid [3]int

func Cell(i int) *int {
	return &grid[i] // want `^write to package-level variable grid \(declared at addressofelement.go:\d+\): address taken of an element$`
}
