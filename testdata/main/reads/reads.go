package reads // want package:"module example.com/main"

var (
	count  = 1
	table  = map[string]int{"a": 1}
	items  = []int{1, 2}
	grid   [3]int
	origin struct{ X int }
)

func Sum() int {
	total := count + table["a"] + items[0] + grid[1] + origin.X + len(items)
	for _, v := range items {
		total += v
	}
	for k := range table {
		total += len(k)
	}
	copied := grid
	copied[0] = 5
	local := origin
	local.X = 6
	return total + copied[0] + local.X
}
