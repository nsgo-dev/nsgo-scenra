package flowproject

import (
	"io/fs"
	"os"
	pathpkg "path"
	"path/filepath"
)

// ProjectFiles reads the files Still needs to draw the Scenra file at
// path, with slashes, in the folder root, as a host drawing it on
// another machine gives them to Still.Files: those of its project and of
// the projects it is nested in within root that a scan of the project
// reads, and those telling where the projects are. They are keyed by
// their paths in root with slashes; the Still's Project is ProjectOf
// the file's path.
func ProjectFiles(root, path string) (map[string][]byte, error) {
	path = pathpkg.Clean(filepath.ToSlash(path))
	if !fs.ValidPath(path) {
		return nil, &fs.PathError{Op: "read", Path: path, Err: fs.ErrInvalid}
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); err != nil {
		return nil, err
	}
	// A file that does not read draws as one missing would, so it is
	// left out.
	out := map[string][]byte{}
	keep := func(p string, data []byte, err error) {
		if err == nil {
			out[p] = data
		}
	}
	files := readsOf{os.DirFS(root), keep}
	t := Tree{Files: files, found: func(p string) {
		if _, ok := out[p]; !ok {
			data, err := fs.ReadFile(files.FS, p)
			keep(p, data, err)
		}
	}}
	t.Scan(filepath.ToSlash(ProjectOf(path)), nil)
	return out, nil
}

// readsOf is files telling read of each file read whole.
type readsOf struct {
	fs.FS
	read func(p string, data []byte, err error)
}

func (r readsOf) ReadFile(p string) ([]byte, error) {
	data, err := fs.ReadFile(r.FS, p)
	r.read(p, data, err)
	return data, err
}
