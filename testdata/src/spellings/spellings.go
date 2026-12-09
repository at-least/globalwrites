package spellings

import (
	"sync"

	. "declares"
)

var (
	count int
	mu    sync.Mutex
)

func Use() {
	(count) = 2 // want `^write to package-level variable count \(declared at spellings.go:\d+\): assignment$`
	(mu.Lock)() // want `^write to package-level variable mu \(declared at spellings.go:\d+\): call of pointer-receiver method Lock, which takes its address$`
	Count = 3   // want `^write to package-level variable declares.Count \(declared at declares.go:\d+\): assignment$`
}
