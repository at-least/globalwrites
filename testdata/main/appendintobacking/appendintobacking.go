package appendintobacking // want package:"module example.com/main"

var items = []int{1, 2}

func Reuse() []int {
	return append(items[:0], 9)
}
