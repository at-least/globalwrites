package cgofile

// int twice(int n) { return 2 * n; }
import "C"

var count int

func Twice() int {
	count++ // want `^write to package-level variable count \(declared at cgofile.go:\d+\): increment$`
	return int(C.twice(C.int(count)))
}
