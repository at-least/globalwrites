package allowotherpackage // want package:"module example.com/main"

import "example.com/main/allowdeclares"

func Set() {
	allowdeclares.Level = 2
	allowdeclares.Other = 2 // want `^write to package-level variable example.com/main/allowdeclares.Other \(declared at allowdeclares.go:\d+\): assignment$`
}
