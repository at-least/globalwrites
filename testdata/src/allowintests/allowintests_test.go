package allowintests

import "testing"

//globalwrites:allow a counter of this test file alone
var runs int // want runs:"allowed: a counter of this test file alone"

func TestRuns(t *testing.T) {
	runs++
	Clock = 2
}
