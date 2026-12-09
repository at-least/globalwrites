package pointerdereference // want package:"module example.com/main"

var limit = new(int)

func Set() {
	*limit = 3 // want `^write to package-level variable limit \(declared at pointerdereference.go:\d+\): assignment through the pointer it holds$`
}
