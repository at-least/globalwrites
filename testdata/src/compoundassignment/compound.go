package compoundassignment

var total = 1

func Add(n int) {
	total += n // want `^write to package-level variable total \(declared at compound.go:\d+\): \+= assignment$`
}
