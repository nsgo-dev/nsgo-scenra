package flowproject

import (
	"io/fs"
	"os"
	pathpkg "path"
	"path/filepath"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
)

// Tree is where a scan reads a project's files: the local disk, or
// files, whose paths have slashes, as a host gives Still the files of a
// project kept elsewhere.
type Tree struct {
	Files fs.FS
	// Bound, when set, is the opened folder a design project's asset
	// inheritance may not escape.
	Bound string
	// found, when set, hears of the Scenra file that shows a folder
	// holds a project, so ProjectFiles keeps what tells a scan where the
	// projects are.
	found func(p string)
}

// Disk is the local disk, the zero Tree.
var Disk Tree

// Join joins elem as a path of t.
func (t Tree) Join(elem ...string) string {
	if t.Files == nil {
		return filepath.Join(elem...)
	}
	return pathpkg.Join(elem...)
}

// JoinRel is the path of the file at rel, with slashes, in the folder base.
func (t Tree) JoinRel(base, rel string) string {
	if t.Files == nil {
		return filepath.Join(base, filepath.FromSlash(rel))
	}
	return pathpkg.Join(base, rel)
}

// Dir is the folder holding p.
func (t Tree) Dir(p string) string {
	if t.Files == nil {
		return filepath.Dir(p)
	}
	return pathpkg.Dir(p)
}

// Base is the name of p without its folder.
func (t Tree) Base(p string) string {
	if t.Files == nil {
		return filepath.Base(p)
	}
	return pathpkg.Base(p)
}

// Abs is p made absolute on the disk, and cleaned in files, whose paths
// start at their top.
func (t Tree) Abs(p string) string {
	if t.Files == nil {
		if abs, err := filepath.Abs(p); err == nil {
			return abs
		}
		return p
	}
	return pathpkg.Clean(filepath.ToSlash(p))
}

// Rel is p relative to base, with slashes.
func (t Tree) Rel(base, p string) (string, bool) {
	if t.Files == nil {
		rel, err := filepath.Rel(base, p)
		return filepath.ToSlash(rel), err == nil
	}
	split := func(p string) []string {
		if p = pathpkg.Clean(p); p == "." {
			return nil
		}
		return strings.Split(p, "/")
	}
	from, to := split(base), split(p)
	for len(from) > 0 && len(to) > 0 && from[0] == to[0] {
		from, to = from[1:], to[1:]
	}
	if len(from) > 0 && from[0] == ".." {
		return "", false
	}
	var out []string
	for range from {
		out = append(out, "..")
	}
	out = append(out, to...)
	if len(out) == 0 {
		return ".", true
	}
	return pathpkg.Join(out...), true
}

// within says p lies inside t.Bound, or anywhere when t.Bound is empty.
func (t Tree) within(p string) bool {
	if t.Bound == "" {
		return true
	}
	rel, ok := t.Rel(t.Abs(t.Bound), t.Abs(p))
	return ok && rel != ".." && !strings.HasPrefix(rel, "../")
}

// Stamp tells a file's versions apart.
type Stamp struct {
	Size int64
	Mod  time.Time
}

// StatInfo describes the file or folder at p.
func (t Tree) StatInfo(p string) (fs.FileInfo, error) {
	if t.Files == nil {
		return os.Stat(p)
	}
	return fs.Stat(t.Files, p)
}

// Stat is the version of the file at p, and whether it is there.
func (t Tree) Stat(p string) (Stamp, bool) {
	info, err := t.StatInfo(p)
	if err != nil {
		return Stamp{}, false
	}
	return Stamp{info.Size(), info.ModTime()}, true
}

// Exists says there is a file or folder at p.
func (t Tree) Exists(p string) bool {
	_, ok := t.Stat(p)
	return ok
}

func (t Tree) isDir(p string) bool {
	info, err := t.StatInfo(p)
	return err == nil && info.IsDir()
}

// FileExists says there is a file at p.
func (t Tree) FileExists(p string) bool {
	info, err := t.StatInfo(p)
	return err == nil && !info.IsDir()
}

// ReadDir lists the folder at p.
func (t Tree) ReadDir(p string) ([]fs.DirEntry, error) {
	if t.Files == nil {
		return os.ReadDir(p)
	}
	return fs.ReadDir(t.Files, p)
}

// ReadFile reads the file at p.
func (t Tree) ReadFile(p string) ([]byte, error) {
	if t.Files == nil {
		return os.ReadFile(p)
	}
	return fs.ReadFile(t.Files, p)
}

// ReadFlow reads the Scenra file at p.
func (t Tree) ReadFlow(p string) (flowfile.File, error) {
	data, err := t.ReadFile(p)
	if err != nil {
		return flowfile.File{}, err
	}
	return flowfile.Parse(string(data))
}

func (t Tree) walk(root string, fn fs.WalkDirFunc) {
	if t.Files == nil {
		filepath.WalkDir(root, fn)
		return
	}
	fs.WalkDir(t.Files, root, fn)
}

// RealPath is path made absolute with its links resolved, as far as it exists, so two names of a folder, such as /tmp and /private/tmp on macOS, compare alike.
func RealPath(path string) string {
	path, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	rest := ""
	for p := path; ; {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			return filepath.Join(real, rest)
		}
		parent := filepath.Dir(p)
		if parent == p {
			return path
		}
		rest = filepath.Join(filepath.Base(p), rest)
		p = parent
	}
}
