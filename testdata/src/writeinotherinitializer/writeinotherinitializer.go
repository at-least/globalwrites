package writeinotherinitializer

var count = 1

var ready = func() bool {
	count = 2 // want `^write to package-level variable count \(declared at writeinotherinitializer.go:\d+\): assignment$`
	return true
}()

func Ready() bool { return ready }
