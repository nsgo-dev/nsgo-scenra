package flowproject

import (
	"os/exec"
	"strings"
	"testing"
)

// Programs without a window import the package, so neither NSGo nor what
// is built on it may come with it.
func TestThePackageImportsNoNSGo(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for dep := range strings.Lines(string(out)) {
		dep = strings.TrimSpace(dep)
		for _, module := range []string{"github.com/nsgo-dev/nsgo", "github.com/nsgo-dev/nsgo-agio", "github.com/yldm-tech/ai-logo"} {
			if dep == module || strings.HasPrefix(dep, module+"/") {
				t.Errorf("the package imports %s", dep)
			}
		}
	}
}
