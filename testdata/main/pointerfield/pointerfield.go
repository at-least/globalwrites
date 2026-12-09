package pointerfield // want package:"module example.com/main"

type config struct{ Name string }

var current = &config{}

func Rename() {
	current.Name = "b" // want `^write to package-level variable current \(declared at pointerfield.go:\d+\): assignment to a field through the pointer it holds$`
}
