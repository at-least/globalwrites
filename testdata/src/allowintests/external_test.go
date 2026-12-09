package allowintests_test

import (
	"testing"

	"allowintests"
)

func TestClock(t *testing.T) {
	allowintests.Clock = 3
}
