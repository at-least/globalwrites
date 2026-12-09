// Command globalwrites runs the globalwrites analyzer on its own or as go vet's tool:
//
//	globalwrites ./...
//	go vet -vettool=$(command -v globalwrites) ./...
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/newlix/globalwrites"
)

func main() {
	singlechecker.Main(globalwrites.Analyzer)
}
