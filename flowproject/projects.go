package flowproject

import (
	"io/fs"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
)

// ProjectOf is the package's ProjectOf for a path in t.
func (t Tree) ProjectOf(p string) string {
	dir := t.Dir(p)
	if slices.Contains([]string{FlowsDir, ViewsDir, flowfile.ComponentsDir}, t.Base(dir)) {
		return t.Dir(dir)
	}
	return dir
}

// ProjectDir is the folder holding the project of the folder dir: dir,
// unless no Scenra file is where a project keeps them there and it has a
// design folder, as a repository keeps its designs beside its code. The
// assistant still works in dir.
func (t Tree) ProjectDir(dir string) string {
	if t.HasProject(dir) {
		return dir
	}
	design := t.Join(dir, designDir)
	if t.isDir(design) {
		return design
	}
	return dir
}

// ProjectRoot is the folder of the project at sub, relative to the
// project of the folder dir with slashes, that one for "" or when sub no
// longer holds a project.
func (t Tree) ProjectRoot(dir, sub string) string {
	root := t.ProjectDir(dir)
	if sub == "" {
		return root
	}
	if p := t.JoinRel(root, sub); t.HasProject(p) {
		return p
	}
	return root
}

// HasProject says the folder dir has a Scenra file at its top or in its
// flows, views or components folder.
func (t Tree) HasProject(dir string) bool {
	for _, sub := range []string{"", FlowsDir, ViewsDir, flowfile.ComponentsDir} {
		entries, _ := t.ReadDir(t.Join(dir, sub))
		for _, en := range entries {
			if !en.IsDir() && strings.HasSuffix(en.Name(), ".scenra") && !Skipped(en.Name()) {
				if t.found != nil {
					t.found(t.Join(dir, sub, en.Name()))
				}
				return true
			}
		}
	}
	return false
}

// NestedIn is the folder, relative to the project at root with slashes,
// of the project nested in it holding the file at rel, or "" when the
// file is root's own. A scan of root leaves that folder out, as a
// project of its own.
func (t Tree) NestedIn(root, rel string) string {
	dirs := strings.Split(rel, "/")
	if len(dirs) < 2 || !nestable(rel) {
		return ""
	}
	for i := range len(dirs) - 1 {
		if dir := strings.Join(dirs[:i+1], "/"); t.HasProject(t.Join(root, dir)) {
			return dir
		}
	}
	return ""
}

// ParentProject is the folder of the project the project at dir is
// nested in: the nearest folder above dir holding a project, unless dir
// is not nestable in it; "" for none.
func (t Tree) ParentProject(dir string) string {
	dir = t.Abs(dir)
	if t.Dir(dir) == dir {
		return ""
	}
	for up := t.Dir(dir); ; up = t.Dir(up) {
		if t.HasProject(up) {
			if rel, ok := t.Rel(up, dir); ok && nestable(rel) {
				return up
			}
			return ""
		}
		if t.Dir(up) == up {
			return ""
		}
	}
}

// ProjectsIn is the folders of the projects nested in the project at
// root, and of those nested in them, relative to root with slashes, each
// before those nested in it, so the editor can switch between them.
func (t Tree) ProjectsIn(root string) []string {
	var out []string
	seen := 0
	var in func(dir, prefix string)
	in = func(dir, prefix string) {
		var found []string
		t.walk(dir, func(p string, d fs.DirEntry, err error) error {
			if seen++; seen > scanLimit {
				return fs.SkipAll
			}
			if p == dir || err != nil || !d.IsDir() {
				return nil
			}
			rel, _ := t.Rel(dir, p)
			if !nestable(rel) {
				return fs.SkipDir
			}
			if t.HasProject(p) {
				found = append(found, rel)
				return fs.SkipDir
			}
			return nil
		})
		for _, rel := range found {
			out = append(out, prefix+rel)
			in(t.Join(dir, rel), prefix+rel+"/")
		}
	}
	in(root, "")
	return out
}

// ProjectHolding is the folder, relative to the project at root with
// slashes, of the project holding the file at path: "" for root's own,
// or that of a project nested in it, however deep; false when path is
// outside root.
func (t Tree) ProjectHolding(root, path string) (string, bool) {
	rel, ok := t.Rel(root, path)
	if !ok || rel == "" || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	var out string
	for {
		sub := t.NestedIn(root, rel)
		if sub == "" {
			return out, true
		}
		if out != "" {
			out += "/"
		}
		out += sub
		root = t.JoinRel(root, sub)
		rel = strings.TrimPrefix(rel, sub+"/")
	}
}

// designRoot is the design folder holding the outermost project top and
// the repository folder above it, when top is that design folder or a
// platform folder directly inside it and the repository folder holds no
// project of its own and lies within t.Bound.
func (t Tree) designRoot(top string) (design, repo string, ok bool) {
	top = t.Abs(top)
	var d string
	switch {
	case t.Base(top) == designDir:
		d = top
	case t.Base(t.Dir(top)) == designDir && nestable(t.Base(top)):
		d = t.Dir(top)
	default:
		return "", "", false
	}
	repo = t.Dir(d)
	if repo == d || !t.within(repo) || t.HasProject(repo) {
		return "", "", false
	}
	return d, repo, true
}
