package channel // want package:"module example.com/main"

var events = make(chan int, 1)

func Send() int {
	events <- 1
	v := <-events
	close(events)
	return v
}
