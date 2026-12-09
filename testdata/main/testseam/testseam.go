package testseam // want package:"module example.com/main"

import "time"

var now = time.Now

var Exported = 1

func Year() int { return now().Year() + Exported }
