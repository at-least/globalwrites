package addressthroughpointer // want package:"module example.com/main"

type config struct{ Name string }

var current = &config{}

func Name() *string {
	return &current.Name // want `^write to package-level variable current \(declared at addressthroughpointer.go:\d+\): address taken of a field through the pointer it holds$`
}
