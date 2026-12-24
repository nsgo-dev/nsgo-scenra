package flowcheck

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

// ModelProblem is a diagnostic reported when checking or building a 3D model's source file.
type ModelProblem struct {
	// Severity is "error" or "warning" ("" counts as "error").
	Severity string
	// File is the path of the file holding the problem, "" for the checked model itself.
	File string
	// Line is the 1-based line number in File, 0 when unknown.
	Line int
	// Message describes what is wrong.
	Message string
	// Fix suggests how to resolve the problem, "" for none.
	Fix string
}

// ModelChecker is an optional interface a host's Models may implement to check 3D model sources for problems.
// Implementations should cache results by dependency files and be safe for concurrent use; scenraview calls CheckModel off the UI goroutine.
type ModelChecker interface {
	CheckModel(ctx context.Context, path string) ([]ModelProblem, error)
}

// ModelAnimChecker is an optional interface a host's Models may implement to check a cutscene file against its model/scene.
type ModelAnimChecker interface {
	CheckModelAnim(ctx context.Context, path, animPath string) ([]ModelProblem, error)
}

// UsedModel is a 3D model source file referenced by one or more Scenra files of a project, with an optional cutscene animation attached to it.
type UsedModel struct {
	Path    string
	abs     string
	animRel string
	animAbs string
}

// UsedModels returns the unique existing local-disk 3D model files (and any model+cutscene pairs) referenced by files matching keep, in the order first written.
func UsedModels(files []File, pics flowproject.Assets, keep func(File) bool) []UsedModel {
	var out []UsedModel
	seen := map[string]bool{}
	add := func(src, anim string) {
		p, ok := flowfile.AssetPath(src)
		if !ok || !flowfile.IsModel(p) {
			return
		}
		a, there := pics[p]
		if !there || a.File == "" || a.Files != nil {
			return
		}
		var animRel, animAbs string
		if anim != "" {
			if ap, aok := flowfile.AssetPath(anim); aok && flowfile.IsCutscene(ap) {
				if aa, athere := pics[ap]; athere && aa.File != "" && aa.Files == nil {
					animRel, animAbs = ap, aa.File
				}
			}
		}
		key := a.File + "\x00" + animAbs
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, UsedModel{Path: p, abs: a.File, animRel: animRel, animAbs: animAbs})
	}
	var walkEls func(els []flowfile.Element)
	walkEls = func(els []flowfile.Element) {
		for _, el := range els {
			if el.Kind == "model" {
				add(el.Attr("src"), el.Attr("anim"))
			}
			walkEls(el.Children)
		}
	}
	for _, f := range files {
		if !keep(f) {
			continue
		}
		for _, s := range f.Content.Screens {
			walkEls(s.UI)
			for _, src := range flowfile.Models(s.UI) {
				add(src, "")
			}
		}
	}
	return out
}

// ModelProblems runs ModelChecker (and ModelAnimChecker for cutscenes) on each model in used and formats any reported problems into a problems section, or "" when there are none or no checker.
func ModelProblems(ctx context.Context, root string, checker ModelChecker, used []UsedModel) string {
	if checker == nil || len(used) == 0 {
		return ""
	}
	animChecker, hasAnimChecker := checker.(ModelAnimChecker)
	var lines []string
	for _, u := range used {
		if ctx.Err() != nil {
			break
		}
		var probs []ModelProblem
		var err error
		if u.animAbs != "" && hasAnimChecker {
			probs, err = animChecker.CheckModelAnim(ctx, u.abs, u.animAbs)
		} else {
			probs, err = checker.CheckModel(ctx, u.abs)
		}
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			probs = []ModelProblem{{Severity: "error", File: u.abs, Message: err.Error()}}
		}
		for _, l := range FormatModelProblems(root, u.Path, probs) {
			if !slices.Contains(lines, l) {
				lines = append(lines, l)
			}
		}
	}
	if len(lines) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Problems in the 3D models designs use:\n")
	for _, l := range lines {
		b.WriteString("- " + l + "\n")
	}
	return b.String()
}

// FormatModelProblems formats probs into single-line bullets with relative file paths, line numbers, severity, message and fix.
func FormatModelProblems(root, fallbackRel string, probs []ModelProblem) []string {
	var out []string
	for _, p := range probs {
		if p.Severity == "info" {
			continue
		}
		file := fallbackRel
		if p.File != "" {
			file = relModelPath(root, p.File)
		}
		loc := file
		if p.Line > 0 {
			loc = fmt.Sprintf("%s:%d", file, p.Line)
		}
		sev := p.Severity
		if sev == "" {
			sev = "error"
		}
		line := fmt.Sprintf("%s: %s: %s", loc, sev, p.Message)
		if p.Fix != "" {
			line += " (fix: " + p.Fix + ")"
		}
		out = append(out, line)
	}
	return out
}

// relModelPath expresses file relative to root with slashes when it lies inside root, or else as slashed path.
func relModelPath(root, file string) string {
	if root == "" {
		return filepath.ToSlash(file)
	}
	rRoot := flowproject.RealPath(root)
	rFile := flowproject.RealPath(file)
	if rel, err := filepath.Rel(rRoot, rFile); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(rel)
	}
	if rel, err := filepath.Rel(root, file); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(file)
}
