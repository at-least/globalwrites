package builtincopy // want package:"module example.com/main"

var (
	recent = make([]int, 2)
	header [4]byte
)

func Keep(v []int, h []byte) {
	copy(recent, v)    // want `^write to package-level variable recent \(declared at builtincopy.go:\d+\): builtin copy through the slice it holds$`
	copy(header[:], h) // want `^write to package-level variable header \(declared at builtincopy.go:\d+\): builtin copy into elements$`
}
