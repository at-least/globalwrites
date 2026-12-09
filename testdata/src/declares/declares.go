package declares

import "sync"

var (
	Count  = 1
	Steps  = []int{1}
	Origin struct{ X int }
	Mu     sync.Mutex
)
