package writeininit // want package:"module example.com/main"

var names []string

func init() {
	names = []string{"a", "b"} // want `^write to package-level variable names \(declared at writeininit.go:\d+\): assignment$`
}

func Names() []string { return names }
