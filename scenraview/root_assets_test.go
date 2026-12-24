package scenraview

import (
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestServerResolvesInheritedRootAssets(t *testing.T) {
	repo := folderOfFiles(t, map[string]string{
		"assets/shared/hud/plate.png": "root-plate",
		"design/hud.scenra":           "design\nimage src=\"assets/shared/hud/plate.png\"\n",
	})
	app, e := startEditor(t)
	if err := e.OpenPath(repo); err != nil {
		t.Fatal(err)
	}
	app.WaitUntil(5*time.Second, func() bool {
		return string(e.assets.GetUntracked()["assets/shared/hud/plate.png"].Bytes()) == "root-plate"
	})
	if got := e.viewOf(); strings.Contains(got, "there is no") || strings.Contains(got, "assets/shared/hud/plate.png") {
		t.Fatalf("server view reported asset problem:\n%s", got)
	}
}

func TestStillInheritsRootAssets(t *testing.T) {
	repo := folderOfFiles(t, map[string]string{
		"assets/shared/hud/plate.png": "root-plate",
		"design/hud.scenra":           "design\ntext \"HUD\"\nimage src=\"assets/shared/hud/plate.png\"\n",
	})
	files, err := ProjectFiles(repo, "design/hud.scenra")
	if err != nil {
		t.Fatal(err)
	}
	given := fstest.MapFS{}
	for p, data := range files {
		given[p] = &fstest.MapFile{Data: data}
	}
	source := string(files["design/hud.scenra"])
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			Still{Source: source, Project: "design", Files: given, TestID: "given"},
			Still{Source: source, Project: filepath.Join(repo, "design"), TestID: "disk"},
		}}
	})
	for _, id := range []string{"given", "disk"} {
		app.WaitFor("id:"+id+" >> text:HUD", 5*time.Second)
	}
	if g, d := app.Find("id:given").Frame.Size, app.Find("id:disk").Frame.Size; g != d {
		t.Fatalf("Still drawn from files at %v, from disk at %v", g, d)
	}
}
