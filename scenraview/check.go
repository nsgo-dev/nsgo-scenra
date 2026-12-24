package scenraview

import (
	"github.com/nsgo-dev/nsgo-scenra/flowcheck"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

// CheckOptions configure CheckWith and CheckedWith.
type CheckOptions struct {
	// Models, when set and implementing ModelChecker, also checks the 3D models the designs use for source problems.
	Models Models
}

// Check reports the problems of the Scenra files of the folder at path,
// or of the file at path, as the editor's Server does, without an editor
// or what the user sees there, for hosts whose agents edit the files
// elsewhere. It is flowcheck's, which programs without a window import on
// its own.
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
	checker, _ := opts.Models.(ModelChecker)
	return flowcheck.CheckedWith(path, flowcheck.Options{Models: checker})
}

// ProjectOf is the folder an editor opens for the Scenra file at path,
// that of its project: the one holding it, or that folder's parent when
// it is the project's flows, views or components folder.
func ProjectOf(path string) string { return flowproject.ProjectOf(path) }

// ProjectFiles reads the files Still needs to draw the Scenra file at
// path, with slashes, in the folder root, as a host drawing it on
// another machine gives them to Still.Files, keyed by their paths in root
// with slashes; the Still's Project is ProjectOf the file's path. It is
// flowproject's, which programs without a window import on its own.
func ProjectFiles(root, path string) (map[string][]byte, error) {
	return flowproject.ProjectFiles(root, path)
}
