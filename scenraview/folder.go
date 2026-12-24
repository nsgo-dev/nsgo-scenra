package scenraview

import (
	"maps"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

func sameComponents(a, b flowproject.Components) bool {
	return maps.EqualFunc(a, b, func(x, y flowfile.Part) bool {
		return x.Path == y.Path && flowfile.FormatUI(x.UI) == flowfile.FormatUI(y.UI) && slices.EqualFunc(x.Variants, y.Variants, func(v, w flowfile.Variant) bool {
			return v.ID == w.ID && maps.Equal(v.Attrs, w.Attrs)
		})
	})
}

// scanNow has the scan read the open folder now.
func (e *Editor) scanNow() {
	select {
	case e.rescan <- struct{}{}:
	default:
	}
}

// scannedFiles takes the files a scan of root, the project of the folder
// dir, found and what Git says changed in them, and opens those the
// agent made in its turn: a component only when it made nothing else, so
// the screen using it shows.
func (e *Editor) scannedFiles(dir, sub, root string, files []flowproject.Entry, nested []string, tabs []sideTab, parts flowproject.Components, docs flowproject.Designs, pics flowproject.Assets, diffs changes, first bool) {
	if e.folder.GetUntracked() != dir || e.project.GetUntracked() != sub {
		return
	}
	if tabs != nil {
		e.takeTabs(tabs)
		if e.project.GetUntracked() != sub {
			return
		}
	}
	// A project the folder only now has, or no longer has, opens no
	// files.
	first = first || root != e.root.GetUntracked()
	before := e.files.GetUntracked()
	registerFonts(e.cx, pics)
	e.cx.Batch(func() {
		e.root.Set(root)
		e.files.Set(files)
		e.nested.Set(nested)
		e.parts.Set(parts)
		e.designs.Set(docs)
		e.assets.Set(pics)
		e.changes.Set(diffs)
		e.scanned.Set(true)
	})
	e.mu.Lock()
	e.scans++
	e.mu.Unlock()
	if first || !e.a.busy() {
		return
	}
	var made []flowproject.Entry
	for _, f := range files {
		if !slices.ContainsFunc(before, func(b flowproject.Entry) bool { return b.Path == f.Path }) && f.Kind != "" && flowproject.InLayout(f.Path) {
			made = append(made, f)
		}
	}
	if slices.ContainsFunc(made, func(f flowproject.Entry) bool { return f.Kind != flowfile.Component }) {
		made = slices.DeleteFunc(made, func(f flowproject.Entry) bool { return f.Kind == flowfile.Component })
	}
	for _, f := range made {
		e.open(e.treeFor(dir).JoinRel(root, f.Path))
	}
}

// groupOf splits a file's name into the group before its slash, which
// the sidebar and the showcase list it under, and the name after it.
// Groups do not nest, so a name of several slashes, like one of none, is
// in no group.
func groupOf(name string) (group, rest string) {
	group, rest, ok := strings.Cut(name, "/")
	group, rest = strings.TrimSpace(group), strings.TrimSpace(rest)
	if !ok || group == "" || rest == "" || strings.Contains(rest, "/") {
		return "", name
	}
	return group, rest
}

// fileGroup is a group of the sidebar: its name, "" for the files in
// none, and its files.
type fileGroup struct {
	name  string
	files []flowproject.Entry
}

// groupFiles groups the designs of files, those in no group first and
// then the groups by name, each holding its files by the names they
// show.
func groupFiles(files []flowproject.Entry) []fileGroup {
	groups := map[string][]flowproject.Entry{}
	for _, f := range files {
		g, _ := groupOf(f.Title())
		groups[g] = append(groups[g], f)
	}
	names := slices.SortedFunc(maps.Keys(groups), byName)
	out := make([]fileGroup, 0, len(names))
	for _, g := range names {
		list := groups[g]
		slices.SortFunc(list, func(a, b flowproject.Entry) int {
			_, na := groupOf(a.Title())
			_, nb := groupOf(b.Title())
			if c := byName(na, nb); c != 0 {
				return c
			}
			return strings.Compare(a.Path, b.Path)
		})
		out = append(out, fileGroup{g, list})
	}
	return out
}

// flowEntries are the files of the flows folder among files, by the
// names they show, whole, as flows are in no group.
func flowEntries(files []flowproject.Entry) []flowproject.Entry {
	return entriesOf(files, flowproject.IsFlowFile)
}

// viewEntries are the files of the views folder among files, by the
// names they show, whole, as the views are one group.
func viewEntries(files []flowproject.Entry) []flowproject.Entry {
	return entriesOf(files, flowproject.IsViewFile)
}

// entriesOf are the files among files that of says are its, by the
// names they show.
func entriesOf(files []flowproject.Entry, of func(string) bool) []flowproject.Entry {
	var out []flowproject.Entry
	for _, f := range files {
		if of(f.Path) {
			out = append(out, f)
		}
	}
	slices.SortFunc(out, func(a, b flowproject.Entry) int {
		if c := byName(a.Title(), b.Title()); c != 0 {
			return c
		}
		return strings.Compare(a.Path, b.Path)
	})
	return out
}

// byName orders names regardless of case, and then by case.
func byName(a, b string) int {
	if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}
