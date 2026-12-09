package testseam_test

import (
	"testing"

	"testseam"
)

func TestExported(t *testing.T) {
	testseam.Exported = 5 // want `^write to package-level variable testseam.Exported \(declared at testseam.go:\d+\): assignment$`
	_ = testseam.Year()
}
