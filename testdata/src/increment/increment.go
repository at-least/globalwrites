package increment

var hits int

func Hit() {
	hits++ // want `^write to package-level variable hits \(declared at increment.go:\d+\): increment$`
}
