package appendintobacking

var items = []int{1, 2}

func Reuse() []int {
	return append(items[:0], 9)
}
