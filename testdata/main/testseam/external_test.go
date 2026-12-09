package testseam_test // want package:"module example.com/main"

import (
	"testing"

	"example.com/main/testseam"
)

func TestExported(t *testing.T) {
	testseam.Exported = 5 // want `^write to package-level variable example.com/main/testseam.Exported \(declared at testseam.go:\d+\): assignment$`
	_ = testseam.Year()
}
