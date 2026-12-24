package flowproject

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
)

// Designs are the files of designs of the open folder, by their names,
// their file names without .scenra, as taps and in= name them.
type Designs map[string]flowfile.File

// With is ds with the file named name f, as the editor has it.
func (ds Designs) With(name string, f flowfile.File) Designs {
	out := maps.Clone(ds)
	if out == nil {
		out = Designs{}
	}
	if name != "" && f.Kind == flowfile.Design {
		out[name] = f
	}
	return out
}

// Place is a design of the folder: its file's name and its index there.
type Place struct {
	Name  string
	Index int
}

// Hop is a design holding another in an outlet: where it is and the path
// of the outlet among its elements.
type Hop struct {
	Place
	Outlet []int
}

// Hosts are the designs holding the design at p, from the one whose
// outlet it fills to one filling none, or what is wrong with them: a
// file, design or outlet in= names that is not there, or designs filling
// each other in a loop.
func (ds Designs) Hosts(p Place) ([]Hop, string) {
	var out []Hop
	seen := []Place{p}
	for {
		f, ok := ds[p.Name]
		if !ok || p.Index >= len(f.Screens) {
			return out, ""
		}
		h, ok := f.HostOf(p.Index)
		if !ok {
			return out, ""
		}
		name := h.File
		if name == "" {
			name = p.Name
		}
		hf, ok := ds[name]
		in := fmt.Sprintf("in=%q", h.String())
		if !ok {
			return nil, fmt.Sprintf("%s: there is no design %s, at the top or in %s/", in, name, ViewsDir)
		}
		i, ok := hf.Screen(h.Design)
		if !ok {
			return nil, fmt.Sprintf("%s: %s has no design %s", in, name, h.Design)
		}
		at, ok := flowfile.Outlet(hf.Screens[i].UI, h.Outlet)
		if !ok {
			return nil, fmt.Sprintf("%s: no box of %s has outlet=%s", in, ds.Title(Place{name, i}), h.Outlet)
		}
		next := Place{name, i}
		if slices.Contains(seen, next) {
			var chain []string
			for _, s := range append(seen[slices.Index(seen, next):], next) {
				chain = append(chain, ds.Title(s))
			}
			return nil, fmt.Sprintf("%s: designs fill each other in a loop, %s; take an in= out of it", in, strings.Join(chain, " in "))
		}
		seen = append(seen, next)
		out = append(out, Hop{next, at})
		p = next
	}
}

// Title names the design at p in a message as taps do: its file's name,
// with # and its ID in a file of several.
func (ds Designs) Title(p Place) string {
	f := ds[p.Name]
	if f.Several() && p.Index < len(f.Screens) {
		return p.Name + "#" + f.Screens[p.Index].ID
	}
	return p.Name
}
