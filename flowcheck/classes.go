package flowcheck

import (
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
)

// unknownClasses are the classes of a design's frame and elements, of a
// component's backdrop and of what its variants add that draw nothing,
// those naming the project's variables vars drawing.
func unknownClasses(s flowfile.Screen, vars *flowfile.Variables) []string {
	var out []string
	add := func(class string) {
		for _, c := range core.UnknownClasses(class) {
			if !slices.Contains(out, c) && !knownByVariables(c, vars) {
				out = append(out, c)
			}
		}
	}
	add(s.Class)
	for _, layer := range s.Layers() {
		add(layer)
	}
	var walk func(els []flowfile.Element)
	walk = func(els []flowfile.Element) {
		for _, el := range els {
			add(el.Attr("class"))
			walk(el.Children)
		}
	}
	walk(s.UI)
	for _, v := range s.Variants {
		for key, value := range v.Attrs {
			if key == "class" || strings.HasSuffix(key, ".class") {
				add(value)
			}
		}
	}
	return out
}

// ThemeColors gives variables the colors of theme in light or dark, so
// var(--primary) names the theme's primary.
func ThemeColors(theme *core.Theme, dark bool) func(name string) (flowfile.Value, bool) {
	p := theme.Light
	if dark {
		p = theme.Dark
	}
	return func(name string) (flowfile.Value, bool) {
		c, ok := p.Color(name)
		if !ok {
			return flowfile.Value{}, false
		}
		return flowfile.Value{Kind: flowfile.ColorValue, Color: flowfile.RGBAColor(uint32(c))}, true
	}
}

// knownByVariables says class, which NSGo's default theme does not know,
// names a variable of vars as a theme's color or token, such as bg-brand,
// text-brand-600/50 or p-(--gutter), which draws once the variables are
// the theme.
func knownByVariables(class string, vars *flowfile.Variables) bool {
	if vars == nil {
		return false
	}
	utility := class
	if i := strings.LastIndex(class, ":"); i >= 0 && !strings.Contains(class[i:], "]") {
		utility = class[i+1:]
	}
	utility = strings.Trim(utility, "!")
	for _, name := range vars.Names {
		if strings.Contains(utility, "(--"+name+")") {
			for _, stand := range []string{"(--primary)", "[1px]", "[1]"} {
				if len(core.UnknownClasses(strings.Replace(utility, "(--"+name+")", stand, 1))) == 0 {
					return true
				}
			}
		}
		base, _, _ := strings.Cut(utility, "/")
		if strings.HasSuffix(base, "-"+name) {
			stood := base[:len(base)-len(name)] + "primary" + utility[len(base):]
			if len(core.UnknownClasses(stood)) == 0 {
				return true
			}
		}
	}
	return false
}
