package arrayslicing // want package:"module example.com/main"

var buf [4]byte

func Bytes() []byte {
	return buf[:] // want `^write to package-level variable buf \(declared at arrayslicing.go:\d+\): slicing, which takes its address$`
}
