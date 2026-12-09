package decrement // want package:"module example.com/main"

var left = 3

func Use() {
	left-- // want `^write to package-level variable left \(declared at decrement.go:\d+\): decrement$`
}
