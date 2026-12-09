package appendassignedback

var names = []string{"a"}

func Add(name string) {
	names = append(names, name) // want `^write to package-level variable names \(declared at appendassignedback.go:\d+\): assignment$`
}
