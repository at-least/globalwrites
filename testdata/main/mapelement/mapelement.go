package mapelement // want package:"module example.com/main"

var prices = map[string]int{"tea": 3}

func Raise() {
	prices["tea"] = 4 // want `^write to package-level variable prices \(declared at mapelement.go:\d+\): assignment to an element through the map it holds$`
}
