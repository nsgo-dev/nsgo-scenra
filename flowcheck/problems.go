package flowcheck

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

// File is a Scenra file of a project to check: its path relative
// to the project with slashes, its content and why its latest version
// does not parse.
type File struct {
	Path    string
	Content flowfile.File
	Broken  string
}

// ReadFile is the Scenra file en a scan of the project at root in t
// found, read again.
func ReadFile(t flowproject.Tree, root string, en flowproject.Entry) File {
	out := File{Path: en.Path}
	if f, err := t.ReadFlow(t.JoinRel(root, en.Path)); err != nil {
		out.Broken = err.Error()
	} else {
		out.Content = f
	}
	return out
}

// Nesting tells of the project root's is nested in, and of those nested
// in it, as a project draws what it lacks of its own from the one it is
// nested in.
func Nesting(root string, nested []string) string {
	var b strings.Builder
	if up := flowproject.Disk.ParentProject(root); up != "" {
		fmt.Fprintf(&b, "Its project is nested in the project in %s, whose components, views, pictures, messages and variables it draws where it has none of its own.\n", up)
		var own []string
		for _, name := range append(slices.Clone(flowproject.OwnFolders), flowfile.VariablesFile) {
			if _, err := os.Stat(filepath.Join(root, name)); err == nil {
				own = append(own, name)
			}
		}
		if len(own) > 0 {
			fmt.Fprintf(&b, "A nested project keeps only its screens at its top: move its %s into those at the top of %s, which it shares.\n", strings.Join(own, ", "), up)
		}
	}
	if len(nested) > 0 {
		fmt.Fprintf(&b, "Projects nested in it, in their own folders, which the user switches to apart and which draw from it the components, views, pictures, messages and variables they lack: %s.\n", strings.Join(nested, ", "))
	}
	return b.String()
}

// Problems tells the problems of the Scenra files of a project, files,
// whose components are parts and pictures pics, a section each: those
// of the files keep says, though every file counts in finding them, or
// nothing when they have none. The designs of shared not among files,
// the views of the projects it is nested in and the screens of those
// nested in it, are taps' and in='s too.
func Problems(files []File, parts flowproject.Components, pics flowproject.Assets, shared flowproject.Designs, keep func(File) bool) string {
	var b strings.Builder
	section := func(title string, line func(f File) []string) {
		var lines []string
		for _, f := range files {
			if keep(f) {
				lines = append(lines, line(f)...)
			}
		}
		if len(lines) > 0 {
			b.WriteString(title + "\n")
			for _, l := range lines {
				b.WriteString("- " + l + "\n")
			}
		}
	}
	// opens are what taps open: a file of designs by its name, and each
	// of its designs with an ID by the name, # and the ID.
	var opens []string
	for _, f := range files {
		if name, ok := flowproject.DesignName(f.Path); ok && f.Content.Kind != flowfile.Chart {
			opens = append(opens, name)
			for _, s := range f.Content.Screens {
				if s.ID != "" {
					opens = append(opens, name+"#"+s.ID)
				}
			}
		}
	}
	docs := flowproject.Designs{}
	for _, f := range files {
		if name, ok := flowproject.DesignName(f.Path); ok && f.Content.Kind == flowfile.Design {
			if _, taken := docs[name]; !taken || !strings.Contains(f.Path, "/") {
				docs[name] = f.Content
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(shared)) {
		if _, taken := docs[name]; taken {
			continue
		}
		docs[name] = shared[name]
		opens = append(opens, name)
		for _, s := range shared[name].Screens {
			if s.ID != "" {
				opens = append(opens, name+"#"+s.ID)
			}
		}
	}
	section("Taps that lead nowhere:", func(f File) []string {
		var out []string
		for _, p := range tapProblems(f.Content, flowproject.NameOf(f.Path), opens, docs, parts) {
			out = append(out, f.Path+": "+p)
		}
		return out
	})
	section(fmt.Sprintf("Files in folders, which the editor does not show; keep the windows and screens the app opens at the top of the folder, the views filling their outlets in %s/, flows in %s/ and components in %s/, and group designs and components with their names, such as name=\"Orders/Detail\":", flowproject.ViewsDir, flowproject.FlowsDir, flowfile.ComponentsDir), func(f File) []string {
		if flowproject.InLayout(f.Path) {
			return nil
		}
		return []string{f.Path}
	})
	section(fmt.Sprintf("Flows outside %s/, and designs in it, which the editor lists with the wrong kind; keep every flow in %s/ and every design at the top or in %s/:", flowproject.FlowsDir, flowproject.FlowsDir, flowproject.ViewsDir), func(f File) []string {
		if flowproject.IsFlowFile(f.Path) == (f.Content.Kind == flowfile.Chart) || f.Content.Kind == "" || !flowproject.InLayout(f.Path) {
			return nil
		}
		return []string{f.Path}
	})
	section(fmt.Sprintf("Designs filling outlets at the top, and designs in %s/ filling none; keep the designs with in= in %s/ and the windows and screens the app opens at the top, so the top lists only those:", flowproject.ViewsDir, flowproject.ViewsDir), func(f File) []string {
		if f.Content.Kind != flowfile.Design || !flowproject.InLayout(f.Path) || strings.Contains(f.Path, "/") && !flowproject.IsViewFile(f.Path) {
			return nil
		}
		// A file's first design says what it is; the others may fill its
		// outlets.
		if fills := len(f.Content.Screens) > 0 && f.Content.Screens[0].In != ""; fills == flowproject.IsViewFile(f.Path) {
			return nil
		}
		return []string{f.Path}
	})
	section("Views named as designs at the top, which taps and in= never reach, as they name the one at the top; rename one:", func(f File) []string {
		name, ok := flowproject.DesignName(f.Path)
		if !ok || !flowproject.IsViewFile(f.Path) || !slices.ContainsFunc(files, func(o File) bool { return o.Path == flowfile.DesignPath(name) }) {
			return nil
		}
		return []string{f.Path}
	})
	section("Names of groups in groups, which the editor shows ungrouped, as groups do not nest; keep one / in a name:", func(f File) []string {
		if name := f.Content.Title(); nestedGroups(name) && !flowproject.IsFlowFile(f.Path) {
			return []string{fmt.Sprintf("%s: name=%q", f.Path, name)}
		}
		return nil
	})
	section("Files that do not parse, which the editor shows as they last parsed, if ever:", func(f File) []string {
		if f.Broken == "" {
			return nil
		}
		return []string{f.Path + ": " + f.Broken}
	})
	section("Components that are missing or used in a loop, and what uses change or fill in them that is not there:", func(f File) []string {
		self, _ := flowfile.ComponentName(f.Path)
		var out []string
		for _, s := range f.Content.Screens {
			for _, p := range componentProblems(s, self, parts) {
				out = append(out, f.Path+": "+p)
			}
		}
		if f.Content.Kind == flowfile.Component && self == "" && flowproject.InLayout(f.Path) {
			out = append(out, fmt.Sprintf("%s: a component outside %s/, which nothing can use", f.Path, flowfile.ComponentsDir))
		}
		return out
	})
	section("Outlets that in= cannot fill, and outlets of one name:", func(f File) []string {
		var out []string
		for _, p := range outletProblems(f.Content, flowproject.NameOf(f.Path), docs) {
			out = append(out, f.Path+": "+p)
		}
		return out
	})
	section("Pictures, clips and 3D models that images, videos and models cannot show:", func(f File) []string {
		var out []string
		for _, s := range f.Content.Screens {
			for _, p := range imageProblems(s.UI, pics) {
				out = append(out, f.Path+": "+p)
			}
		}
		return out
	})
	section("Names and texts naming messages the catalogs lack:", func(f File) []string {
		var keys [][]string
		for _, s := range f.Content.Screens {
			keys = append(keys, screenKeys(s))
		}
		for _, d := range f.Content.Flows {
			keys = append(keys, []string{d.Key})
		}
		var out []string
		for _, k := range keys {
			for _, p := range keyProblems(slices.DeleteFunc(k, func(s string) bool { return s == "" }), pics) {
				out = append(out, f.Path+": "+p)
			}
		}
		return out
	})
	if lines := localeProblems(pics); len(lines) > 0 {
		b.WriteString(fmt.Sprintf("Catalogs of %s/ the editor cannot read:\n", flowfile.LocalesDir))
		for _, l := range lines {
			b.WriteString("- " + l + "\n")
		}
	}
	if lines := variableProblems(pics); len(lines) > 0 {
		b.WriteString(fmt.Sprintf("Variables of %s that do not work out:\n", flowfile.VariablesFile))
		for _, l := range lines {
			b.WriteString("- " + l + "\n")
		}
	}
	section("Modes that are not there:", func(f File) []string {
		var out []string
		for _, words := range modeWords(f.Content) {
			for _, p := range pics.Variables().ModeProblems(words) {
				if !slices.Contains(out, f.Path+": "+p) {
					out = append(out, f.Path+": "+p)
				}
			}
		}
		return out
	})
	section("Classes that draw nothing:", func(f File) []string {
		var classes []string
		for _, s := range f.Content.Screens {
			for _, c := range unknownClasses(s, pics.Variables()) {
				if !slices.Contains(classes, c) {
					classes = append(classes, c)
				}
			}
		}
		if len(classes) > 0 {
			return []string{f.Path + ": " + strings.Join(classes, ", ")}
		}
		return nil
	})
	section("Suggestions, which change nothing drawn:", func(f File) []string {
		self, _ := flowfile.ComponentName(f.Path)
		var out []string
		for _, s := range f.Content.Screens {
			flowfile.Walk(s.UI, func(el flowfile.Element) {
				if part, ok := parts[el.Text]; ok && el.Kind == "use" && el.Text != self {
					for _, h := range flowfile.VariantHints(el, part) {
						out = append(out, f.Path+": "+h)
					}
				}
			})
		}
		return out
	})
	return b.String()
}

// nestedGroups says name puts its file in a group of a group, which no
// list shows.
func nestedGroups(name string) bool { return strings.Count(name, "/") > 1 }

// tapProblems are the taps of the elements of f, named self, and those
// its uses give the elements of their components, that lead nowhere:
// those opening or closing none of designs, and in a design those
// closing a design it does not show in, by the in= of the designs of ds,
// or showing a panel neither it nor the components it uses has. A
// component's tabs may show the panels of the designs using it.
func tapProblems(f flowfile.File, self string, designs []string, ds flowproject.Designs, parts flowproject.Components) []string {
	var out []string
	for i, s := range f.Screens {
		// in are the designs this one shows in, itself first.
		in := []flowproject.Place{{Name: self, Index: i}}
		if f.Kind == flowfile.Design {
			hops, _ := ds.Hosts(flowproject.Place{Name: self, Index: i})
			for _, h := range hops {
				in = append(in, h.Place)
			}
		}
		panels := map[string]bool{}
		drawn(s.UI, parts, func(el flowfile.Element) {
			if name := el.Attr("panel"); name != "" {
				panels[name] = true
			}
		})
		check := func(key string, t flowfile.Tap) {
			file, id := t.Opens()
			if file == "" {
				file = self
			}
			to := file
			if id != "" {
				to += "#" + id
			}
			names := t.Action == flowfile.TapOpen || t.Action == flowfile.TapClose && t.Target != "" && t.Target != flowfile.Window
			switch {
			case names && !slices.Contains(designs, file):
				out = append(out, fmt.Sprintf("%s %q: there is no design %s, at the top or in %s/", key, t.String(), file, flowproject.ViewsDir))
			case names && !slices.Contains(designs, to):
				out = append(out, fmt.Sprintf("%s %q: %s has no design %s", key, t.String(), file, id))
			case names && t.Action == flowfile.TapClose && f.Kind == flowfile.Design:
				at, _ := ds[file].Screen(id)
				if !slices.Contains(in, flowproject.Place{Name: file, Index: at}) {
					var titles []string
					for _, p := range in {
						titles = append(titles, ds.Title(p))
					}
					out = append(out, fmt.Sprintf("%s %q: close names a design this one does not show in; it shows in %s, by their in=", key, t.String(), strings.Join(titles, ", ")))
				}
			case t.Action == flowfile.TapTab && f.Kind == flowfile.Design && !panels[t.Target]:
				out = append(out, fmt.Sprintf("%s %q: no element has panel=%s", key, t.String(), t.Target))
			}
		}
		flowfile.Walk(s.UI, func(el flowfile.Element) {
			if t, ok := el.Tap(); ok {
				check("tap", t)
			}
			for _, o := range el.Overrides() {
				if t, err := flowfile.ParseTap(o.Value); o.Attr == "tap" && err == nil {
					check(o.Key(), t)
				}
			}
		})
	}
	return out
}

// drawn runs fn on els, the elements they hold and those of the
// components they use, as the uses change them.
func drawn(els []flowfile.Element, parts flowproject.Components, fn func(flowfile.Element)) {
	var visit func(els []flowfile.Element, using []string)
	visit = func(els []flowfile.Element, using []string) {
		flowfile.Walk(els, func(el flowfile.Element) {
			fn(el)
			if part, ok := parts[el.Text]; ok && el.Kind == "use" && !slices.Contains(using, el.Text) {
				visit(flowfile.Instance(el, part), append(slices.Clone(using), el.Text))
			}
		})
	}
	visit(els, nil)
}

// componentProblems are what is wrong with the components the design s
// uses: those missing from the folder, those used inside themselves,
// directly or through others, the fills of slots they do not have and
// what uses change in them that is not there. self is the name of the
// component s is, "" for a design, whose slots and variants are checked
// too.
func componentProblems(s flowfile.Screen, self string, parts flowproject.Components) []string {
	els := s.UI
	var out []string
	// loop is the chain of uses from name back to a component of using,
	// nil when there is none.
	var loop func(name string, using []string) []string
	loop = func(name string, using []string) []string {
		using = append(slices.Clone(using), name)
		if slices.Index(using, name) < len(using)-1 {
			return using[slices.Index(using, name):]
		}
		for _, n := range flowfile.Uses(parts[name].UI) {
			if chain := loop(n, using); chain != nil {
				return chain
			}
		}
		return nil
	}
	var using []string
	if self != "" {
		using = []string{self}
		out = append(out, flowfile.SlotProblems(els)...)
	}
	for _, name := range flowfile.Uses(els) {
		if _, ok := parts[name]; !ok {
			out = append(out, fmt.Sprintf("use %q: there is no %s, nor a design of that name", name, flowfile.ComponentPath(name)))
		} else if chain := loop(name, using); chain != nil {
			out = append(out, fmt.Sprintf("use %q: components use each other in a loop, %s; take a use out of it", name, strings.Join(chain, " uses ")))
		}
	}
	find := parts.Find
	if self != "" {
		find = func(name string) (flowfile.Part, bool) {
			if name == self {
				return flowfile.Part{UI: els, Variants: s.Variants}, true
			}
			return parts.Find(name)
		}
	}
	flowfile.Walk(els, func(el flowfile.Element) {
		if el.Kind == "use" {
			out = append(out, flowfile.FillProblems(el, find)...)
			out = append(out, flowfile.OverrideProblems(el, find)...)
		}
	})
	if self != "" {
		out = append(out, flowfile.VariantProblems(s, self, find)...)
	}
	return out
}

// outletProblems are what is wrong with the outlets of the designs of f,
// named name, and those their in= names, found in ds.
func outletProblems(f flowfile.File, name string, ds flowproject.Designs) []string {
	if f.Kind != flowfile.Design {
		return nil
	}
	var out []string
	for i, s := range f.Screens {
		out = append(out, flowfile.OutletProblems(s.UI)...)
		if s.In == "" && i > 0 {
			continue
		}
		if _, msg := ds.Hosts(flowproject.Place{Name: name, Index: i}); msg != "" && !slices.Contains(out, msg) {
			out = append(out, msg)
		}
	}
	return out
}

// imageProblems are what is wrong with the pictures, clips and 3D models the images, videos and models of els, and the uses changing theirs, name in the folder: those outside the assets folder or of a kind it does not show, and those missing.
func imageProblems(els []flowfile.Element, pics flowproject.Assets) []string {
	var out []string
	for _, src := range flowfile.Images(els) {
		p, ok := flowfile.AssetPath(src)
		switch {
		case !ok:
		case !flowfile.IsAsset(p):
			out = append(out, fmt.Sprintf("src %q: put the picture in %s/, as a file ending in %s, and name it there", src, flowfile.AssetsDir, strings.Join(flowfile.AssetExts, ", ")))
		case !pics[p].Present():
			out = append(out, fmt.Sprintf("src %q: there is no %s", src, p))
		}
	}
	for _, src := range flowfile.Videos(els) {
		p, ok := flowfile.AssetPath(src)
		_, there := pics[p]
		switch {
		case !ok || !flowfile.IsVideo(p):
			out = append(out, fmt.Sprintf("video src %q: put the clip in %s/, as a file ending in %s, and name it there", src, flowfile.AssetsDir, strings.Join(flowfile.VideoExts, ", ")))
		case !there:
			out = append(out, fmt.Sprintf("video src %q: there is no %s", src, p))
		}
	}
	for _, src := range flowfile.Models(els) {
		p, ok := flowfile.AssetPath(src)
		_, there := pics[p]
		switch {
		case !ok || !flowfile.IsModel(p):
			out = append(out, fmt.Sprintf("model src %q: put the model in %s/, as a file ending in %s, and name it there", src, flowfile.AssetsDir, strings.Join(flowfile.ModelExts, ", ")))
		case !there:
			out = append(out, fmt.Sprintf("model src %q: there is no %s", src, p))
		}
	}
	for _, anim := range flowfile.ModelAnims(els) {
		p, ok := flowfile.AssetPath(anim)
		_, there := pics[p]
		switch {
		case !ok || !flowfile.IsCutscene(p):
			out = append(out, fmt.Sprintf("model anim %q: put the cutscene in %s/, as a file ending in %s, and name it there", anim, flowfile.AssetsDir, strings.Join(flowfile.CutsceneExts, ", ")))
		case !there:
			out = append(out, fmt.Sprintf("model anim %q: there is no %s", anim, p))
		}
	}
	return out
}

// screenKeys are the message keys a design or component names: its own,
// naming it, and those of its elements and variants.
func screenKeys(s flowfile.Screen) []string {
	all := s.UI
	for _, v := range s.Variants {
		all = append(all, v.Use(""))
	}
	keys := flowfile.Keys(all)
	if s.Key != "" && !slices.Contains(keys, s.Key) {
		keys = append([]string{s.Key}, keys...)
	}
	return keys
}

// keyProblems are what is wrong with the message keys a file names: keys
// of a project without catalogs, and keys some catalog lacks.
func keyProblems(keys []string, pics flowproject.Assets) []string {
	if len(keys) == 0 {
		return nil
	}
	langs := pics.Languages()
	if len(langs) == 0 {
		return []string{fmt.Sprintf("key=%s: there are no catalogs; write the messages in %s, such as %s", strings.Join(keys, ", key="), flowfile.LocalesDir+"/", flowproject.LocalePath(flowproject.LocaleSource))}
	}
	var out []string
	for _, key := range keys {
		var lacking []string
		for _, lang := range langs {
			if _, ok := pics.Messages(lang)[key]; !ok {
				lacking = append(lacking, flowproject.LocalePath(lang))
			}
		}
		if len(lacking) > 0 {
			out = append(out, fmt.Sprintf("key=%s: no message in %s", key, strings.Join(lacking, ", ")))
		}
	}
	return out
}

// localeProblems are what is wrong with the catalogs of a project's
// locales folder: names that are no language and files that do not read.
func localeProblems(pics flowproject.Assets) []string {
	var out []string
	for _, p := range slices.Sorted(maps.Keys(pics)) {
		if !flowfile.IsLocale(p) {
			continue
		}
		if _, ok := flowfile.LocaleLanguage(p); !ok {
			out = append(out, flowfile.LocaleProblem(p))
		} else if err := pics[p].Err; err != "" {
			out = append(out, p+": "+err)
		}
	}
	return out
}

// variableProblems are what is wrong with the project's variables: a
// file that does not read, or values that do not work out in some modes.
func variableProblems(pics flowproject.Assets) []string {
	a, ok := pics[flowfile.VariablesFile]
	if !ok {
		return nil
	}
	if a.Err != "" {
		return []string{a.Err}
	}
	return a.Variables.Problems(ThemeColors(core.DefaultTheme(), false))
}

// modeWords are the mode= values of f: its designs', its elements', those
// uses and variants set and what they change by names.
func modeWords(f flowfile.File) []string {
	var out []string
	add := func(attrs map[string]string) {
		for _, k := range slices.Sorted(maps.Keys(attrs)) {
			if k == "mode" || strings.HasSuffix(k, ".mode") {
				out = append(out, attrs[k])
			}
		}
	}
	for _, s := range f.Screens {
		if s.Mode != "" {
			out = append(out, s.Mode)
		}
		flowfile.Walk(s.UI, func(el flowfile.Element) { add(el.Attrs) })
		for _, v := range s.Variants {
			add(v.Attrs)
		}
	}
	return out
}
