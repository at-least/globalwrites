package oncevalue // want package:"module example.com/main"

import "sync"

var table = sync.OnceValue(func() map[string]int {
	return map[string]int{"a": 1}
})

func A() int { return table()["a"] }
