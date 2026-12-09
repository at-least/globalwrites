package pointermethodthroughpointer // want package:"module example.com/main"

import "sync"

type guarded struct {
	sync.Mutex
	n int
}

var (
	shared = &guarded{}
	state  = &struct{ mu sync.Mutex }{}
)

func Use() {
	shared.Lock()   // want `^write to package-level variable shared \(declared at pointermethodthroughpointer.go:\d+\): call of pointer-receiver method Lock through the pointer it holds, which takes its address$`
	state.mu.Lock() // want `^write to package-level variable state \(declared at pointermethodthroughpointer.go:\d+\): call of pointer-receiver method Lock on a field through the pointer it holds, which takes its address$`
}
