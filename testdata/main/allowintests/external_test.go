package allowintests_test // want package:"module example.com/main"

import (
	"testing"

	"example.com/main/allowintests"
)

func TestClock(t *testing.T) {
	allowintests.Clock = 3
}
