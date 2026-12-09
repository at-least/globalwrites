package shadowinglocal // want package:"module example.com/main"

var count = 1

func Local() int {
	count := 2
	count++
	p := &count
	*p = 3
	return count
}

func Param(count int) int {
	count = 4
	return count
}
