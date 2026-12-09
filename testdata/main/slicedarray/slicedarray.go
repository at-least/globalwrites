package slicedarray // want package:"module example.com/main"

type counter struct{ n int }

func (c *counter) Add() { c.n++ }

var (
	grid     [3]int
	counters [2]counter
)

func Use() {
	grid[:][0] = 1       // want `^write to package-level variable grid \(declared at slicedarray.go:\d+\): assignment to an element$`
	counters[:][1].Add() // want `^write to package-level variable counters \(declared at slicedarray.go:\d+\): call of pointer-receiver method Add on an element, which takes its address$`
}
