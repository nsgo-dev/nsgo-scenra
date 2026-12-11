package models

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/nsgo-dev/kiln-app/apps/kiln/pkg/kiln"
)

// SpecFormats are the Kiln source formats shipped as references in the scenra-3d skill (for built-in authoring and display), in canonical order.
var SpecFormats = []string{"cad", "sculpt", "assembly", "texture", "scene", "material", "animation", "cutscene"}

// CLISpecFormats are the Kiln formats shipped as references in the kiln skill (for capabilities outside Scenra's built-in authoring and display).
var CLISpecFormats = []string{"reference", "batch"}

// CLICommandGroup groups related kiln CLI subcommands exposed in the kiln skill beyond Scenra's built-in model display and authoring loop.
type CLICommandGroup struct {
	Title       string
	Description string
	Commands    []string
}

// CLICommandGroups classifies every kiln CLI command that provides capabilities outside Scenra's built-in model element, get_view and get_model tools.
var CLICommandGroups = []CLICommandGroup{
	{
		Title:       "Reference fitting & visual QA",
		Description: "Match models against concept art or orthographic reference images, compare renders pixel-by-pixel, and check exposure.",
		Commands:    []string{"reference", "compare", "fit", "diff", "scopes"},
	},
	{
		Title:       "Rigging & character animation",
		Description: "Auto-rig meshes, synthesize humanoid locomotion/action clips with gameplay events, and retarget animations or BVH mocap.",
		Commands:    []string{"rig", "clip", "retarget"},
	},
	{
		Title:       "Spritesheets, videos & offline rendering",
		Description: "Bake 2D/2.5D game spritesheets and atlases, render 360° turntables or cutscene MP4/GIF videos, run CPU path tracing/AOV/HDR/EXR/panorama/stereo renders, batch queues, and material shader balls.",
		Commands:    []string{"sprite", "turntable", "frames", "render", "batch", "material"},
	},
	{
		Title:       "Mesh processing, baking & export",
		Description: "Modify meshes (decimation, LODs, repair, modifiers, auto-UV), bake lightmaps or high-to-low PBR maps, synthesize standalone texture files, audit UVs, export .glb/.obj/.stl/.3mf/.step, generate dimensioned SVG engineering drawings, and import external models.",
		Commands:    []string{"mesh", "bake", "bakemaps", "texture", "uv", "export", "draw", "cad", "sculpt", "assemble", "import"},
	},
	{
		Title:       "Deep inspection & scaffolding",
		Description: "Measure clearances, contacts, cross-sections, wall thickness, 3D printability, topology and recognized CAD features, or scaffold starter templates.",
		Commands:    []string{"inspect", "init"},
	},
	{
		Title:       "Free 3D asset libraries",
		Description: "Search and download CC0, CC-BY and public-domain models, materials and HDRIs with licence metadata (never run `kiln assets key`).",
		Commands:    []string{"assets"},
	},
}

// BuiltinCoveredCommands are kiln CLI commands whose primary loop is already built into Scenra (or which only serve standalone kiln setups), with guidance on when (if ever) to fall back to the CLI.
var BuiltinCoveredCommands = map[string]string{
	"check":   "Handled automatically by Scenra's `get_view` and `scenra check`; only run `kiln check` directly for CLI-only audits such as `-print fdm|sla|sls`, `-min-wall`, `-min-clearance` or `-budget`.",
	"views":   "Handled by Scenra's `get_model` MCP tool (supports turnaround sheets, custom angles, shading modes, lighting, isolate/hide, params/seed and cutscene poses).",
	"spec":    "Synced into `scenra-3d/references/` and `kiln/references/`; run `kiln spec <format>` only if checking a user-installed newer kiln.",
	"schema":  "Full JSON Schema dump when you need field-level schema descriptions beyond the synced references.",
	"preview": "Scenra's canvas already renders and live-reloads 3D models in place; do not launch `kiln-preview`.",
	"mcp":     "Scenra already connects agents to its own `scenra` MCP server.",
	"help":    "Run `kiln help <command>` to check any command's exact flags.",
}

// AllClassifiedCLICommands returns every kiln CLI command classified in either CLICommandGroups or BuiltinCoveredCommands.
func AllClassifiedCLICommands() map[string]bool {
	out := make(map[string]bool, 40)
	for _, g := range CLICommandGroups {
		for _, c := range g.Commands {
			out[c] = true
		}
	}
	for c := range BuiltinCoveredCommands {
		out[c] = true
	}
	return out
}

var (
	reKilnSpecFix   = regexp.MustCompile(`kiln spec ([a-z0-9-]+) lists the keys`)
	reKilnSchemaRef = regexp.MustCompile(`\s*Full descriptions:\s*kiln schema [a-z0-9-]+\.`)
	reKilnTitleCmd  = regexp.MustCompile(`;\s*(?:build with |make maps and a material with |check with |render with |preview with )?kiln\b.*$`)
	reKilnCLI       = regexp.MustCompile(`\bkiln\s+(?:cad|sculpt|assemble|check|render|views|mesh|texture|material|spec|schema|import|export|fit|compare|turntable|sprite|frames|batch|init|assets|bake|bakemaps|retarget|preview|rig|clip|draw|inspect|uv|scopes|diff|reference|mcp)\b[^,;.]*`)
)

// FormatSpec returns the sanitized Markdown reference for format in the scenra-3d skill, generated from the linked Kiln's kiln.Spec with command-line instructions removed so agents use Scenra's built-in authoring loop.
func FormatSpec(format string) (string, error) {
	raw, err := kiln.Spec(format)
	if err != nil {
		return "", err
	}
	return sanitizeSpec(format, raw), nil
}

// FormatCLISpec returns the Markdown reference for a CLI-only format in the kiln skill, generated directly from the linked Kiln's kiln.Spec without stripping CLI instructions.
func FormatCLISpec(format string) (string, error) {
	raw, err := kiln.Spec(format)
	if err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	if len(lines) == 0 {
		return "", nil
	}
	first := strings.TrimSpace(strings.TrimPrefix(lines[0], "kiln "+format+": "))
	var body []string
	for _, line := range lines[1:] {
		body = append(body, strings.TrimRight(line, " \t"))
	}
	title := formatHeading(format)
	var b strings.Builder
	fmt.Fprintf(&b, "<!-- Generated from the linked Kiln library (format: %q); do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->\n\n", format)
	fmt.Fprintf(&b, "# %s format\n\n", title)
	if first != "" {
		b.WriteString(first)
		if !strings.HasSuffix(first, ".") {
			b.WriteByte('.')
		}
		b.WriteString("\n\n")
	}
	b.WriteString("```text\n")
	b.WriteString(strings.Join(body, "\n"))
	b.WriteString("\n```\n")
	return b.String(), nil
}

// FormatCLICommands renders the synced kiln CLI command catalog Markdown from the live command summaries reported by `kiln help`.
func FormatCLICommands(summaries map[string]string) (string, error) {
	classified := AllClassifiedCLICommands()
	var unknown []string
	for cmd := range summaries {
		if !classified[cmd] {
			unknown = append(unknown, cmd)
		}
	}
	if len(unknown) > 0 {
		slices.Sort(unknown)
		return "", fmt.Errorf("kiln added unclassified CLI commands %v; categorize them in cmd/scenra/models/spec.go", unknown)
	}

	var b strings.Builder
	b.WriteString("<!-- Generated from the linked Kiln CLI command table; do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->\n\n")
	b.WriteString("# Kiln CLI commands\n\n")
	b.WriteString("Capabilities `kiln` provides beyond Scenra's built-in `model` element, `get_view` checks and `get_model` renders. Pass `-json` on any command for structured output and run `kiln help <command>` for all flags.\n\n")

	for _, g := range CLICommandGroups {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", g.Title, g.Description)
		b.WriteString("| Command | Summary |\n| --- | --- |\n")
		for _, cmd := range g.Commands {
			sum, ok := summaries[cmd]
			if !ok {
				return "", fmt.Errorf("classified CLI command %q is missing from linked kiln", cmd)
			}
			fmt.Fprintf(&b, "| `kiln %s` | %s |\n", cmd, escapeMDTable(sum))
		}
		b.WriteString("\n")
	}

	b.WriteString("## Already covered by Scenra built-in\n\n")
	b.WriteString("Prefer Scenra's built-in `model` element and `scenra` MCP tools (`scenra-3d` skill) over these commands during normal design work:\n\n")
	b.WriteString("| Command | Scenra equivalent |\n| --- | --- |\n")
	covered := make([]string, 0, len(BuiltinCoveredCommands))
	for c := range BuiltinCoveredCommands {
		if _, ok := summaries[c]; ok {
			covered = append(covered, c)
		}
	}
	slices.Sort(covered)
	for _, cmd := range covered {
		fmt.Fprintf(&b, "| `kiln %s` | %s |\n", cmd, escapeMDTable(BuiltinCoveredCommands[cmd]))
	}
	return b.String(), nil
}

func escapeMDTable(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), "|", `\|`)
}

func formatHeading(format string) string {
	if format == "cad" {
		return "CAD"
	}
	return strings.ToUpper(format[:1]) + format[1:]
}

func sanitizeSpec(format, raw string) string {
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	if len(lines) == 0 {
		return ""
	}
	first := strings.TrimPrefix(lines[0], "kiln "+format+": ")
	first = strings.TrimSpace(reKilnTitleCmd.ReplaceAllString(first, ""))
	first = strings.ReplaceAll(first, "merged into one .glb", "combined into one model")

	var body []string
	for _, line := range lines[1:] {
		line = reKilnSchemaRef.ReplaceAllString(line, "")
		line = strings.NewReplacer(
			"; kiln sculpt -pose", "",
			" (-param, -seed)", "",
			"sculpt only: kiln sculpt flags", "sculpt only: sculpt build options",
			"kiln sculpt's flags of the same names; unset keeps its defaults.", "Sculpt build options; unset keeps its defaults.",
			" (added to -seed)", "",
			"layer shading a -basecolor input", "layer shading a basecolor input",
			"Convex edges of a -curvature input.", "Convex edges of a curvature map.",
			"Hollows of -ao and -curvature inputs.", "Hollows of AO and curvature maps.",
			"-renderer pathtrace shades", "Path tracing shades",
		).Replace(line)
		if reKilnCLI.MatchString(line) {
			line = reKilnCLI.ReplaceAllString(line, "the built-in compiler")
		}
		body = append(body, strings.TrimRight(line, " \t"))
	}

	title := formatHeading(format)
	var b strings.Builder
	fmt.Fprintf(&b, "<!-- Generated from the linked Kiln library (format: %q); do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->\n\n", format)
	fmt.Fprintf(&b, "# %s format\n\n", title)
	if first != "" {
		b.WriteString(first)
		if !strings.HasSuffix(first, ".") {
			b.WriteByte('.')
		}
		b.WriteString("\n\n")
	}
	b.WriteString("```text\n")
	b.WriteString(strings.Join(body, "\n"))
	b.WriteString("\n```\n")
	return b.String()
}

// ParseKilnHelp parses the `Commands:` table printed by `kiln help` into a map of command name -> summary.
func ParseKilnHelp(out string) map[string]string {
	res := map[string]string{}
	inCommands := false
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "Commands:" {
			inCommands = true
			continue
		}
		if !inCommands {
			continue
		}
		if strings.TrimSpace(line) == "" {
			if len(res) > 0 {
				break
			}
			continue
		}
		trimmed := strings.TrimSpace(line)
		name, rest, ok := strings.Cut(trimmed, " ")
		if !ok || name == "" {
			continue
		}
		res[name] = strings.TrimSpace(rest)
	}
	return res
}

// SanitizeDiagnostic rewrites any Kiln CLI instructions in a diagnostic's message and fix into guidance for the scenra-3d skill and source files.
func SanitizeDiagnostic(msg, fix string) (string, string) {
	return sanitizeDiagText(msg), sanitizeDiagText(fix)
}

func sanitizeDiagText(s string) string {
	if s == "" {
		return ""
	}
	s = reKilnSpecFix.ReplaceAllString(s, "see references/$1.md in the scenra-3d skill for the valid keys")
	s = strings.NewReplacer(
		"kiln sculpt extracts", "the sculpt builder extracts",
		"kiln reads ", "the loader reads ",
		"kiln compiles", "the compiler supports",
		"generate UVs with kiln mesh -unwrap-uv or author UVs on the source model", "author UVs on the source model",
		" (or run kiln mesh -ground)", "",
		", or refit the colliders with kiln mesh -collision", "",
		", or refit them with kiln mesh -collision decompose", "",
		"fit a tighter collider with kiln mesh -collision hull or decompose, or raise -collider-tolerance", "fit a tighter collider to the mesh",
		", or pass -probes off", "",
		" or -target-tris", " or targetTris",
	).Replace(s)
	if reKilnCLI.MatchString(s) {
		s = reKilnCLI.ReplaceAllString(s, "the source file")
	}
	return strings.TrimSpace(s)
}
