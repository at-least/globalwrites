package generatedfile // want package:"module example.com/main"

func Fill() {
	fill()
	generatedTable["b"] = 2 // want `^write to package-level variable generatedTable \(declared at generated.go:\d+\): assignment to an element through the map it holds$`
}
