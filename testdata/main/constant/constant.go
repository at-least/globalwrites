package constant // want package:"module example.com/main"

const limit = 3

func Limit() int {
	x := limit
	x++
	return x
}
