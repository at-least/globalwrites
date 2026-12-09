package aliasedwrite // want package:"module example.com/main"

var table = map[string]int{}

func fill(m map[string]int) { m["a"] = 1 }

func Fill() {
	fill(table)
	m := table
	m["b"] = 2
}
