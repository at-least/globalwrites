package fieldnamedlikeglobal // want package:"module example.com/main"

var count = 1

type tally struct{ count int }

func (t *tally) Bump() {
	t.count = 2
	t.count++
	_ = &t.count
}

func Read() int { return count }
