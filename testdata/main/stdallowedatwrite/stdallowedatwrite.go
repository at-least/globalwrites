package stdallowedatwrite // want package:"module example.com/main"

import (
	"os"
	"syscall"
)

func Use() {
	//globalwrites:allow the documented way to hold off a fork
	syscall.ForkLock.RLock()
	syscall.ForkLock.RUnlock() //globalwrites:allow the documented way to hold off a fork
	os.Args = nil              // want `^write to package-level variable os.Args \(declared at proc.go:\d+\): assignment; it is declared outside this module: allow this write with //globalwrites:allow <reason> on the line of the write or of its statement, or alone on the line above$`
}
