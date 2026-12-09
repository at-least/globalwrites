package flagvalue // want package:"module example.com/main"

import "flag"

var level = flag.Int("level", 0, "how much to say")

func Level() int { return *level }
