package scenraview

import (
	"maps"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

func sameDesigns(a, b flowproject.Designs) bool {
	return maps.EqualFunc(a, b, func(x, y flowfile.File) bool { return x.Format() == y.Format() })
}

// route is what the outlets of hops show so the design d shows in the
// one of hops[0], keyed from prefix, the key the element at the top of
// hops[top] is drawn under: each outlet from hops[top] down by its key,
// in order, and the design it shows.
func route(hops []flowproject.Hop, top int, prefix string, d flowproject.Place) []filled {
	var out []filled
	key := prefix
	for m := top; m >= 0; m-- {
		key += flowfile.FormatPath(hops[m].Outlet)
		shows := d
		if m > 0 {
			shows = hops[m-1].Place
		}
		out = append(out, filled{key, shows})
		key += outletSep
	}
	return out
}

// filled is the design an outlet shows, by the outlet's key.
type filled struct {
	key string
	flowproject.Place
}

// outletSep joins the key of an outlet and the paths of the elements of
// the design it shows.
const outletSep = "|"

// fills are the designs the outlets of the designs played show, by the
// outlets' keys, the latest last, which closing returns from.
type fills map[string][]flowproject.Place

func sameFills(a, b fills) bool { return maps.EqualFunc(a, b, slices.Equal[[]flowproject.Place]) }

// show has the outlets show what steps lead to, keeping what each showed
// before to return to, and dropping what the outlets inside the ones
// changing showed.
func (fs fills) show(steps []filled) fills {
	out := maps.Clone(fs)
	if out == nil {
		out = fills{}
	}
	for _, s := range steps {
		stack := out[s.key]
		if n := len(stack); n > 0 && stack[n-1] == s.Place {
			continue
		}
		out.drop(s.key + outletSep)
		out[s.key] = append(slices.Clone(stack), s.Place)
	}
	return out
}

// drop forgets what the outlets whose keys start with prefix show.
func (fs fills) drop(prefix string) {
	for key := range fs {
		if strings.HasPrefix(key, prefix) {
			delete(fs, key)
		}
	}
}

// top is the design the outlet at key shows, none for its own elements.
func (fs fills) top(key string) (flowproject.Place, bool) {
	stack := fs[key]
	if len(stack) == 0 {
		return flowproject.Place{}, false
	}
	return stack[len(stack)-1], true
}

// fillOf is what the outlet at key shows, by fs, drawn from ds: the
// elements of the design, with its taps naming its file.
func fillOf(fs fills, ds flowproject.Designs, key string) ([]flowfile.Element, bool) {
	p, ok := fs.top(key)
	if !ok {
		return nil, false
	}
	f, ok := ds[p.Name]
	if !ok || p.Index >= len(f.Screens) {
		return nil, false
	}
	return flowfile.InFile(f.Screens[p.Index].UI, p.Name), true
}

// hosting is where a design filling an outlet is drawn: the size the
// outlet lays out at, none when it does not, and the device of the
// design at the top holding it.
type hosting struct {
	size   core.Size
	device string
	// look is the classes of the outlet that shape its box, which the
	// design's frame takes in place of the device's.
	look string
}

// outletLook is what of class, an outlet's, shapes its box rather than
// lays it out: its background, border, corners and shadow.
func outletLook(class string) string {
	var out []string
	for _, c := range strings.Fields(class) {
		u := c[strings.LastIndex(c, ":")+1:]
		for _, prefix := range []string{"bg-", "border", "rounded", "shadow", "ring"} {
			if strings.HasPrefix(u, prefix) {
				out = append(out, c)
				break
			}
		}
	}
	return strings.Join(out, " ")
}

// sizeOf is the size the design of f at i is drawn at: the one it sets,
// or else the outlet's it fills, as hosted measured it, or else its
// device's.
func sizeOf(f flowfile.File, i int, hosted map[int]hosting) (w, h int) {
	w, h = f.Size(i)
	host, ok := hosted[i]
	if _, in := f.HostOf(i); !in || !ok || host.size == (core.Size{}) {
		return w, h
	}
	if f.Screens[i].Width == 0 {
		w = int(host.size.Width + 0.5)
	}
	if f.Screens[i].Height == 0 {
		h = int(host.size.Height + 0.5)
	}
	return w, h
}

// composed is the design at the top of hops, with what its outlets show
// so d shows in the one of hops[0], drawn as the design at index 0 of a
// file of it alone, and the key of the outlet showing d.
func composed(ds flowproject.Designs, hops []flowproject.Hop, d flowproject.Place) (flowfile.File, fills, string) {
	top := hops[len(hops)-1]
	f := ds[top.Name]
	steps := route(hops, len(hops)-1, screenPrefix(0), d)
	one := flowfile.File{Kind: flowfile.Design, Screens: []flowfile.Screen{f.Screens[top.Index]}}
	one.Screens[0].UI = flowfile.InFile(one.Screens[0].UI, top.Name)
	return one, fills{}.show(steps), steps[len(steps)-1].key
}
