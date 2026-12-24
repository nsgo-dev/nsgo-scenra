package flowcheck

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// Programs without a window import the package, so of NSGo only package
// core and what it takes itself may come with it, and nothing built on it.
func TestThePackageImportsOnlyNSGosCore(t *testing.T) {
	deps := func(pkg string) []string {
		out, err := exec.Command("go", "list", "-deps", pkg).CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return strings.Fields(string(out))
	}
	core := deps("github.com/nsgo-dev/nsgo/core")
	for _, dep := range deps(".") {
		for _, module := range []string{"github.com/nsgo-dev/nsgo", "github.com/nsgo-dev/nsgo-agio", "github.com/yldm-tech/ai-logo"} {
			if (dep == module || strings.HasPrefix(dep, module+"/")) && !slices.Contains(core, dep) {
				t.Errorf("the package imports %s", dep)
			}
		}
	}
}
