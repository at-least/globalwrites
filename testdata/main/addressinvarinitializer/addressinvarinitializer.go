package addressinvarinitializer // want package:"module example.com/main"

var count = 1

var counter = &count // want `^write to package-level variable count \(declared at addressinvarinitializer.go:\d+\): address taken$`

func Counter() *int { return counter }
