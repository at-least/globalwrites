package stdwrite // want package:"module example.com/main"

import (
	"os"
	"syscall"
)

func Use() {
	os.Args = []string{"x"}    // want `^write to package-level variable os.Args \(declared at proc.go:\d+\): assignment; it is declared outside this module: allow this write with //globalwrites:allow <reason> on the line of the write or of its statement, or alone on the line above$`
	syscall.ForkLock.RLock()   // want `^write to package-level variable syscall.ForkLock \(declared at \w+\.go:\d+\): call of pointer-receiver method RLock, which takes its address; it is declared outside this module: allow this write with //globalwrites:allow <reason> on the line of the write or of its statement, or alone on the line above$`
	syscall.ForkLock.RUnlock() // want `call of pointer-receiver method RUnlock`
}
