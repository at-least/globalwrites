package syncvalues // want package:"module example.com/main"

import (
	"sync"
	"sync/atomic"
)

var (
	mu    sync.Mutex
	calls atomic.Int64
	once  sync.Once
)

func Call() {
	mu.Lock()     // want `^write to package-level variable mu \(declared at syncvalues.go:\d+\): call of pointer-receiver method Lock, which takes its address$`
	mu.Unlock()   // want `^write to package-level variable mu \(declared at syncvalues.go:\d+\): call of pointer-receiver method Unlock, which takes its address$`
	calls.Add(1)  // want `^write to package-level variable calls \(declared at syncvalues.go:\d+\): call of pointer-receiver method Add, which takes its address$`
	once.Do(Call) // want `^write to package-level variable once \(declared at syncvalues.go:\d+\): call of pointer-receiver method Do, which takes its address$`
}
