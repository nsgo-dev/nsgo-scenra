package scenraview

import (
	"path/filepath"
	"testing"
	"time"
)

func TestInspectorShowsDesignLayersAndProperties(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"sign-in.scenra": `design sign-in name="Sign in" device=phone
box name=root class="flex-1 gap-4 p-6"
  text "Welcome back" class="text-2xl font-bold" comment="Friendlier"
  box name=cta class="h-11 rounded-xl bg-blue-600" tap="open home" note="Submits the form"
    icon mail class="size-4"
  end
end
`,
	})
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "sign-in.scenra"))
	app.WaitFor("id:layers >> label:Sign in", time.Second)

	// The inspector sits on the right at inspectorWidth, with fixed-height
	// layers above properties.
	insp := app.Find("id:inspector").Bounds()
	layers := app.Find("id:layers-panel").Bounds()
	props := app.Find("id:properties-panel").Bounds()
	if insp.Size.Width != inspectorWidth {
		t.Fatalf("inspector width = %v, want %d", insp.Size.Width, inspectorWidth)
	}
	if layers.Size.Height != layersHeight {
		t.Fatalf("layers height = %v, want %v", layers.Size.Height, layersHeight)
	}
	if layers.Origin.Y >= props.Origin.Y {
		t.Fatalf("layers %v is not above properties %v", layers, props)
	}
	if !app.Exists("id:properties-empty") {
		t.Fatal("properties should be empty before any layer is selected")
	}

	// All nested layers show in the tree, with right-side badges for
	// comments, notes and taps.
	app.Find("id:layers >> label:root")
	app.Find("id:layers >> label:Welcome back >> id:layer-badge-comment")
	app.Find("id:layers >> label:cta >> id:layer-badge-tap")
	app.Find("id:layers >> label:cta >> id:layer-badge-note")
	app.Find("id:layers >> label:mail")
	if app.Exists("id:layers >> label:mail >> id:layer-badge-comment") ||
		app.Exists("id:layers >> label:mail >> id:layer-badge-note") ||
		app.Exists("id:layers >> label:mail >> id:layer-badge-tap") {
		t.Fatal("plain layer should not show comment, note or tap badges")
	}

	// Pressing a layer selects it on the canvas and shows its properties
	// and editable comment/note.
	app.Press("id:layers >> label:Welcome back")
	app.WaitFor("id:properties >> id:prop-kind", time.Second)
	if got := e.cur().element.GetUntracked(); got != "0/0.0" {
		t.Fatalf("pressing layer selected %q, want 0/0.0", got)
	}
	app.Find("id:properties >> id:prop-kind >> text:text")
	app.Find("id:properties >> id:prop-text >> text:Welcome back")
	app.Find("id:properties >> id:prop-class >> text:text-2xl font-bold")
	if got := app.Find("id:inspector-comment-input").Text; got != "Friendlier" {
		t.Fatalf("comment input = %q, want Friendlier", got)
	}

	// Editing comment and note in the properties panel saves to the document
	// and updates the layer badges.
	app.Type("id:inspector-note-input", "Shown on first visit")
	app.Press("id:inspector-remark-save")
	app.WaitFor("id:layers >> label:Welcome back >> id:layer-badge-note", time.Second)
	el, _ := elementOf(e.cur().doc.GetUntracked(), "0/0.0")
	if el.Attr("note") != "Shown on first visit" {
		t.Fatalf("saved note = %q", el.Attr("note"))
	}
	app.Press("id:inspector-comment-remove")
	app.Settle()
	if app.Exists("id:layers >> label:Welcome back >> id:layer-badge-comment") {
		t.Fatal("comment badge remained after removing comment")
	}

	// Selecting another element from the canvas updates properties.
	app.Post(func() { e.shown().element.Set("0/0.1") })
	app.WaitFor("id:properties >> id:prop-tap", time.Second)
	app.Find("id:properties >> id:prop-name >> text:cta")
	app.Find("id:properties >> id:prop-tap >> text:open home")
	if got := app.Find("id:inspector-note-input").Text; got != "Submits the form" {
		t.Fatalf("note input = %q, want Submits the form", got)
	}

	// Pressing the screen root shows screen properties and clears element
	// selection.
	app.Press("id:layers >> label:Sign in")
	app.WaitFor("id:properties >> id:prop-device", time.Second)
	if got := e.cur().element.GetUntracked(); got != "" {
		t.Fatalf("pressing screen root left %q selected", got)
	}
	app.Find("id:properties >> id:prop-id >> text:sign-in")
	app.Find("id:properties >> id:prop-device >> text:phone")
	app.Find("id:properties >> id:prop-size >> text:390 × 800")
}

func TestInspectorShowsFlowLayersAndProperties(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"flows/order.scenra": `flow order name="Order" direction=right
node start "Place order" kind=start
node check "Verify stock" kind=decision status=doing note="Checks warehouse"
start -> check
`,
	})
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "flows/order.scenra"))
	app.WaitFor("id:layers >> label:Order", time.Second)
	app.Find("id:layers >> label:Place order")
	app.Find("id:layers >> label:Verify stock >> id:layer-badge-note")

	// Pressing a node selects it and shows its properties and editable note.
	app.Press("id:layers >> label:Verify stock")
	app.WaitFor("id:properties >> id:prop-status", time.Second)
	if got := e.cur().selected.GetUntracked(); got != "0/check" {
		t.Fatalf("pressing node layer selected %q, want 0/check", got)
	}
	app.Find("id:properties >> id:prop-id >> text:check")
	app.Find("id:properties >> id:prop-kind >> text:decision")
	app.Find("id:properties >> id:prop-label >> text:Verify stock")
	if got := app.Find("id:inspector-node-note-input").Text; got != "Checks warehouse" {
		t.Fatalf("node note input = %q, want Checks warehouse", got)
	}

	// Editing the node's note updates the document.
	app.Press("id:inspector-node-note-remove")
	app.Settle()
	if app.Exists("id:layers >> label:Verify stock >> id:layer-badge-note") {
		t.Fatal("note badge remained after removing node note")
	}
	app.Type("id:inspector-node-note-input", "Checks regional warehouse")
	app.Press("id:inspector-node-note-save")
	app.WaitFor("id:layers >> label:Verify stock >> id:layer-badge-note", time.Second)
	n, _ := nodeOf(e.cur().doc.GetUntracked(), "0/check")
	if n.Note != "Checks regional warehouse" {
		t.Fatalf("saved node note = %q", n.Note)
	}

	// Pressing the flow root shows flow properties.
	app.Press("id:layers >> label:Order")
	app.WaitFor("id:properties >> id:prop-direction", time.Second)
	if got := e.cur().selected.GetUntracked(); got != "" {
		t.Fatalf("pressing flow root left %q selected", got)
	}
	app.Find("id:properties >> id:prop-id >> text:order")
	app.Find("id:properties >> id:prop-name >> text:Order")
}
