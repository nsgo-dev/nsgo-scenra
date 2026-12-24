package scenraview

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo-scenra/flowcheck"
	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

// location is what the user selected in a file: a node of a flow, or an
// element of a design, by their keys, "" for none.
type location struct{ node, element string }

// fileView is what the server tells of a Scenra file of the open folder:
// its content as the editor has it, what the user selected in it while it
// shows, and whether they changed it since it was saved.
type fileView struct {
	flowcheck.File
	shown   *location
	unsaved bool
}

// checkedFiles are files without what the user sees of them.
func checkedFiles(files []fileView) []flowcheck.File {
	out := make([]flowcheck.File, len(files))
	for i, f := range files {
		out[i] = f.File
	}
	return out
}

// Which notes get_view lists: all of the folder's, those of the file
// shown and the components it uses, or none, as they change seldom and
// an agent may have read them.
const (
	NotesAll  = "all"
	NotesOpen = "open"
	NotesNone = "none"
)

// view tells an agent what the user sees of the folder dir, whose
// project is root, with the projects nested in it, and the problems of its files: the file shown and what is selected in it, the
// components designs can use, the notes of the
// files notes says, the files that do not parse, the components missing
// or used in a loop, the pictures missing and the classes that draw
// nothing.
func view(dir, root string, nested []string, files []fileView, parts flowproject.Components, pics flowproject.Assets, shared flowproject.Designs, notes string) string {
	var b strings.Builder
	switch root {
	case dir:
		fmt.Fprintf(&b, "The open folder is %s; the paths below are relative to it.\n", dir)
	case flowproject.Disk.ProjectDir(dir):
		fmt.Fprintf(&b, "The open folder is %s, whose Scenra files are in %s, as it has none of its own; the paths below are relative to %[2]s.\n", dir, root)
	default:
		fmt.Fprintf(&b, "The open folder is %s; the user is looking at the project in %s, nested in the folder's own, and the paths below are relative to it.\n", dir, root)
	}
	b.WriteString(flowcheck.Nesting(root, nested))
	if len(files) == 0 {
		b.WriteString("It has no Scenra files yet.\n")
	}
	var shown *fileView
	for i := range files {
		if files[i].shown != nil {
			shown = &files[i]
		}
	}
	switch {
	case shown == nil:
		b.WriteString("The user has no file open.\n")
	case shown.Content.Kind == "":
		fmt.Fprintf(&b, "The user has %s open, which has never parsed, so the editor shows its error instead.\n", shown.Path)
	case shown.Content.Kind == flowfile.Chart:
		f := shown.Content
		fmt.Fprintf(&b, "The user has flow %s open%s.\n", shown.Path, holding(f))
		if flow, id, ok := splitNode(shown.shown.node); ok && flow < len(f.Flows) {
			fmt.Fprintf(&b, "The user has selected node %q of %s.\n", id, which(f, f.Flows[flow].ID))
		}
	default:
		f, kind := shown.Content, shown.Content.Kind
		fmt.Fprintf(&b, "The user has %s %s open%s.\n", kind, shown.Path, holding(f))
		if el, ok := elementOf(f, shown.shown.element); ok {
			screen, path, _ := splitKey(shown.shown.element)
			fmt.Fprintf(&b, "The user has selected element %s of %s:\n\n```\n%s```\n", path, which(f, f.Screens[screen].ID),
				flowfile.FormatUI([]flowfile.Element{el}))
		}
	}
	if shown != nil && shown.unsaved {
		fmt.Fprintf(&b, "The user changed %s without saving it, so the editor shows more than its file holds and reads the file again only once they save.\n", shown.Path)
	}
	var names []string
	for _, name := range slices.Sorted(maps.Keys(parts)) {
		// A component of a project root's is nested in counts too.
		if p := parts[name].Path; flowproject.IsComponentFile(strings.TrimLeft(p, "./")) {
			names = append(names, name)
		}
	}
	if len(names) > 0 {
		fmt.Fprintf(&b, "Components, which designs and components draw with use <name>: %s.\n", strings.Join(names, ", "))
	}
	section := func(title string, line func(f fileView) []string) {
		var lines []string
		for _, f := range files {
			lines = append(lines, line(f)...)
		}
		if len(lines) > 0 {
			b.WriteString(title + "\n")
			for _, l := range lines {
				b.WriteString("- " + l + "\n")
			}
		}
	}
	// remark tells of a note.
	remark := func(f fileView, c flowfile.Note) string {
		if f.Content.Several() {
			return fmt.Sprintf("%s, design %s, element %s: %q", f.Path, f.Content.Screens[c.Screen].ID, c.Path, c.Text)
		}
		return fmt.Sprintf("%s, element %s: %q", f.Path, c.Path, c.Text)
	}
	noted := notedFiles(files, shown, parts, notes)
	section("The notes on elements, which say what the designs cannot show, such as what an element does or when it changes; keep them true:", func(f fileView) []string {
		if !noted(f) {
			return nil
		}
		var out []string
		for _, n := range f.Content.Notes() {
			out = append(out, remark(f, n))
		}
		for _, n := range f.Content.UseNotes() {
			out = append(out, remark(f, flowfile.Note{Screen: n.Screen, Path: n.Path + ", its " + n.Name, Text: n.Text}))
		}
		return out
	})
	b.WriteString(flowcheck.Problems(checkedFiles(files), parts, pics, shared, func(flowcheck.File) bool { return true }))
	return b.String()
}

// notedFiles says which of files get_view lists the notes of, as notes
// says, shown being the file shown, if any: those of the components it
// uses and those they use count as its own.
func notedFiles(files []fileView, shown *fileView, parts flowproject.Components, notes string) func(fileView) bool {
	switch {
	case notes == NotesNone:
		return func(fileView) bool { return false }
	case notes != NotesOpen:
		return func(fileView) bool { return true }
	case shown == nil:
		return func(fileView) bool { return false }
	}
	paths := []string{shown.Path}
	var visit func(els []flowfile.Element)
	visit = func(els []flowfile.Element) {
		for _, name := range flowfile.Uses(els) {
			path := flowfile.PartPath(name, parts.Find)
			if part, ok := parts[name]; ok && !slices.Contains(paths, path) {
				paths = append(paths, path)
				visit(part.UI)
			}
		}
	}
	for _, s := range shown.Content.Screens {
		visit(s.UI)
	}
	return func(f fileView) bool { return slices.Contains(paths, f.Path) }
}

// holding lists the IDs of the designs or flows of a file of several.
func holding(f flowfile.File) string {
	if !f.Several() {
		return ""
	}
	var ids []string
	for _, s := range f.Screens {
		ids = append(ids, s.ID)
	}
	for _, d := range f.Flows {
		ids = append(ids, d.ID)
	}
	return fmt.Sprintf(", which holds the %ss %s", f.Kind, strings.Join(ids, ", "))
}

// which names the design or flow with id of f: by its ID in a file of
// several.
func which(f flowfile.File, id string) string {
	if f.Several() {
		return fmt.Sprintf("%s %s", f.Kind, id)
	}
	return "the " + string(f.Kind)
}
