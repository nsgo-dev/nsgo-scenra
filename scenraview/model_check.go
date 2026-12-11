package scenraview

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/oneo-me/nsgo-scenra/flowfile"
)

// usedModel is a 3D model source file referenced by one or more Scenra files of a project.
type usedModel struct {
	rel string
	abs string
}

// usedModels returns the unique existing local-disk 3D model files referenced by files matching keep, in the order first written.
func usedModels(files []fileView, pics assets, keep func(fileView) bool) []usedModel {
	var out []usedModel
	seen := map[string]bool{}
	for _, f := range files {
		if !keep(f) {
			continue
		}
		for _, s := range f.file.Screens {
			for _, src := range flowfile.Models(s.UI) {
				p, ok := flowfile.AssetPath(src)
				if !ok || !flowfile.IsModel(p) {
					continue
				}
				a, there := pics[p]
				if !there || a.file == "" || a.files != nil {
					continue
				}
				if seen[a.file] {
					continue
				}
				seen[a.file] = true
				out = append(out, usedModel{rel: p, abs: a.file})
			}
		}
	}
	return out
}

// checkUsedModels runs ModelChecker on each model in used and formats any reported problems into a problems section, or "" when there are none or models does not implement ModelChecker.
func checkUsedModels(ctx context.Context, root string, models Models, used []usedModel) string {
	checker, ok := models.(ModelChecker)
	if !ok || len(used) == 0 {
		return ""
	}
	var lines []string
	for _, u := range used {
		if ctx.Err() != nil {
			break
		}
		probs, err := checker.CheckModel(ctx, u.abs)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			probs = []ModelProblem{{Severity: "error", File: u.abs, Message: err.Error()}}
		}
		for _, l := range formatModelProblems(root, u.rel, probs) {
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

// formatModelProblems formats probs into single-line bullets with relative file paths, line numbers, severity, message and fix.
func formatModelProblems(root, fallbackRel string, probs []ModelProblem) []string {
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
	rRoot := realPath(root)
	rFile := realPath(file)
	if rel, err := filepath.Rel(rRoot, rFile); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(rel)
	}
	if rel, err := filepath.Rel(root, file); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(file)
}

// modelRequest is a validated get_model call ready to resolve against an editor.
type modelRequest struct {
	path  string
	views []ModelView
	size  int
}

func parseModelRequest(path string, views []string, azimuth, elevation *float64, size *int) (modelRequest, string) {
	if path == "" {
		return modelRequest{}, "error: " + ToolModel + " takes the path of a 3D model file in assets/"
	}
	if len(views) > 0 && (azimuth != nil || elevation != nil) {
		return modelRequest{}, "error: pass either views or azimuth/elevation, not both"
	}
	var list []ModelView
	switch {
	case len(views) > 0:
		for _, v := range views {
			v = strings.ToLower(strings.TrimSpace(v))
			if !slices.Contains(AllModelViews, v) {
				return modelRequest{}, fmt.Sprintf("error: unknown view %q; use %s", v, strings.Join(AllModelViews, ", "))
			}
			list = append(list, ModelView{Name: v})
		}
	case azimuth != nil || elevation != nil:
		az := flowfile.DefaultCamera.Azimuth
		el := 0.0
		if azimuth != nil {
			if math.IsNaN(*azimuth) || math.IsInf(*azimuth, 0) || math.Abs(*azimuth) > 360 {
				return modelRequest{}, "error: azimuth must be between -360 and 360 degrees"
			}
			az = *azimuth
		}
		if elevation != nil {
			if math.IsNaN(*elevation) || math.IsInf(*elevation, 0) || math.Abs(*elevation) > flowfile.MaxElevation {
				return modelRequest{}, fmt.Sprintf("error: elevation must be between -%d and %d degrees", flowfile.MaxElevation, flowfile.MaxElevation)
			}
			el = *elevation
		}
		list = []ModelView{{Camera: flowfile.Camera{Azimuth: az, Elevation: el}}}
	default:
		for _, v := range StandardModelViews {
			list = append(list, ModelView{Name: v})
		}
	}
	sz := 0
	if size != nil {
		if *size < 128 || *size > 1024 {
			return modelRequest{}, "error: size must be between 128 and 1024 pixels"
		}
		sz = *size
	}
	return modelRequest{path: path, views: list, size: sz}, ""
}

// resolveModelFile resolves a model path in the editor's open project on the UI goroutine, returning the project root, relative path, local-disk absolute path, and the host's ModelRenderer.
func (e *Editor) resolveModelFile(path string) (root, rel, abs string, renderer ModelRenderer, errMsg string) {
	dir := e.folder.GetUntracked()
	if dir == "" {
		return "", "", "", nil, "No folder is open in Scenra."
	}
	renderer, ok := e.opts.Models.(ModelRenderer)
	if !ok {
		return "", "", "", nil, "3D model rendering is not available in this host."
	}
	rel, ok = e.inProject(path)
	if !ok {
		return "", "", "", nil, rel
	}
	rel = filepath.ToSlash(filepath.Clean(filepath.FromSlash(rel)))
	if !flowfile.IsModel(rel) {
		return "", "", "", nil, fmt.Sprintf("%s is not a supported 3D model in %s/; use a file ending in %s.", rel, flowfile.AssetsDir, strings.Join(flowfile.ModelExts, ", "))
	}
	root = projectRoot(dir, e.project.GetUntracked())
	// Check disk directly first (the agent may have just written the file before the next scan).
	local := filepath.FromSlash(rel)
	if filepath.IsLocal(local) {
		cand := filepath.Join(root, local)
		if within(realPath(root), realPath(cand)) {
			if info, err := os.Stat(cand); err == nil && !info.IsDir() {
				return root, rel, cand, renderer, ""
			}
		}
	}
	// Fall back to scanned/inherited assets (such as a parent project or repository root's assets/).
	if a, there := e.assets.GetUntracked()[rel]; there && a.file != "" && a.files == nil {
		if info, err := os.Stat(a.file); err == nil && !info.IsDir() {
			return root, rel, a.file, renderer, ""
		}
	}
	return "", "", "", nil, fmt.Sprintf("There is no %s in %s.", rel, root)
}

// renderModelToText runs renderer.RenderModel off the UI goroutine, writes the PNG to a temp file, and formats the tool reply.
func renderModelToText(ctx context.Context, renderer ModelRenderer, root, rel, abs string, req modelRequest) (string, bool) {
	res, err := renderer.RenderModel(ctx, abs, req.views, req.size)
	if err != nil {
		return "error: " + err.Error(), true
	}
	if res.Pending {
		return fmt.Sprintf("Model %s is still building at full quality in the background. Call %s again in a few seconds to get the rendered PNG.", rel, ToolModel), false
	}
	if res.Image == nil {
		lines := formatModelProblems(root, rel, res.Diagnostics)
		if len(lines) == 0 {
			return fmt.Sprintf("Could not build %s.", rel), true
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Could not render %s because it has problems:\n", rel)
		for _, l := range lines {
			b.WriteString("- " + l + "\n")
		}
		return b.String(), true
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, res.Image); err != nil {
		return fmt.Sprintf("Could not encode PNG: %v", err), true
	}
	stem := strings.TrimSuffix(filepath.Base(rel), ".yaml")
	filePath, err := writeTempPNG(stem, buf.Bytes())
	if err != nil {
		return fmt.Sprintf("Could not write PNG file: %v", err), true
	}
	var viewNames []string
	for _, v := range req.views {
		if v.Name != "" {
			viewNames = append(viewNames, v.Name)
		} else {
			viewNames = append(viewNames, "camera "+v.Camera.String())
		}
	}
	dims := fmt.Sprintf("%d×%d pixels", res.Image.Bounds().Dx(), res.Image.Bounds().Dy())
	text := fmt.Sprintf("Rendered %s (%s, %s)"+renderedTo+"%s"+renderedEnd, rel, strings.Join(viewNames, ", "), dims, filePath)
	if warns := formatModelProblems(root, rel, res.Diagnostics); len(warns) > 0 {
		var b strings.Builder
		b.WriteString(text)
		b.WriteString("\n\nWarnings:\n")
		for _, w := range warns {
			b.WriteString("- " + w + "\n")
		}
		text = b.String()
	}
	return text, false
}
