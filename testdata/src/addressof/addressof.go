package addressof

var count int

func Counter() *int {
	return &count // want `^write to package-level variable count \(declared at addressof.go:\d+\): address taken$`
}
