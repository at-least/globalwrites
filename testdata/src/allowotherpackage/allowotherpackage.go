package allowotherpackage

import "allowdeclares"

func Set() {
	allowdeclares.Level = 2
	allowdeclares.Other = 2 // want `^write to package-level variable allowdeclares.Other \(declared at allowdeclares.go:\d+\): assignment$`
}
