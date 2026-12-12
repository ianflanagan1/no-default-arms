package nodefaultarms_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-analyzer-no-default-arms/nodefaultarms"
)

// Fixtures live under testdata/src at dotted import paths. The fixtures under
// example.com are the project's own; other.org/thirdparty stands for another
// module.

func run(t *testing.T, pkg string) {
	t.Helper()
	analysistest.Run(t, analysistest.TestData(), nodefaultarms.NewAnalyzer(), pkg)
}

func TestADefaultArmInASwitchOnTheModulesEnumOrSealedInterfaceIsReported(t *testing.T) {
	run(t, "example.com/families")
}

func TestADefaultArmInASwitchOnAnotherPackageOfTheModuleIsReportedAndOnAnotherModulesIsNot(t *testing.T) {
	run(t, "example.com/user")
}
