package bareallowatwrite // want package:"module example.com/main"

import "os"

func Use() {
	// want +1 `^//globalwrites:allow needs a reason after it; until it has one, the writes stay reported$`
	//globalwrites:allow
	os.Args = nil // want `^write to package-level variable os.Args \(declared at proc.go:\d+\): assignment; it is declared outside this module: allow this write with //globalwrites:allow <reason> on the line of the write or of its statement, or alone on the line above$`
}
