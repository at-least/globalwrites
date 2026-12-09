package declares // want package:"module example.com/main"

import "sync"

var (
	Count  = 1
	Steps  = []int{1}
	Origin struct{ X int }
	Mu     sync.Mutex
)
