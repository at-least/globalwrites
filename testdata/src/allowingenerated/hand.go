package allowingenerated

func Fill() {
	Table["a"] = 1
	Other = 2 // want `^write to package-level variable Other \(declared at generated.go:\d+\): assignment$`
}
