package scenraview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// desktopOS runs a test on a desktop, where the keyboard focuses buttons.
var desktopOS = nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop})

// TestAnotherConversationOpensAtItsEnd scrolls a conversation up and shows another, which starts at its latest turn, not where the first was.
func TestAnotherConversationOpensAtItsEnd(t *testing.T) {
	long := strings.Repeat("A long line of the reply.\n\n", 60)
	app, e, d := startAssistant(t)
	openPath(t, app, e, t.TempDir())
	ask := func(question string) {
		d.script(reply{text: long + "End of " + question})
		send(app, question)
		app.WaitFor("text:End of "+question, 5*time.Second)
		app.WaitFor("role:button Send", 5*time.Second)
	}
	ask("first")
	app.Press("id:new-chat")
	app.WaitFor("text:Let's design an app together", 5*time.Second)
	ask("second")
	app.Settle()

	scroll := func() *nsgotest.View {
		v := app.Find("id:conversation")
		for v.Kind != nsgotest.KindScroll {
			v = v.Children[0]
		}
		return v
	}
	end := scroll().Offset.Y
	if end <= 0 {
		t.Fatalf("the conversation does not scroll: %v", end)
	}
	app.Scroll("id:conversation", -end)
	app.Settle()
	if got := scroll().Offset.Y; got >= end/2 {
		t.Fatalf("the conversation did not scroll up: %v of %v", got, end)
	}
	app.Press("id:chats")
	app.Press("text:first")
	app.WaitFor("text:End of first", 5*time.Second)
	app.Settle()
	if got := scroll().Offset.Y; got < end-20 {
		t.Fatalf("the other conversation opens at %v, want its end near %v", got, end)
	}
}

// TestEnterTwiceOnSendDoesNotStop presses Enter twice on Send: the run it starts puts Stop in its place, which must not take the focus.
func TestEnterTwiceOnSendDoesNotStop(t *testing.T) {
	app, e, d := startAssistant(t, desktopOS)
	openPath(t, app, e, t.TempDir())
	hold := make(chan struct{})
	d.script(reply{hold: hold, text: "Sure."})
	waitComposer(app)
	app.Type("id:composer", "Sketch")
	app.WaitUntil(5*time.Second, func() bool { return app.Exists("role:button Send") && app.Enabled("role:button Send") })
	app.Focus("role:button Send")
	app.Key("enter")
	app.WaitFor("role:button Stop", 5*time.Second)
	app.Settle()
	app.Key("enter")
	app.Settle()
	close(hold)
	app.WaitFor("text:Sure.", 5*time.Second)
	if app.Exists("text*:Stopped after") {
		t.Fatal("the second Enter stopped the run")
	}
}

// TestEnterTwiceRemovesOneAttachment presses Enter twice on a file's remove button, which takes that file alone off the message, though two go by the same name.
func TestEnterTwiceRemovesOneAttachment(t *testing.T) {
	app, _, _, _ := startAttaching(t, desktopOS)
	var urls []string
	for _, name := range []string{"a/notes.txt", "b/notes.txt", "c/other.txt"} {
		path := filepath.Join(t.TempDir(), filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte("Notes."), 0o644)
		urls = append(urls, fileURL(path))
	}
	app.DropFiles("id:assistant", urls...)
	app.WaitUntil(5*time.Second, func() bool { return len(app.Query("role:button Remove notes.txt")) == 2 })
	app.Focus("role:button Remove notes.txt >> nth=0")
	app.Key("enter")
	app.WaitUntil(5*time.Second, func() bool { return len(app.Query("role:button Remove notes.txt")) == 1 })
	app.Key("enter")
	app.Settle()
	if n := len(app.Query("role:button Remove notes.txt")); n != 1 || !app.Exists("role:button Remove other.txt") {
		t.Fatalf("the second Enter removed another file; %d notes left", n)
	}
}
