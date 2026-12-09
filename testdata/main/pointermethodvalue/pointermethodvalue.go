package pointermethodvalue // want package:"module example.com/main"

type counter struct{ n int }

func (c *counter) Add() { c.n++ }

var visits counter

func Adder() func() {
	return visits.Add // want `^write to package-level variable visits \(declared at pointermethodvalue.go:\d+\): method value Add with a pointer receiver, which takes its address$`
}
