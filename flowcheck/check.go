// Package flowcheck tells the problems of a project's Scenra files, such
// as files that do not parse, taps leading nowhere, missing components
// and pictures and classes that draw nothing, without an editor or a
// window. Of NSGo it takes only package core, whose classes and theme the
// designs are drawn with.
package flowcheck

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

// Options configure CheckWith and CheckedWith.
type Options struct {
	// Models, when set, also checks the 3D models the designs use for
	// source problems, and the cutscenes attached to them when it is a
	// ModelAnimChecker too.
	Models ModelChecker
}

// Check reports the problems of the Scenra files of the folder at path,
// or of the file at path. A file's whole project counts, though only its
// own problems are told. It leaves out how the designs lay out, as NSGo
// lays out only in a window. It reads the files on the goroutine calling
// it.
func Check(path string) (string, error) {
	return CheckWith(path, Options{})
}

// CheckWith is Check configured with opts.
func CheckWith(path string, opts Options) (string, error) {
	text, _, err := CheckedWith(path, opts)
	return text, err
}

// Checked is Check, and whether it found problems, as a command line's exit code tells.
func Checked(path string) (string, bool, error) {
	return CheckedWith(path, Options{})
}

// CheckedWith is Checked configured with opts.
func CheckedWith(path string, opts Options) (string, bool, error) {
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
		dir = flowproject.ProjectOf(path)
	}
	root := flowproject.Disk.ProjectDir(dir)
	p := flowproject.Disk.Scan(root, nil)
	var files []File
	for _, en := range p.Files {
		files = append(files, ReadFile(flowproject.Disk, root, en))
	}
	keep := func(File) bool { return true }
	var b strings.Builder
	if info.IsDir() {
		if root == path {
			fmt.Fprintf(&b, "These are the problems of the Scenra files of %s; the paths below are relative to it.\n", path)
		} else {
			fmt.Fprintf(&b, "These are the problems of the Scenra files of %s, whose project is in %s, as it has none of its own; the paths below are relative to %[2]s.\n", path, root)
		}
		b.WriteString(Nesting(root, p.Nested))
		if len(files) == 0 {
			b.WriteString("It has no Scenra files.\n")
			return b.String(), false, nil
		}
	} else {
		rel, err := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if err != nil || !slices.ContainsFunc(files, func(f File) bool { return f.Path == rel }) {
			return "", false, fmt.Errorf("%s is no Scenra file of the project in %s", path, root)
		}
		keep = func(f File) bool { return f.Path == rel }
		fmt.Fprintf(&b, "%s is %s of the project in %s; the paths below are relative to it.\n", path, rel, root)
	}
	found := Problems(files, p.Parts, p.Assets, p.Designs, keep)
	found += ModelProblems(context.Background(), root, opts.Models, UsedModels(files, p.Assets, keep))
	if found != "" {
		b.WriteString(found)
	} else {
		b.WriteString("No problems found.\n")
	}
	return b.String(), found != "", nil
}
