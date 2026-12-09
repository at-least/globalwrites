package interfaceheld

import (
	"io"
	"strings"
)

var out io.Writer = &strings.Builder{}

func Say() {
	_, _ = out.Write([]byte("a"))
}
