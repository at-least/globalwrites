package pointermethodcall // want package:"module example.com/main"

type counter struct{ n int }

func (c *counter) Add() { c.n++ }

var visits counter

func Visit() {
	visits.Add() // want `^write to package-level variable visits \(declared at pointermethodcall.go:\d+\): call of pointer-receiver method Add, which takes its address$`
}
