// Package flowproject reads Scenra projects, from the disk or from files a
// host gives: the Scenra files of a folder, the projects nested in it and
// the components, views, pictures, messages and variables they share. It
// never imports NSGo, so programs without a window can use it, such as a
// server giving the files of a project to a machine that draws them.
package flowproject

import (
	pathpkg "path"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
)

// FlowsDir is the folder of a project's flows, at its top and without
// folders of its own; each is a workflow of its own, named for what it
// does rather than for a screen.
const FlowsDir = "flows"

// ViewsDir is the folder of a project's views, the designs that only
// fill other designs' outlets, such as a settings window's pages, at its
// top and without folders of its own. Keeping them apart leaves the
// designs at the top to the windows and screens the app opens, where
// the views play.
const ViewsDir = "views"

// designDir is the folder of a project kept beside other work, such as
// an app's code, which the editor opens when the folder has no project of
// its own.
const designDir = "design"

// OwnFolders are the folders at a project's top holding what is its own,
// which never hold a project nested in it.
var OwnFolders = []string{FlowsDir, ViewsDir, flowfile.ComponentsDir, flowfile.AssetsDir, flowfile.LocalesDir}

// ProjectOf is the folder an editor opens for the Scenra file at path,
// that of its project: the one holding it, or that folder's parent when
// it is the project's flows, views or components folder.
func ProjectOf(path string) string { return Disk.ProjectOf(path) }

// IsFlowFile says the file at path, relative to the open folder with
// slashes, is a file of the flows folder, which the sidebar keeps at its
// top.
func IsFlowFile(path string) bool { return isFileOf(path, FlowsDir) }

// IsViewFile says the file at path, relative to the open folder with
// slashes, is a file of the views folder.
func IsViewFile(path string) bool { return isFileOf(path, ViewsDir) }

// isFileOf says the file at path is a Scenra file directly in the
// folder dir at the top of the open folder.
func isFileOf(path, dir string) bool {
	rest, ok := strings.CutPrefix(pathpkg.Clean(path), dir+"/")
	name, scenra := strings.CutSuffix(rest, ".scenra")
	return ok && scenra && name != "" && !strings.Contains(name, "/")
}

// IsComponentFile says the file at path names a component, which the
// showcase shows instead of the tree.
func IsComponentFile(path string) bool {
	_, ok := flowfile.ComponentName(path)
	return ok
}

// InLayout says the Scenra file at path, relative to the open folder with
// slashes, is where a project keeps its files: a design at the folder's
// top, a view in its views folder, a flow in its flows folder or a
// component in its components folder. The editor shows only those, and
// the server tells agents to move the others.
func InLayout(path string) bool {
	return !strings.Contains(path, "/") || IsFlowFile(path) || IsViewFile(path) || IsComponentFile(path)
}

// DesignName is the name taps and in= give the file of designs at
// path, relative to the open folder with slashes: its file name without
// .scenra, whether at the top or in the views folder, so moving a design
// between them breaks nothing.
func DesignName(path string) (string, bool) {
	if strings.Contains(path, "/") && !IsViewFile(path) {
		return "", false
	}
	return BaseName(path), true
}

// NameOf is the name of the file at path in messages and the player:
// a design's name, or else its path without .scenra.
func NameOf(path string) string {
	if name, ok := DesignName(path); ok {
		return name
	}
	return strings.TrimSuffix(path, ".scenra")
}

// ViewPath is the path of the view named name, relative to the open
// folder, with slashes.
func ViewPath(name string) string { return ViewsDir + "/" + name + ".scenra" }

// BaseName is the name of the file at path without its folder and
// extension.
func BaseName(path string) string {
	return strings.TrimSuffix(pathpkg.Base(path), ".scenra")
}

// Skipped says a scan leaves out the folder or file named name: hidden
// ones and installed packages.
func Skipped(name string) bool { return strings.HasPrefix(name, ".") || name == "node_modules" }

// nestable says the folder at rel, relative to a project with slashes,
// would be a project nested in it if it held one: a folder in none of
// the project's own and none a scan leaves out.
func nestable(rel string) bool {
	names := strings.Split(rel, "/")
	return !slices.Contains(OwnFolders, names[0]) && !slices.ContainsFunc(names, Skipped)
}
