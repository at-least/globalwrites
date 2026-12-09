package rangeassignment // want package:"module example.com/main"

var (
	lastKey   string
	lastValue int
)

func Last(table map[string]int) {
	for lastKey, lastValue = range table { // want `^write to package-level variable lastKey \(declared at rangeassignment.go:\d+\): range assignment$` `^write to package-level variable lastValue \(declared at rangeassignment.go:\d+\): range assignment$`
	}
}
