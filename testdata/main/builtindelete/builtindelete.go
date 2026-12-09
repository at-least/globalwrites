package builtindelete // want package:"module example.com/main"

var seen = map[string]bool{}

func Forget(k string) {
	delete(seen, k) // want `^write to package-level variable seen \(declared at builtindelete.go:\d+\): builtin delete through the map it holds$`
}
