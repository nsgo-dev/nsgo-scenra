package models

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The agents' kiln starts this executable from a folder of its own, a second start keeps it, and folders of executables that are gone go.
func TestLinkKilnKeepsAFolderPerExecutable(t *testing.T) {
	dir := t.TempDir()
	gone := filepath.Join(dir, "gone")
	if runtime.GOOS != "windows" {
		if err := os.Mkdir(gone, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(t.TempDir(), "removed"), filepath.Join(gone, "kiln")); err != nil {
			t.Fatal(err)
		}
	}
	other := filepath.Join(dir, "other")
	if err := os.Mkdir(other, 0o755); err != nil {
		t.Fatal(err)
	}
	var first string
	for range 2 {
		bin, err := LinkKiln(dir)
		if err != nil {
			t.Fatal(err)
		}
		if !filepath.IsAbs(bin) || filepath.Dir(bin) != dir {
			t.Fatalf("LinkKiln = %q, want an absolute folder of %s", bin, dir)
		}
		if first == "" {
			first = bin
		} else if bin != first {
			t.Fatalf("a second start linked %s, the first %s", bin, first)
		}
		entries, err := os.ReadDir(bin)
		if err != nil || len(entries) == 0 || !strings.HasPrefix(strings.ToLower(entries[0].Name()), "kiln") {
			t.Fatalf("bin holds %v (%v), want kiln", entries, err)
		}
	}
	if _, err := os.Stat(gone); !os.IsNotExist(err) {
		t.Errorf("the folder of a kiln that starts nothing stayed: %v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("a folder without a broken kiln went: %v", err)
	}
}
