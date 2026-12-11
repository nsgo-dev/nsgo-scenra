// Command kilnspecgen generates the Kiln format reference Markdown files in
// cmd/scenra/resources/skills/scenra-3d/references/ and the synced Kiln CLI
// skill references in cmd/scenra/resources/skills/kiln/references/ from the
// linked Kiln module. Run it with `go generate ./cmd/scenra/models` (or
// `tools/kiln.sh sync`) after updating Kiln.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/kiln-app/apps/kiln/pkg/kiln"

	"github.com/oneo-me/nsgo-scenra/cmd/scenra/models"
)

const kilnModule = "github.com/nsgo-dev/kiln-app/apps/kiln"

func main() {
	rootBytes, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}").Output()
	if err != nil {
		log.Fatal(err)
	}
	root := strings.TrimSpace(string(rootBytes))

	// Ensure every format exported by the linked Kiln is categorized.
	allFormats := kiln.Formats()
	var missing []string
	for _, f := range allFormats {
		if !slices.Contains(models.SpecFormats, f) && !slices.Contains(models.CLISpecFormats, f) {
			missing = append(missing, f)
		}
	}
	if len(missing) > 0 {
		log.Fatalf("linked Kiln exposes uncategorized formats %v; add them to SpecFormats or CLISpecFormats in cmd/scenra/models/spec.go", missing)
	}

	// 1. Built-in 3D authoring & animation format references for scenra-3d.
	scenra3DRefs := filepath.Join(root, "cmd", "scenra", "resources", "skills", "scenra-3d", "references")
	if err := os.MkdirAll(scenra3DRefs, 0o755); err != nil {
		log.Fatal(err)
	}
	for _, format := range models.SpecFormats {
		text, err := models.FormatSpec(format)
		if err != nil {
			log.Fatalf("scenra-3d %s: %v", format, err)
		}
		if err := os.WriteFile(filepath.Join(scenra3DRefs, format+".md"), []byte(text), 0o644); err != nil {
			log.Fatal(err)
		}
	}

	// 2. CLI-only format references for the kiln skill.
	kilnRefs := filepath.Join(root, "cmd", "scenra", "resources", "skills", "kiln", "references")
	if err := os.MkdirAll(kilnRefs, 0o755); err != nil {
		log.Fatal(err)
	}
	for _, format := range models.CLISpecFormats {
		text, err := models.FormatCLISpec(format)
		if err != nil {
			log.Fatalf("kiln %s: %v", format, err)
		}
		if err := os.WriteFile(filepath.Join(kilnRefs, format+".md"), []byte(text), 0o644); err != nil {
			log.Fatal(err)
		}
	}

	// 3. CLI command catalog generated directly from the linked Kiln's `kiln help`.
	summaries, err := readLinkedKilnHelp()
	if err != nil {
		log.Fatalf("read linked kiln commands: %v", err)
	}
	cmdDoc, err := models.FormatCLICommands(summaries)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(kilnRefs, "commands.md"), []byte(cmdDoc), 0o644); err != nil {
		log.Fatal(err)
	}
}

func readLinkedKilnHelp() (map[string]string, error) {
	dirBytes, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", kilnModule).Output()
	if err != nil {
		return nil, fmt.Errorf("locate %s: %w", kilnModule, err)
	}
	kilnDir := strings.TrimSpace(string(dirBytes))
	cmd := exec.Command("go", "run", "./cmd/kiln", "help")
	cmd.Dir = kilnDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("run kiln help in %s: %w\n%s", kilnDir, err, out)
	}
	summaries := models.ParseKilnHelp(string(out))
	if len(summaries) == 0 {
		return nil, fmt.Errorf("parsed no commands from kiln help output:\n%s", out)
	}
	return summaries, nil
}
