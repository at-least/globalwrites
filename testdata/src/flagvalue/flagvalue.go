package flagvalue

import "flag"

var level = flag.Int("level", 0, "how much to say")

func Level() int { return *level }
