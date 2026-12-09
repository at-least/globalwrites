package addressoffield // want package:"module example.com/main"

var origin struct{ X int }

func X() *int {
	return &origin.X // want `^write to package-level variable origin \(declared at addressoffield.go:\d+\): address taken of a field$`
}
