package interfaceheld // want package:"module example.com/main"

import (
	"io"
	"strings"
)

var out io.Writer = &strings.Builder{}

func Say() {
	_, _ = out.Write([]byte("a"))
}
