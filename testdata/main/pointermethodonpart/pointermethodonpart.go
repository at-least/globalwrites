package pointermethodonpart // want package:"module example.com/main"

import "sync"

type counter struct{ n int }

func (c *counter) Add() { c.n++ }

var (
	state    struct{ mu sync.Mutex }
	counters [2]counter
)

func Use() {
	state.mu.Lock()   // want `^write to package-level variable state \(declared at pointermethodonpart.go:\d+\): call of pointer-receiver method Lock on a field, which takes its address$`
	counters[1].Add() // want `^write to package-level variable counters \(declared at pointermethodonpart.go:\d+\): call of pointer-receiver method Add on an element, which takes its address$`
}
