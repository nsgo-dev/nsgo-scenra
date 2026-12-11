package models

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	"github.com/nsgo-dev/kiln-app/apps/kiln/pkg/kilncli"
)

// LinkKiln gives the agents an app starts the full kiln command line from the app's own copy of Kiln, so Kiln is linked once: it returns a directory to put before the agents' PATH, holding a kiln that starts this executable, which runs as kiln because its main calls kilncli.Dispatch first. Agents learn Kiln's workflow from kiln skill, the skill of the same version.
//
// The directory is under dir, the app's own, in a folder named after this executable's path, since every copy of the app shares dir and kilncli.Link takes the entry for the executable calling it: an installed app and a development build running side by side each keep their own, and an app moved or updated in place repairs its entry at its next start. Folders whose entry no longer starts anything, as after a development build was removed, go. Any app linking Kiln may call it.
func LinkKiln(dir string) (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(self); err == nil {
		self = resolved
	}
	sum := sha256.Sum256([]byte(self))
	key := hex.EncodeToString(sum[:6])
	pruneKilns(dir, key)
	return kilncli.Link(filepath.Join(dir, key))
}

// pruneKilns removes the folders of dir but keep whose kiln no longer starts anything, a symlink to an executable that is gone; on Windows a hard link keeps its file, so those stay.
func pruneKilns(dir, keep string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() || e.Name() == keep {
			continue
		}
		folder := filepath.Join(dir, e.Name())
		kiln := filepath.Join(folder, "kiln")
		if _, err := os.Lstat(kiln); err != nil {
			continue
		}
		if _, err := os.Stat(kiln); err != nil {
			os.RemoveAll(folder)
		}
	}
}
