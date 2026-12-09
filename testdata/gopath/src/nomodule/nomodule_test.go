package nomodule_test

import (
	"testing"

	"nomodule"
)

func TestExported(t *testing.T) {
	nomodule.Exported = 2 // want `^write to package-level variable nomodule.Exported \(declared at nomodule.go:\d+\): assignment$`
}
