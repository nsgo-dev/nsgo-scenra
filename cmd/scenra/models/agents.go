package models

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/nsgo-dev/kiln-app/apps/kiln/pkg/kilncli"
)

// AgentTools gives the agents an app starts the full kiln command line from the app's own copy of Kiln, so Kiln is linked once: bin is a directory to put before the agents' PATH, holding a kiln that starts this executable, which runs as kiln because its main calls kilncli.Dispatch first, and skill is the skill directory, named kiln, that teaches Kiln's workflow, in the version this executable links. Both are kept in dir, a directory of the user's for the app, and repaired at each call, so a moved or updated app fixes them at its next start. Any app linking Kiln may call it.
func AgentTools(dir string) (bin, skill string, err error) {
	bin, err = kilncli.Link(filepath.Join(dir, "bin"))
	if err != nil {
		return "", "", err
	}
	skill, err = filepath.Abs(filepath.Join(dir, "skills", "kiln"))
	if err != nil {
		return "", "", err
	}
	if err := syncFiles(kilncli.Skill(), skill); err != nil {
		return "", "", err
	}
	return bin, skill, nil
}

// syncFiles makes the files of dir those of src, writing only those that differ, each whole before it gets its name, so an agent reading the skill never reads half a file. Files src no longer has stay, as agents may be reading them.
func syncFiles(src fs.FS, dir string) error {
	return fs.WalkDir(src, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(path))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(src, path)
		if err != nil {
			return err
		}
		if old, err := os.ReadFile(target); err == nil && bytes.Equal(old, data) {
			return nil
		}
		tmp, err := os.CreateTemp(filepath.Dir(target), ".kiln-*")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())
		if _, err := tmp.Write(data); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Close(); err != nil {
			return err
		}
		if err := os.Chmod(tmp.Name(), 0o644); err != nil {
			return err
		}
		return os.Rename(tmp.Name(), target)
	})
}
