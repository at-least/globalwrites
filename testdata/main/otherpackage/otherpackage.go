package otherpackage // want package:"module example.com/main"

import "example.com/main/declares"

func Write() {
	declares.Count = 2    // want `^write to package-level variable example.com/main/declares.Count \(declared at declares.go:\d+\): assignment$`
	declares.Count++      // want `^write to package-level variable example.com/main/declares.Count \(declared at declares.go:\d+\): increment$`
	declares.Steps[0] = 3 // want `^write to package-level variable example.com/main/declares.Steps \(declared at declares.go:\d+\): assignment to an element through the slice it holds$`
	declares.Origin.X = 4 // want `^write to package-level variable example.com/main/declares.Origin \(declared at declares.go:\d+\): assignment to a field$`
	p := &declares.Count  // want `^write to package-level variable example.com/main/declares.Count \(declared at declares.go:\d+\): address taken$`
	declares.Mu.Lock()    // want `^write to package-level variable example.com/main/declares.Mu \(declared at declares.go:\d+\): call of pointer-receiver method Lock, which takes its address$`
	_ = p
}
