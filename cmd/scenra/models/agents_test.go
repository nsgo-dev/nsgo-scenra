package models

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The agents' tools are a kiln starting this executable and Kiln's own skill, and a second start keeps them.
func TestAgentToolsLinkKilnAndItsSkill(t *testing.T) {
	dir := t.TempDir()
	for range 2 {
		bin, skill, err := AgentTools(dir)
		if err != nil {
			t.Fatal(err)
		}
		if !filepath.IsAbs(bin) || !filepath.IsAbs(skill) || filepath.Base(skill) != "kiln" {
			t.Fatalf("AgentTools = %q, %q, want absolute paths and a skill directory named kiln", bin, skill)
		}
		entries, err := os.ReadDir(bin)
		if err != nil || len(entries) != 1 || !strings.HasPrefix(strings.ToLower(entries[0].Name()), "kiln") {
			t.Fatalf("bin holds %v (%v), want kiln alone", entries, err)
		}
		data, err := os.ReadFile(filepath.Join(skill, "SKILL.md"))
		if err != nil || !strings.HasPrefix(string(data), "---\nname: kiln\n") {
			t.Fatalf("skill SKILL.md = %.40q (%v), want Kiln's skill", data, err)
		}
	}
}
