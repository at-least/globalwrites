package valuereceiver // want package:"module example.com/main"

type point struct{ X int }

func (p point) Moved() point { p.X++; return p }

var origin point

func Use() (point, func() point) {
	return origin.Moved(), origin.Moved
}
