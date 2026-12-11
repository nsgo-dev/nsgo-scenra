package models

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// The agents' kiln starts this executable from a folder of its own, a second start keeps it, and folders of executables that are gone go, including a Windows folder whose kiln.exe is a hard link that never dangles.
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
	// A folder recording its executable is judged by that record, whatever its entry is.
	recorded := func(name, target string) string {
		folder := filepath.Join(dir, name)
		if err := os.Mkdir(folder, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "kiln.exe"), []byte("exe"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, kilnTarget), []byte(target), 0o644); err != nil {
			t.Fatal(err)
		}
		return folder
	}
	removedTarget := recorded("removed", filepath.Join(t.TempDir(), "Scenra.exe"))
	live := filepath.Join(t.TempDir(), "Scenra.exe")
	if err := os.WriteFile(live, []byte("exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	liveTarget := recorded("live", live)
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
		if err != nil || !slices.ContainsFunc(entries, func(e os.DirEntry) bool { return strings.HasPrefix(strings.ToLower(e.Name()), "kiln") }) {
			t.Fatalf("bin holds %v (%v), want kiln", entries, err)
		}
	}
	if _, err := os.Stat(gone); !os.IsNotExist(err) {
		t.Errorf("the folder of a kiln that starts nothing stayed: %v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("a folder without a broken kiln went: %v", err)
	}
	if _, err := os.Stat(removedTarget); !os.IsNotExist(err) {
		t.Errorf("the folder of a recorded executable that is gone stayed: %v", err)
	}
	if _, err := os.Stat(liveTarget); err != nil {
		t.Errorf("the folder of a recorded executable that still exists went: %v", err)
	}
}
