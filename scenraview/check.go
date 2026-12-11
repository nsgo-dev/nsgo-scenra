package scenraview

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// CheckOptions configure CheckWith and CheckedWith.
type CheckOptions struct {
	// Models, when set and implementing ModelChecker, also checks the 3D models the designs use for source problems.
	Models Models
}

// Check reports the problems of the Scenra files of the folder at path,
// or of the file at path, as the editor's Server does, without an editor
// or what the user sees there, for hosts whose agents edit the files
// elsewhere. A file's whole project counts, though only its own problems
// are told. It leaves out how the designs lay out, as NSGo lays out only
// in a window. It reads the files on the goroutine calling it.
func Check(path string) (string, error) {
	return CheckWith(path, CheckOptions{})
}

// CheckWith is Check configured with opts.
func CheckWith(path string, opts CheckOptions) (string, error) {
	text, _, err := CheckedWith(path, opts)
	return text, err
}

// Checked is Check, and whether it found problems, as a command line's exit code tells.
func Checked(path string) (string, bool, error) {
	return CheckedWith(path, CheckOptions{})
}

// CheckedWith is Checked configured with opts.
func CheckedWith(path string, opts CheckOptions) (string, bool, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", false, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", false, err
	}
	dir := path
	if !info.IsDir() {
		dir = ProjectOf(path)
	}
	root := projectDir(dir)
	found, parts, pics, _, docs, nested := scan(root, nil)
	var files []fileView
	for _, en := range found {
		files = append(files, fileViewOf(root, en))
	}
	keep := func(fileView) bool { return true }
	var b strings.Builder
	if info.IsDir() {
		if root == path {
			fmt.Fprintf(&b, "These are the problems of the Scenra files of %s; the paths below are relative to it.\n", path)
		} else {
			fmt.Fprintf(&b, "These are the problems of the Scenra files of %s, whose project is in %s, as it has none of its own; the paths below are relative to %[2]s.\n", path, root)
		}
		b.WriteString(nesting(root, nested))
		if len(files) == 0 {
			b.WriteString("It has no Scenra files.\n")
			return b.String(), false, nil
		}
	} else {
		rel, err := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if err != nil || !slices.ContainsFunc(files, func(f fileView) bool { return f.path == rel }) {
			return "", false, fmt.Errorf("%s is no Scenra file of the project in %s", path, root)
		}
		keep = func(f fileView) bool { return f.path == rel }
		fmt.Fprintf(&b, "%s is %s of the project in %s; the paths below are relative to it.\n", path, rel, root)
	}
	p := problems(files, parts, pics, docs, keep)
	p += checkUsedModels(context.Background(), root, opts.Models, usedModels(files, pics, keep))
	if p != "" {
		b.WriteString(p)
	} else {
		b.WriteString("No problems found.\n")
	}
	return b.String(), p != "", nil
}
