// Command kilnspecgen generates the Kiln source format reference Markdown files in cmd/scenra/resources/skills/scenra-3d/references/ from the linked Kiln's kiln.Spec, stripping command-line instructions. Run it with go generate ./cmd/scenra/models after updating Kiln.
package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oneo-me/nsgo-scenra/cmd/scenra/models"
)

func main() {
	root, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}").Output()
	if err != nil {
		log.Fatal(err)
	}
	outDir := filepath.Join(strings.TrimSpace(string(root)), "cmd", "scenra", "resources", "skills", "scenra-3d", "references")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	for _, format := range models.SpecFormats {
		text, err := models.FormatSpec(format)
		if err != nil {
			log.Fatalf("%s: %v", format, err)
		}
		path := filepath.Join(outDir, format+".md")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
