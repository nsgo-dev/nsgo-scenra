package scenraview

import (
	"encoding/base64"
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
	app.WaitFor("id:layers >> label:root", time.Second)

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
	// A single-screen file omits the screen root from layers and shows
	// its properties whenever no layer is selected.
	if app.Exists("id:layers >> label:Sign in") {
		t.Fatal("single screen root should not appear in layers")
	}
	app.Find("id:properties >> id:prop-id >> text:sign-in")
	app.Find("id:properties >> id:prop-device >> text:phone")
	app.Find("id:properties >> id:prop-size >> text:390 × 800")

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
	// Comment and note appear above the read-only properties with enlarged inputs.
	remarks := app.Find("id:inspector-remarks").Bounds()
	kindBox := app.Find("id:properties >> id:prop-kind").Bounds()
	pathBox := app.Find("id:properties >> id:prop-path").Bounds()
	commentInput := app.Find("id:inspector-comment-input").Bounds()
	noteInput := app.Find("id:inspector-note-input").Bounds()
	if remarks.Origin.Y >= kindBox.Origin.Y {
		t.Fatalf("remarks %v should appear above properties %v", remarks, kindBox)
	}
	if commentInput.Size.Height < remarkInputHeight {
		t.Fatalf("comment input height = %v, want >= %v", commentInput.Size.Height, remarkInputHeight)
	}
	if noteInput.Size.Height < remarkInputHeight {
		t.Fatalf("note input height = %v, want >= %v", noteInput.Size.Height, remarkInputHeight)
	}
	// Short properties sit side-by-side in a Sketch-style 2-column grid.
	if kindBox.Origin.Y != pathBox.Origin.Y || kindBox.Origin.X >= pathBox.Origin.X {
		t.Fatalf("kind %v and path %v should sit side-by-side", kindBox, pathBox)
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

	// Clearing element selection returns properties to the screen root.
	app.Post(func() { e.shown().element.Set("") })
	app.WaitFor("id:properties >> id:prop-device", time.Second)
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
	app.WaitFor("id:layers >> label:Place order", time.Second)
	if app.Exists("id:layers >> label:Order") {
		t.Fatal("single flow root should not appear in layers")
	}
	app.Find("id:properties >> id:prop-direction")
	app.Find("id:properties >> id:prop-id >> text:order")
	app.Find("id:properties >> id:prop-name >> text:Order")
	app.Find("id:layers >> label:Verify stock >> id:layer-badge-note")

	// Pressing a node selects it and shows its properties and editable note.
	app.Press("id:layers >> label:Verify stock")
	app.WaitFor("id:properties >> id:prop-status", time.Second)
	if got := e.cur().selected.GetUntracked(); got != "0/check" {
		t.Fatalf("pressing node layer selected %q, want 0/check", got)
	}
	nodeNote := app.Find("id:inspector-node-note").Bounds()
	nodeID := app.Find("id:properties >> id:prop-id").Bounds()
	nodeNoteInput := app.Find("id:inspector-node-note-input").Bounds()
	if nodeNote.Origin.Y >= nodeID.Origin.Y {
		t.Fatalf("node note %v should appear above properties %v", nodeNote, nodeID)
	}
	if nodeNoteInput.Size.Height < remarkInputHeight {
		t.Fatalf("node note input height = %v, want >= %v", nodeNoteInput.Size.Height, remarkInputHeight)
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

	// Clearing node selection returns properties to the flow root.
	app.Post(func() { e.shown().selected.Set("") })
	app.WaitFor("id:properties >> id:prop-direction", time.Second)
	app.Find("id:properties >> id:prop-id >> text:order")
	app.Find("id:properties >> id:prop-name >> text:Order")
}

func TestInspectorPreviewsSVGSourceAndElements(t *testing.T) {
	rawSVG := `<svg viewBox='0 0 24 24'><circle cx='12' cy='12' r='10' fill='#2563eb'/></svg>`
	b64SVG := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(rawSVG))
	uriSVG := "data:image/svg+xml,%3Csvg%20viewBox%3D'0%200%2024%2024'%3E%3Crect%20width%3D'24'%20height%3D'24'/%3E%3C/svg%3E"
	dir := folderOfFiles(t, map[string]string{
		"icons.scenra": `design icons name="Icons" device=phone
box name=root class="flex-1 gap-4 p-4"
  image "Logo" name=logo-b64 src="` + b64SVG + `"
  image "Badge" name=logo-uri src="` + uriSVG + `"
  image "Photo" name=photo src="assets/photo.png"
  svg "` + rawSVG + `" name=mark class="size-12"
end
`,
	})
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "icons.scenra"))
	app.WaitFor("id:layers >> label:logo-b64", time.Second)

	// Base64 SVG in src previews directly instead of showing raw data URI text.
	app.Press("id:layers >> label:logo-b64")
	app.WaitFor("id:properties >> id:prop-src >> id:prop-src-preview", time.Second)

	// URL-encoded SVG in src previews directly.
	app.Press("id:layers >> label:logo-uri")
	app.WaitFor("id:properties >> id:prop-src >> id:prop-src-preview", time.Second)

	// Non-SVG image src shows its path without an SVG preview.
	app.Press("id:layers >> label:photo")
	app.WaitFor("id:properties >> id:prop-src >> text:assets/photo.png", time.Second)
	if app.Exists("id:properties >> id:prop-src-preview") {
		t.Fatal("non-SVG image src should not render an SVG preview")
	}

	// Inline svg element previews directly.
	app.Press("id:layers >> label:mark")
	app.WaitFor("id:properties >> id:prop-text >> id:prop-text-preview", time.Second)
}

func TestInspectorPropertiesScrollWhenContentOverflows(t *testing.T) {
	rawSVG := `<svg viewBox='0 0 24 24'><circle cx='12' cy='12' r='10' fill='#2563eb'/></svg>`
	b64SVG := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(rawSVG))
	dir := folderOfFiles(t, map[string]string{
		"tall.scenra": `design tall name="Tall" device=phone
box name=root class="flex-1 gap-4 p-4"
  image "Hero" name=hero src="` + b64SVG + `" mode=dark tap="open details" class="w-full h-48 rounded-2xl border border-border bg-card shadow-lg p-4" comment="Make it brighter" note="Shown on first launch"
end
`,
	})
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "tall.scenra"))
	app.WaitFor("id:layers >> label:hero", time.Second)
	app.Press("id:layers >> label:hero")
	app.WaitFor("id:properties >> id:prop-class", time.Second)

	insp := app.Find("id:inspector").Bounds()
	layers := app.Find("id:layers-panel").Bounds()
	props := app.Find("id:properties-panel").Bounds()
	scroll := app.Find("id:properties").Bounds()
	if props.Origin.Y+props.Size.Height > insp.Origin.Y+insp.Size.Height+1 {
		t.Fatalf("properties panel %v overflows inspector %v", props, insp)
	}
	if scroll.Size.Height <= 0 || scroll.Size.Height > insp.Size.Height-layers.Size.Height {
		t.Fatalf("properties scroll %v should fit within inspector %v minus layers %v", scroll, insp, layers)
	}
	app.Scroll("id:properties", 300)
}

func TestParseSVGSource(t *testing.T) {
	svgDoc := `<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="6"/></svg>`
	pics := assets{
		"assets/logo.svg": {data: []byte(svgDoc)},
	}
	cases := []struct {
		name string
		src  string
		want bool
	}{
		{"inline", svgDoc, true},
		{"data-utf8", "data:image/svg+xml;utf8," + svgDoc, true},
		{"data-escaped", "data:image/svg+xml,%3Csvg%20viewBox%3D%220%200%2010%2010%22%3E%3C/svg%3E", true},
		{"data-base64", "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svgDoc)), true},
		{"asset-svg", "assets/logo.svg", true},
		{"png-asset", "assets/photo.png", false},
		{"http-url", "https://example.com/logo.svg", false},
		{"invalid-svg", "data:image/svg+xml,<not-svg>", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, ok := parseSVGSource(tc.src, pics)
			if ok != tc.want || (ok && doc == nil) {
				t.Fatalf("parseSVGSource(%q) = (%v, %v), want %v", tc.src, doc != nil, ok, tc.want)
			}
		})
	}
}
