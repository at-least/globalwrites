package testseam

import (
	"testing"
	"time"
)

func TestYear(t *testing.T) {
	now = func() time.Time { return time.Time{} } // want `^write to package-level variable now \(declared at testseam.go:\d+\): assignment$`
	if Year() != 2 {
		t.Error(Year())
	}
}
