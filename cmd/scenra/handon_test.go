package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestEnterTwiceRemovesOneProvider presses Enter twice on the page's remove button, which goes on to the next provider's page as it removes the first.
func TestEnterTwiceRemovesOneProvider(t *testing.T) {
	raw, _ := json.Marshal([]modelProvider{{ID: "s1", Name: "One"}, {ID: "s2", Name: "Two"}, {ID: "s3", Name: "Three"}})
	app := startApp(t, macOS, nsgotest.Storage(map[string]string{keyProviders: string(raw)}))
	app.Press("id:open-settings")
	app.Press("id:settings-nav-provider:s1")
	app.WaitFor("id:remove-provider-s1", 5*time.Second)
	app.Focus("id:remove-provider-s1")
	app.Key("enter")
	app.WaitUntil(5*time.Second, func() bool { return len(loadSavedProviders(t, app)) == 2 })
	app.Key("enter")
	app.Settle()
	if left := loadSavedProviders(t, app); len(left) != 2 {
		t.Fatalf("the second Enter removed another provider: %+v", left)
	}
}

// TestEnterTwiceRemovesOneModel presses Enter twice on a model's remove button.
func TestEnterTwiceRemovesOneModel(t *testing.T) {
	raw, _ := json.Marshal([]modelProvider{{ID: "s1", Name: "One", Models: []providerModel{{ID: "m1", Model: "a"}, {ID: "m2", Model: "b"}, {ID: "m3", Model: "c"}}}})
	app := startApp(t, macOS, nsgotest.Storage(map[string]string{keyProviders: string(raw)}))
	app.Press("id:open-settings")
	app.Press("id:settings-nav-provider:s1")
	app.WaitFor("id:remove-model-m1", 5*time.Second)
	app.Focus("id:remove-model-m1")
	app.Key("enter")
	app.WaitUntil(5*time.Second, func() bool { return len(loadSavedProviders(t, app)[0].Models) == 2 })
	app.Key("enter")
	app.Settle()
	if left := loadSavedProviders(t, app)[0].Models; len(left) != 2 {
		t.Fatalf("the second Enter removed another model: %+v", left)
	}
}

// TestEnterTwiceClosesOneTab presses Enter twice on a tab's close button.
func TestEnterTwiceClosesOneTab(t *testing.T) {
	raw, _ := json.Marshal([]savedTab{{Folder: folder(t, "alpha")}, {Folder: folder(t, "beta")}, {Folder: folder(t, "gamma")}})
	app := startApp(t, macOS, nsgotest.Storage(map[string]string{keyTabs: string(raw)}))
	app.WaitUntil(5*time.Second, func() bool { return len(app.Query("id:close-tab")) == 3 })
	app.Focus("id:close-tab >> nth=0")
	app.Key("enter")
	app.WaitUntil(5*time.Second, func() bool { return len(app.Query("id:close-tab")) == 2 })
	app.Key("enter")
	app.Settle()
	if n := len(app.Query("id:close-tab")); n != 2 {
		t.Fatalf("the second Enter closed another tab; %d left", n)
	}
}
