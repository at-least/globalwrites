package blankidentifier // want package:"module example.com/main"

import "io"

type writer struct{}

func (writer) Write(p []byte) (int, error) { return len(p), nil }

var _ io.Writer = writer{}

var count = 1

func Discard() {
	_ = count
	_, _ = count, count
}
