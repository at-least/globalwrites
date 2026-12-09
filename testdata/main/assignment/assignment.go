package assignment // want package:"module example.com/main"

var count = 1

func Set() {
	count = 2 // want `^write to package-level variable count \(declared at assignment.go:3\): assignment$`
}
