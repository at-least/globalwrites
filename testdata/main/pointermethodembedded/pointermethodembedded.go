package pointermethodembedded // want package:"module example.com/main"

import "sync"

var guarded struct {
	sync.Mutex
	n int
}

func Use() {
	guarded.Lock() // want `^write to package-level variable guarded \(declared at pointermethodembedded.go:\d+\): call of pointer-receiver method Lock, which takes its address$`
}
