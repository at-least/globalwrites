package fieldofsliceelement // want package:"module example.com/main"

type item struct{ Done bool }

var todo = []item{{}}

func Finish() {
	todo[0].Done = true // want `^write to package-level variable todo \(declared at fieldofsliceelement.go:\d+\): assignment to a field through the slice it holds$`
}
