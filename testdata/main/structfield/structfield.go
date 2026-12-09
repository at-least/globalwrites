package structfield // want package:"module example.com/main"

var origin struct{ X, Y int }

func Move() {
	origin.X = 4 // want `^write to package-level variable origin \(declared at structfield.go:\d+\): assignment to a field$`
}
