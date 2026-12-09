package pointerheld // want package:"module example.com/main"

import (
	"strings"
	"sync"
)

var (
	mu      = new(sync.Mutex)
	builder = &strings.Builder{}
)

func Use() string {
	mu.Lock()
	defer mu.Unlock()
	builder.WriteString("a")
	return builder.String()
}
