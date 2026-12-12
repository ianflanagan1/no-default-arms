// Command go-analyzer-no-default-arms runs the nodefaultarms analyzer. Run it
// on the pattern ./... to read the module's own packages, test files among
// them.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/ianflanagan1/go-analyzer-no-default-arms/nodefaultarms"
)

func main() {
	singlechecker.Main(nodefaultarms.NewAnalyzer())
}
