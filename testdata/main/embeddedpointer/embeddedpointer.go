package embeddedpointer // want package:"module example.com/main"

import "sync"

var guarded = struct {
	*sync.Mutex
	n int
}{Mutex: new(sync.Mutex)}

func Use() int {
	guarded.Lock()
	defer guarded.Unlock()
	return guarded.n
}
