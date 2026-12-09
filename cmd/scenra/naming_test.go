package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestFirstMessageTitlesTheConversation(t *testing.T) {
	var asked atomic.Int32
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model           string
			ReasoningEffort string `json:"reasoning_effort"`
			Messages        []struct{ Content string }
		}
		json.NewDecoder(r.Body).Decode(&req)
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer secret" || req.Model != "small" || req.ReasoningEffort != "low" ||
			len(req.Messages) != 2 || !strings.Contains(req.Messages[1].Content, "coffee") {
			t.Errorf("request %s %q %+v", r.URL.Path, r.Header.Get("Authorization"), req)
		}
		asked.Add(1)
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": `{"title": "Coffee ordering app"}`}}}})
	}))
	defer service.Close()

	app := nsgotest.Start(t, testRoot(t), nsgotest.Size(1280, 800))
	app.Press("id:open-settings")
	app.WaitFor("id:settings", time.Second)
	app.Press("id:settings-nav-naming")
	app.Type("id:settings >> label:Base URL", service.URL+"/v1")
	app.Type("id:settings >> label:API key", "secret")
	app.Type("id:settings >> label:Model", " small ")
	app.WaitUntil(time.Second, func() bool { return namingSecret(app) == "secret" })
	if _, ok := app.Storage().GetItem(keyNamingKey); ok {
		t.Fatal("the API key is in plain storage")
	}
	if v, _ := app.Storage().GetItem(keyNamingModel); v != "small" {
		t.Fatalf("model = %q, want small", v)
	}
	app.Press("id:naming-effort")
	app.Press("id:naming-effort-1")
	if v, _ := app.Storage().GetItem(keyNamingEffort); v != "low" {
		t.Fatalf("effort = %q, want low", v)
	}

	dir := filepath.Join(t.TempDir(), "coffee")
	os.Mkdir(dir, 0o755)
	app.PickDirectories = func(nsgotest.DirectoryPick) []core.Directory { return []core.Directory{{Path: dir}} }
	app.Press("id:settings-close")
	app.WaitUntil(time.Second, func() bool { return len(app.Query("id:settings")) == 0 })
	app.Press("id:home-open-folder")
	app.WaitFor("id:files", 5*time.Second)
	app.WaitUntil(5*time.Second, func() bool { return len(app.Query("id:composer")) > 0 })
	app.Type("id:composer", "Design the screens of an app for ordering coffee")
	app.WaitUntil(5*time.Second, func() bool { return app.Enabled("role:button Send") })
	app.Press("role:button Send")
	app.WaitUntil(15*time.Second, func() bool { return app.Find("id:chat-title").Text == "Coffee ordering app" })
	if n := asked.Load(); n != 1 {
		t.Fatalf("asked %d times, want 1", n)
	}
}

func TestNoNamingModelKeepsTheFirstLine(t *testing.T) {
	app := nsgotest.Start(t, testRoot(t), nsgotest.Size(1280, 800))
	dir := filepath.Join(t.TempDir(), "coffee")
	os.Mkdir(dir, 0o755)
	app.PickDirectories = func(nsgotest.DirectoryPick) []core.Directory { return []core.Directory{{Path: dir}} }
	app.Press("id:home-open-folder")
	app.WaitFor("id:files", 5*time.Second)
	app.WaitUntil(5*time.Second, func() bool { return len(app.Query("id:composer")) > 0 })
	app.Type("id:composer", "Design the screens\nof an app")
	app.WaitUntil(5*time.Second, func() bool { return app.Enabled("role:button Send") })
	app.Press("role:button Send")
	app.WaitUntil(5*time.Second, func() bool { return app.Find("id:chat-title").Text == "Design the screens" })
}

// namingSecret is the API key the app keeps in its secure store.
func namingSecret(app *nsgotest.App) string {
	for item, v := range app.Secrets.Items() {
		if item.Account == keyNamingKey {
			return v
		}
	}
	return ""
}

// titleService answers the title requests for the model small with title, checking the API key is key, and fails for other models.
func titleService(t *testing.T, key, title string) *httptest.Server {
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			t.Errorf("authorization %q", r.Header.Get("Authorization"))
		}
		var req struct{ Model string }
		json.NewDecoder(r.Body).Decode(&req)
		if req.Model != "small" {
			http.Error(w, "model not found", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": `{"title": "` + title + `"}`}}}})
	}))
	t.Cleanup(service.Close)
	return service
}

// openNaming opens the conversation titles' settings.
func openNaming(app *nsgotest.App) {
	app.Press("id:open-settings")
	app.WaitFor("id:settings", time.Second)
	app.Press("id:settings-nav-naming")
}

func TestPlainNamingKeyMovesToTheSecureStore(t *testing.T) {
	service := titleService(t, "old", "Coffee ordering app")
	app := startApp(t, nsgotest.Storage(map[string]string{keyNamingURL: service.URL + "/v1", keyNamingKey: "old", keyNamingModel: "small"}))
	app.WaitUntil(time.Second, func() bool { return namingSecret(app) == "old" })
	app.WaitUntil(time.Second, func() bool { _, ok := app.Storage().GetItem(keyNamingKey); return !ok })
	openNaming(app)
	app.Press("id:naming-test")
	app.WaitUntil(5*time.Second, func() bool { return len(app.Query("id:naming-tested")) > 0 })
}

func TestNamingTestSaysWhatTheModelAnswers(t *testing.T) {
	service := titleService(t, "kept", "Coffee ordering app")
	app := startApp(t, nsgotest.Secrets(map[string]string{keyNamingKey: "kept"}),
		nsgotest.Storage(map[string]string{keyNamingURL: service.URL + "/v1", keyNamingModel: "small"}))
	openNaming(app)
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:naming-test").Props.Disabled })
	app.Press("id:naming-test")
	app.WaitUntil(5*time.Second, func() bool {
		v := app.Query("id:naming-tested")
		return len(v) > 0 && strings.Contains(v[0].Text, "Coffee ordering app")
	})

	// A wrong model fails the test, and any change forgets the outcome.
	app.Type("id:settings >> label:Model", "missing")
	app.WaitUntil(time.Second, func() bool { return len(app.Query("id:naming-tested")) == 0 })
	app.Press("id:naming-test")
	app.WaitUntil(5*time.Second, func() bool { return len(app.Query("id:naming-failure")) > 0 })
	app.Clear("id:settings >> label:API key")
	app.WaitUntil(time.Second, func() bool { return len(app.Query("id:naming-failure")) == 0 })
	app.WaitUntil(time.Second, func() bool { return len(app.Secrets.Items()) == 0 })
}

func TestNamingTestNeedsAModel(t *testing.T) {
	app := startApp(t)
	openNaming(app)
	app.WaitFor("id:naming-test", time.Second)
	if !app.Find("id:naming-test").Props.Disabled {
		t.Fatal("the test is enabled without a model")
	}
}

// lockedStore is a secure store that fails every call, as a Linux session without a Secret Service or a keychain the user refused does.
type lockedStore struct{}

func (lockedStore) Get(string) (string, bool, error) { return "", false, errors.New("locked") }
func (lockedStore) Set(string, string) error         { return errors.New("locked") }
func (lockedStore) Delete(string) error              { return errors.New("locked") }

// slowStore is a secure store whose reads wait for release, as a keychain asking the user to allow one does.
type slowStore struct {
	release chan struct{}
	mu      sync.Mutex
	value   string
}

func (s *slowStore) Get(string) (string, bool, error) {
	<-s.release
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.value, s.value != "", nil
}
func (s *slowStore) Set(_, v string) error { s.mu.Lock(); s.value = v; s.mu.Unlock(); return nil }
func (s *slowStore) Delete(string) error   { return s.Set("", "") }
func (s *slowStore) kept() string          { s.mu.Lock(); defer s.mu.Unlock(); return s.value }

// startKey shows a naming key kept in store, as "value|loaded|failure|plain", with a field that sets it.
func startKey(t *testing.T, store secretStore, opts ...nsgotest.Option) *nsgotest.App {
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		k := newNamingKey(cx, store)
		return core.View{Children: []core.Node{
			ui.Input{Value: k.value.Get, Label: "key", OnChange: k.set},
			core.Text{TestID: "key", ContentFunc: func() string {
				f := k.failure.Get()
				return fmt.Sprintf("%s|%t|%s|%t", k.value.Get(), k.loaded.Get(), f.err, f.plain)
			}},
		}}
	}, opts...)
}

func TestNamingKeyStaysInPlainStorageWhenTheStoreFails(t *testing.T) {
	app := startKey(t, lockedStore{}, nsgotest.Storage(map[string]string{keyNamingKey: "old"}))
	app.WaitUntil(time.Second, func() bool { return app.Find("id:key").Text == "old|true|locked|true" })
	if v, _ := app.Storage().GetItem(keyNamingKey); v != "old" {
		t.Fatalf("a key the store refused left plain storage: %q", v)
	}

	app.Clear("label:key")
	app.Type("label:key", "new")
	app.WaitUntil(time.Second, func() bool { v, _ := app.Storage().GetItem(keyNamingKey); return v == "new" })
	app.WaitFor("text:new|true|locked|true", time.Second)

	app.Clear("label:key")
	app.WaitUntil(time.Second, func() bool { _, ok := app.Storage().GetItem(keyNamingKey); return !ok })
	app.WaitFor("text:|true|locked|false", time.Second)
}

func TestNamingKeyTypedWhileTheStoreWaitsWins(t *testing.T) {
	store := &slowStore{release: make(chan struct{}), value: "stored"}
	app := startKey(t, store)
	app.WaitFor("text:|false||false", time.Second)
	app.Type("label:key", "typed")
	close(store.release)
	app.WaitUntil(time.Second, func() bool { return app.Find("id:key").Text == "typed|true||false" })
	app.WaitUntil(time.Second, func() bool { return store.kept() == "typed" })
	if _, ok := app.Storage().GetItem(keyNamingKey); ok {
		t.Fatal("the API key is in plain storage")
	}
}
