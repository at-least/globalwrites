package appendassignedback // want package:"module example.com/main"

var names = []string{"a"}

func Add(name string) {
	names = append(names, name) // want `^write to package-level variable names \(declared at appendassignedback.go:\d+\): assignment$`
}
