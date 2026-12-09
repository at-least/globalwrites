package flagregistration // want package:"module example.com/main"

import "flag"

var verbose bool

func Register(fs *flag.FlagSet) {
	fs.BoolVar(&verbose, "v", false, "say more") // want `^write to package-level variable verbose \(declared at flagregistration.go:\d+\): address taken$`
}
