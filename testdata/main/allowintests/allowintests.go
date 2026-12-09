package allowintests // want package:"module example.com/main"

//globalwrites:allow replaced by the tests
var Clock = 1 // want Clock:"allowed: replaced by the tests"
