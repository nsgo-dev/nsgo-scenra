package scenraview

import (
	"encoding/base64"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

func TestInspectorShowsDesignLayersAndProperties(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"sign-in.scenra": `design sign-in name="Sign in" device=phone
box name=root class="flex-1 gap-4 p-6"
  text "Welcome back" class="text-2xl font-bold"
  box name=cta class="h-11 rounded-xl bg-blue-600" tap="open home" note="Submits the form"
    icon mail class="size-4"
  end
  box class="flex-row"
    text "Forgot password"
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
	app.Find("id:properties >> id:prop-device >> text:Phone")
	app.Find("id:properties >> id:prop-size >> text:390 × 800")

	// All nested layers show in the tree, with right-side badges for
	// notes and taps.
	app.Find("id:layers >> label:root")
	app.Find("id:layers >> label:Welcome back")
	app.Find("id:layers >> label:cta >> id:layer-badge-tap")
	app.Find("id:layers >> label:cta >> id:layer-badge-note")
	app.Find("id:layers >> label:mail")
	// A box without a name is named by what it holds.
	if got := len(app.Query("id:layers >> label:Forgot password")); got != 2 || app.Exists("id:layers >> label:box") {
		t.Fatalf("a box holding a text is not named by it: %d rows", got)
	}
	if app.Exists("id:layers >> label:mail >> id:layer-badge-note") ||
		app.Exists("id:layers >> label:mail >> id:layer-badge-tap") {
		t.Fatal("plain layer should not show note or tap badges")
	}

	// Pressing a layer selects it on the canvas and shows its read-only properties.
	app.Press("id:layers >> label:Welcome back")
	app.WaitFor("id:properties >> id:prop-kind", time.Second)
	if got := e.cur().element.GetUntracked(); got != "0/0.0" {
		t.Fatalf("pressing layer selected %q, want 0/0.0", got)
	}
	if app.Exists("id:inspector-remarks") || app.Exists("id:inspector-comment-input") || app.Exists("id:inspector-note-input") || app.Exists("id:inspector-comment-ask") {
		t.Fatal("comment and note editors should not appear in properties")
	}
	kindBox := app.Find("id:properties >> id:prop-kind").Bounds()
	pathBox := app.Find("id:properties >> id:prop-path").Bounds()
	// Short properties sit side-by-side in a Sketch-style 2-column grid.
	if kindBox.Origin.Y != pathBox.Origin.Y || kindBox.Origin.X >= pathBox.Origin.X {
		t.Fatalf("kind %v and path %v should sit side-by-side", kindBox, pathBox)
	}
	app.Find("id:properties >> id:prop-kind >> text:text")
	app.Find("id:properties >> id:prop-text >> text:Welcome back")
	app.Find("id:properties >> id:prop-class >> text:text-2xl font-bold")
	if app.Exists("id:properties >> id:prop-note") {
		t.Fatal("element without a note should not show a note property")
	}

	// Selecting another element from the canvas updates properties, including its read-only note.
	app.Post(func() { e.shown().element.Set("0/0.1") })
	app.WaitFor("id:properties >> id:prop-tap", time.Second)
	app.Find("id:properties >> id:prop-name >> text:cta")
	// A tap says what it does.
	app.Find("id:properties >> id:prop-tap >> text:Opens home")
	app.Find("id:properties >> id:prop-note >> text:Submits the form")

	// Clearing element selection returns properties to the screen root.
	app.Post(func() { e.shown().element.Set("") })
	app.WaitFor("id:properties >> id:prop-device", time.Second)
	app.Find("id:properties >> id:prop-id >> text:sign-in")
	app.Find("id:properties >> id:prop-device >> text:Phone")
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

	// Pressing a node selects it and shows its read-only properties including note.
	app.Press("id:layers >> label:Verify stock")
	app.WaitFor("id:properties >> id:prop-status", time.Second)
	if got := e.cur().selected.GetUntracked(); got != "0/check" {
		t.Fatalf("pressing node layer selected %q, want 0/check", got)
	}
	if app.Exists("id:inspector-node-note") || app.Exists("id:inspector-node-note-input") {
		t.Fatal("node note editor should not appear in properties")
	}
	app.Find("id:properties >> id:prop-id >> text:check")
	app.Find("id:properties >> id:prop-kind >> text:decision")
	app.Find("id:properties >> id:prop-label >> text:Verify stock")
	app.Find("id:properties >> id:prop-note >> text:Checks warehouse")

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
  image "Hero" name=hero src="` + b64SVG + `" mode=dark tap="open details" class="w-full h-48 rounded-2xl border border-border bg-card shadow-lg p-4" note="Shown on first launch"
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
	pics := flowproject.Assets{
		"assets/logo.svg": {Data: []byte(svgDoc)},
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

func TestInspectorLayerTreeUsesCompactIndent(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"nested.scenra": `design nested name="Nested" device=phone
box name=root class="flex-1 p-4"
  box name=cta class="h-10"
    icon mail class="size-4"
  end
end
`,
	})
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "nested.scenra"))
	app.WaitFor("id:layers >> label:mail", time.Second)

	rootX := app.Find("id:layers >> label:root >> text:root").Bounds().Origin.X
	ctaX := app.Find("id:layers >> label:cta >> text:cta").Bounds().Origin.X
	mailX := app.Find("id:layers >> label:mail >> text:mail").Bounds().Origin.X
	if got := ctaX - rootX; got != layerIndent {
		t.Fatalf("depth 1 indent = %v, want %v", got, layerIndent)
	}
	if got := mailX - ctaX; got != layerIndent {
		t.Fatalf("depth 2 indent = %v, want %v", got, layerIndent)
	}
}

func TestSidebarsResizeAndRememberWidths(t *testing.T) {
	app, e := startEditor(t, nsgotest.Storage(showing(t, nil)))

	if got := app.Find("id:sidebar").Bounds().Size.Width; got != sidebarWidth {
		t.Fatalf("initial sidebar width = %v, want %d", got, sidebarWidth)
	}
	if got := app.Find("id:inspector").Bounds().Size.Width; got != inspectorWidth {
		t.Fatalf("initial inspector width = %v, want %d", got, inspectorWidth)
	}

	// Drag left sidebar wider by 60pt and right inspector wider by 50pt.
	app.Pan("id:sidebar-resize", core.Point{X: 60})
	app.Pan("id:inspector-resize", core.Point{X: -50})
	if got := app.Find("id:sidebar").Bounds().Size.Width; got != sidebarWidth+60 {
		t.Fatalf("resized sidebar width = %v, want %d", got, sidebarWidth+60)
	}
	if got := app.Find("id:inspector").Bounds().Size.Width; got != inspectorWidth+50 {
		t.Fatalf("resized inspector width = %v, want %d", got, inspectorWidth+50)
	}
	insets := e.insets.GetUntracked()
	if insets.Left != floatGap+sidebarWidth+60 || insets.Right != floatGap+inspectorWidth+50 {
		t.Fatalf("insets = %+v, want left=%v right=%v", insets, floatGap+sidebarWidth+60, floatGap+inspectorWidth+50)
	}

	// Clamp to min and max bounds.
	app.Pan("id:sidebar-resize", core.Point{X: -500})
	if got := app.Find("id:sidebar").Bounds().Size.Width; got != sidebarMinWidth {
		t.Fatalf("min sidebar width = %v, want %v", got, sidebarMinWidth)
	}
	app.Pan("id:sidebar-resize", core.Point{X: 600})
	if got := app.Find("id:sidebar").Bounds().Size.Width; got != sidebarMaxWidth {
		t.Fatalf("max sidebar width = %v, want %v", got, sidebarMaxWidth)
	}
	app.Pan("id:inspector-resize", core.Point{X: 500})
	if got := app.Find("id:inspector").Bounds().Size.Width; got != inspectorMinWidth {
		t.Fatalf("min inspector width = %v, want %v", got, inspectorMinWidth)
	}
	app.Pan("id:inspector-resize", core.Point{X: -600})
	if got := app.Find("id:inspector").Bounds().Size.Width; got != inspectorMaxWidth {
		t.Fatalf("max inspector width = %v, want %v", got, inspectorMaxWidth)
	}

	// Set remembered widths and verify a new editor restores them.
	app.Pan("id:sidebar-resize", core.Point{X: -170})  // 480 - 170 = 310
	app.Pan("id:inspector-resize", core.Point{X: 170}) // 520 - 170 = 350
	savedLeft, ok := app.Storage().GetItem("editor.sidebarWidth")
	if !ok || savedLeft != "310" {
		t.Fatalf("stored sidebarWidth = %q (%v), want 310", savedLeft, ok)
	}
	savedRight, ok := app.Storage().GetItem("editor.inspectorWidth")
	if !ok || savedRight != "350" {
		t.Fatalf("stored inspectorWidth = %q (%v), want 350", savedRight, ok)
	}

	reopened, _ := startEditor(t, nsgotest.Storage(showing(t, map[string]string{
		"editor.sidebarWidth":   savedLeft,
		"editor.inspectorWidth": savedRight,
	})))
	if got := reopened.Find("id:sidebar").Bounds().Size.Width; got != core.Points(310) {
		t.Fatalf("restored sidebar width = %v, want 310", got)
	}
	if got := reopened.Find("id:inspector").Bounds().Size.Width; got != core.Points(350) {
		t.Fatalf("restored inspector width = %v, want 350", got)
	}

	// Double-pressing a resize handle restores its default width.
	reopened.DoublePress("id:sidebar-resize")
	reopened.DoublePress("id:inspector-resize")
	if got := reopened.Find("id:sidebar").Bounds().Size.Width; got != sidebarWidth {
		t.Fatalf("reset sidebar width = %v, want %d", got, sidebarWidth)
	}
	if got := reopened.Find("id:inspector").Bounds().Size.Width; got != inspectorWidth {
		t.Fatalf("reset inspector width = %v, want %d", got, inspectorWidth)
	}
}

func TestLayersPanelResizesAndRemembersHeight(t *testing.T) {
	app, _ := startEditor(t, nsgotest.Storage(showing(t, nil)))

	if got := app.Find("id:layers-panel").Bounds().Size.Height; got != layersHeight {
		t.Fatalf("initial layers height = %v, want %v", got, layersHeight)
	}

	// Drag the divider down by 80pt to grow the layers tree panel.
	app.Pan("id:layers-resize", core.Point{Y: 80})
	if got := app.Find("id:layers-panel").Bounds().Size.Height; got != layersHeight+80 {
		t.Fatalf("resized layers height = %v, want %v", got, layersHeight+80)
	}

	// Clamp to min height and keep room for properties at the bottom.
	app.Pan("id:layers-resize", core.Point{Y: -500})
	if got := app.Find("id:layers-panel").Bounds().Size.Height; got != layersMinHeight {
		t.Fatalf("min layers height = %v, want %v", got, layersMinHeight)
	}
	app.Pan("id:layers-resize", core.Point{Y: 900})
	inspH := app.Find("id:inspector").Bounds().Size.Height
	layersH := app.Find("id:layers-panel").Bounds().Size.Height
	if layersH > layersMaxHeight || inspH-layersH < propsMinHeight-1 {
		t.Fatalf("max layers height = %v in inspector %v, want <= %v and >= %v left for properties", layersH, inspH, layersMaxHeight, propsMinHeight)
	}

	// Persist and restore the resized height in a new editor.
	app.Pan("id:layers-resize", core.Point{Y: -200})
	wantH := app.Find("id:layers-panel").Bounds().Size.Height
	saved, ok := app.Storage().GetItem("editor.layersHeight")
	if !ok || saved == "" {
		t.Fatalf("stored layersHeight missing")
	}
	reopened, _ := startEditor(t, nsgotest.Storage(showing(t, map[string]string{
		"editor.layersHeight": saved,
	})))
	if got := reopened.Find("id:layers-panel").Bounds().Size.Height; got != wantH {
		t.Fatalf("restored layers height = %v, want %v", got, wantH)
	}

	// Double-pressing the divider restores the default layers height.
	reopened.DoublePress("id:layers-resize")
	if got := reopened.Find("id:layers-panel").Bounds().Size.Height; got != layersHeight {
		t.Fatalf("reset layers height = %v, want %v", got, layersHeight)
	}
}

// showing is storage, keys the editor keeps, with a design of a new folder to show at the start, which the inspector shows beside.
func showing(t *testing.T, storage map[string]string) map[string]string {
	dir := folderOfFiles(t, map[string]string{"home.scenra": "design\ntext \"Home\"\n"})
	if storage == nil {
		storage = map[string]string{}
	}
	storage[keyFolder] = dir
	storage[keyFile] = filepath.Join(dir, "home.scenra")
	return storage
}
