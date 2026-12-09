package allowwithoutreason // want package:"module example.com/main"

// want +2 `^//globalwrites:allow needs a reason after it; until it has one, the writes stay reported$`
//
//globalwrites:allow
var level = 1

func Set() {
	level = 2 // want `^write to package-level variable level \(declared at allowwithoutreason.go:\d+\): assignment$`
}
