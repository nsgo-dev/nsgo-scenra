package scenraview

import (
	"context"
	"errors"
	"image"
	"io/fs"
	"math"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/oneo-me/nsgo-scenra/flowfile"
)

// Models draws the 3D models of designs with a 3D engine of the host's, which scenraview links none of itself. Where a host gives none, a model is a placeholder its text describes.
type Models interface {
	// View draws m on an editor's canvas, filling the view holding it, with nothing behind it. It follows the files m is built from, keeping the last model that built while they do not. Its drawing is a still picture but for while it spins or the user turns it.
	View(cx *core.Scope, m Model, look ModelLook) core.Node
	// Render draws m as it is at rest, as a picture of width by height pixels with nothing behind it, building it whole first, which may take over half a minute. Any goroutine may call it.
	Render(ctx context.Context, m Model, width, height int) (*image.RGBA, error)
}

// Model is the 3D model of a file seen from Camera. File is its path on the local disk, or, where Files is set, in Files.
type Model struct {
	File   string
	Files  fs.FS
	Camera flowfile.Camera
}

// ModelLook is how View draws a model, each of its functions followed by what calls it.
type ModelLook struct {
	// Camera is where the model is seen from now, in place of the Model's.
	Camera func() flowfile.Camera
	// Spin is how many degrees a second the model turns from Camera, 0 at rest, and Turning says the user is turning it, so Camera changes at each move.
	Spin    func() float64
	Turning func() bool
	// Zoom is the scale the canvas shows the model at, so its picture is as sharp there.
	Zoom func() float64
	// OnShown hears, on the UI's goroutine, whether there is a model to see, once one first is and as it cannot be built before any was.
	OnShown func(shown bool)
}

// ModelProblem is a diagnostic reported when checking or building a 3D model's source file.
type ModelProblem struct {
	// Severity is "error" or "warning" ("" counts as "error").
	Severity string
	// File is the path of the file holding the problem, "" for the checked model itself.
	File string
	// Line is the 1-based line number in File, 0 when unknown.
	Line int
	// Message describes what is wrong.
	Message string
	// Fix suggests how to resolve the problem, "" for none.
	Fix string
}

// ModelChecker is an optional interface a host's Models may implement to check 3D model sources for problems.
// Implementations should cache results by dependency files and be safe for concurrent use; scenraview calls CheckModel off the UI goroutine.
type ModelChecker interface {
	CheckModel(ctx context.Context, path string) ([]ModelProblem, error)
}

// StandardModelViews are the default six viewpoints rendered for a turnaround sheet, and AllModelViews every standard viewpoint preset ModelRenderer accepts.
var (
	StandardModelViews = []string{"front", "right", "back", "left", "top", "iso"}
	AllModelViews      = []string{"front", "back", "right", "left", "top", "bottom", "iso"}
)

// ModelView is one camera viewpoint for ModelRenderer: either a standard preset Name from AllModelViews, or Camera when Name is empty.
type ModelView struct {
	Name   string
	Camera flowfile.Camera
}

// ModelRenderResult is what ModelRenderer returns for a full-quality model render.
type ModelRenderResult struct {
	// Image is the rendered single view or labelled multi-view sheet, nil when Pending is true or building failed.
	Image *image.RGBA
	// Pending says the full-quality model is still building in the background, so the caller should tell the agent to ask again shortly instead of failing.
	Pending bool
	// Diagnostics are the errors and warnings reported while building the model.
	Diagnostics []ModelProblem
}

// ModelRenderer is an optional interface a host's Models may implement to render a full-quality 3D model from given angles or as a sheet of standard views for agents to inspect.
// Any goroutine may call it.
type ModelRenderer interface {
	RenderModel(ctx context.Context, path string, views []ModelView, size int) (ModelRenderResult, error)
}

// ModelDraftRenderer is an optional interface a host's Models may implement to draw a fast draft of a 3D model before or in place of its full-quality build, such as in QuickLook previews and thumbnails.
// RenderDraft returns (nil, nil) when m has no separate draft stage so the caller proceeds directly to Render.
type ModelDraftRenderer interface {
	RenderDraft(ctx context.Context, m Model, width, height int) (*image.RGBA, error)
}

// modelPixels bounds the side of the picture of a model drawn still, and modelWait how long a capture waits for its models, which take longer to build than images to load; the command line gives up on the app soon after.
const (
	modelPixels = 2048
	modelWait   = 25 * time.Second
)

// modelState is what a model's element shows.
type modelState int

const (
	modelBuilding modelState = iota
	modelShown
	modelFailed
)

// modelDrawing is what a model's element holds: the model at pic, the file its src names, over an icon while it builds and the placeholder when it cannot.
func modelDrawing(cx *core.Scope, el flowfile.Element, key string, pic asset, sel selection) []core.Node {
	state := core.NewSignal(cx, modelBuilding)
	m := Model{File: pic.file, Files: pic.files, Camera: el.Camera()}
	shown := func(ok bool) {
		if ok {
			state.Set(modelShown)
		} else {
			state.Set(modelFailed)
		}
	}
	var drawing core.Node
	if sel.live || sel.follow {
		camera := el.Camera
		if sel.camera != nil {
			camera = func() flowfile.Camera { return sel.camera(key, el) }
		}
		zoom := sel.zoom
		if zoom == nil {
			zoom = func() float64 { return 1 }
		}
		drawing = sel.models.View(cx, m, ModelLook{
			Camera: camera,
			Spin: func() float64 {
				// A model selected rests, so the user turns it from its camera.
				if !sel.live || cx.Env().ReduceMotion() || sel.selected() == key {
					return 0
				}
				return el.Spin()
			},
			Turning: func() bool { return sel.turning != nil && sel.turning() == key },
			Zoom:    zoom,
			OnShown: shown,
		})
	} else {
		drawing = modelPicture{models: sel.models, model: m, maxPixels: sel.maxPixels, loads: sel.loads, wait: sel.wait, deadline: sel.modelDeadline, shown: shown}
	}
	return []core.Node{
		core.Show{When: func() bool { return state.Get() != modelShown }, Then: func(*core.Scope) core.Node {
			return core.View{Class: "absolute inset-0 items-center justify-center",
				StyleFunc: func() core.Style {
					if state.Get() == modelFailed {
						return core.Style{Background: ui.ColorsOf(cx).Inset()}
					}
					return core.Style{}
				},
				Children: []core.Node{core.Dynamic(func(*core.Scope) core.Node {
					icon := lucide.Box
					if state.Get() == modelFailed {
						icon = lucide.PackageX
					}
					return core.Icon{SVG: icon(), Class: "size-8 text-muted-foreground"}
				})}}
		}},
		drawing,
	}
}

// modelPicture is a model drawn still, for what does not play, rendered at the size it lays out at off the UI's goroutine, or, with wait, on it, for a thumbnail drawn at once.
type modelPicture struct {
	models    Models
	model     Model
	maxPixels int
	loads     *imageLoads
	wait      bool
	deadline  time.Time
	shown     func(bool)
}

// Render implements core.Node.
func (p modelPicture) Render(cx *core.Scope) core.Node {
	picture := core.NewSignal[*image.RGBA](cx, nil)
	rendered := p.loads.addModel()
	var size image.Point
	cancel := func() {}
	cx.Cleanup(func() { cancel() })
	laidOut := func(b core.Bounds) {
		at := pixelsOf(b.Size, float64(cx.Env().PixelRatio()), p.maxPixels)
		if at == size || at.X <= 0 || at.Y <= 0 {
			return
		}
		size = at
		cancel()
		ctx, stop := context.WithCancel(cx.Context())
		cancel = stop
		take := func(img *image.RGBA, err error) {
			if ctx.Err() != nil || cx.Disposed() {
				return
			}
			if err == nil && img != nil {
				picture.Set(img)
			}
			p.shown(img != nil && err == nil || picture.GetUntracked() != nil)
			// The picture shows before a capture waiting for it goes on.
			if rendered != nil {
				cx.Post(rendered)
			}
		}
		if p.wait {
			rctx := ctx
			var stopDeadline context.CancelFunc
			if !p.deadline.IsZero() {
				rctx, stopDeadline = context.WithDeadline(ctx, p.deadline)
				defer stopDeadline()
			}
			if rctx.Err() != nil {
				if rendered != nil {
					cx.Post(rendered)
				}
				return
			}
			img, err := renderStillFast(rctx, p.models, p.model, at.X, at.Y)
			if err != nil && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) {
				// Running out of the thumbnail's time budget keeps the box placeholder rather than marking the model broken.
				if rendered != nil {
					cx.Post(rendered)
				}
				return
			}
			take(img, err)
			return
		}
		go func() {
			if p.loads == nil {
				if dr, ok := p.models.(ModelDraftRenderer); ok {
					draft, derr := dr.RenderDraft(ctx, p.model, at.X, at.Y)
					if ctx.Err() != nil {
						return
					}
					if derr != nil {
						if !errors.Is(derr, context.DeadlineExceeded) && !errors.Is(derr, context.Canceled) {
							cx.Post(func() { take(nil, derr) })
							return
						}
					} else if draft != nil {
						cx.Post(func() {
							if ctx.Err() != nil || cx.Disposed() {
								return
							}
							picture.Set(draft)
							p.shown(true)
						})
					}
				}
			}
			img, err := p.models.Render(ctx, p.model, at.X, at.Y)
			cx.Post(func() { take(img, err) })
		}()
	}
	return core.View{Class: "absolute inset-0", OnLayout: laidOut, Children: []core.Node{core.Dynamic(func(*core.Scope) core.Node {
		img := picture.Get()
		if img == nil {
			return core.Group{}
		}
		return core.Image{Source: core.ImageSource{Pixels: img}, ResizeMode: core.Stretch, Class: "absolute inset-0"}
	})}}
}

// renderStillFast tries the full-quality render first within half of ctx's remaining deadline (so fast or cached models render at full quality), and falls back to RenderDraft within the remaining budget if the full build times out.
func renderStillFast(ctx context.Context, models Models, m Model, width, height int) (*image.RGBA, error) {
	dr, hasDraft := models.(ModelDraftRenderer)
	if !hasDraft {
		return models.Render(ctx, m, width, height)
	}
	fullCtx := ctx
	var stopFull context.CancelFunc
	if dl, ok := ctx.Deadline(); ok {
		if rem := time.Until(dl); rem > 0 {
			fullCtx, stopFull = context.WithTimeout(ctx, rem/2)
		}
	}
	img, err := models.Render(fullCtx, m, width, height)
	if stopFull != nil {
		stopFull()
	}
	if err == nil {
		return img, nil
	}
	// Only fall back to a draft when the full build hit its own time slice and the outer budget still has time left.
	if ctx.Err() != nil || !errors.Is(err, context.DeadlineExceeded) {
		return nil, err
	}
	draft, derr := dr.RenderDraft(ctx, m, width, height)
	if derr != nil || draft != nil {
		return draft, derr
	}
	return nil, err
}

// pixelsOf is size in pixels at ratio of them a point, its longer side at most limit, modelPixels when 0.
func pixelsOf(size core.Size, ratio float64, limit int) image.Point {
	if limit <= 0 {
		limit = modelPixels
	}
	w, h := float64(size.Width)*ratio, float64(size.Height)*ratio
	k := min(1, float64(limit)/max(w, h, 1))
	px := func(v float64) int {
		if v <= 0 {
			return 0
		}
		return max(1, int(math.Round(v*k)))
	}
	return image.Point{X: px(w), Y: px(h)}
}

// turnRate is how many degrees a drag turns a model by a point on screen, at any zoom.
const turnRate = .45

// turning is a model the user is turning, by its key, and where it is seen from meanwhile, which its document takes once it is let go.
type turning struct {
	key    string
	camera flowfile.Camera
}

// modelTurner lets the user turn the model selected on the design canvas by dragging it: a layer of the content over the model alone takes the drag before the camera pans, and leaves the wheel, pinches and presses to the camera around it. Nothing else needs the model in front, as it is found by its frame like the selection's mark. It shows while the user may edit the file.
func modelTurner(cx *core.Scope, e *Editor, turn *core.Signal[turning], there func(src string) bool, bounds func(key string) (core.Bounds, bool)) core.Node {
	turns := core.NewMemo(cx, func() string {
		if e.opts.Models == nil || e.Working() || e.Wireframe() {
			return ""
		}
		d := e.cur()
		key := d.element.Get()
		if el, ok := elementOf(d.doc.Get(), key); !ok || el.Kind != "model" || !there(el.Attr("src")) {
			return ""
		}
		return key
	})
	return core.Dynamic(func(cx *core.Scope) core.Node {
		key := turns.Get()
		if key == "" {
			return core.Group{}
		}
		cx.Cleanup(func() { turn.Set(turning{}) })
		var from core.Point
		var start flowfile.Camera
		var d *document
		return core.View{TestID: "design-turn", NoFocus: true,
			StyleFunc: func() core.Style {
				b, ok := bounds(key)
				if !ok {
					return core.Style{Display: core.DisplayNone}
				}
				st := core.Style{Position: core.Absolute, Left: core.Pt(b.Origin.X), Top: core.Pt(b.Origin.Y), Width: core.Pt(b.Size.Width), Height: core.Pt(b.Size.Height), Cursor: core.CursorMove}
				if turn.Get().key != "" {
					st.Cursor = core.CursorGrabbing
				}
				return st
			},
			OnPan: func(ev core.PanEvent) {
				switch ev.Phase {
				case core.GestureBegan:
					d = e.shown()
					el, ok := elementOf(d.doc.GetUntracked(), key)
					if !ok {
						d = nil
						return
					}
					from, start = ev.PagePosition, el.Camera()
					turn.Set(turning{key, start})
				case core.GestureChanged, core.GestureEnded:
					if d == nil {
						return
					}
					now := start.Turned(-float64(ev.PagePosition.X-from.X)*turnRate, float64(ev.PagePosition.Y-from.Y)*turnRate)
					if ev.Phase == core.GestureChanged {
						turn.Set(turning{key, now})
						return
					}
					e.cx.Batch(func() {
						e.setCamera(d, key, now.Rounded())
						turn.Set(turning{})
					})
				case core.GestureCancelled:
					turn.Set(turning{})
				}
			}}
	})
}

// setCamera has the model at key of d seen from c, as a change undo reverts, unless an agent is at work or d no longer shows.
func (e *Editor) setCamera(d *document, key string, c flowfile.Camera) {
	f := d.doc.GetUntracked()
	el, ok := elementOf(f, key)
	screen, path, _ := splitKey(key)
	if !ok || el.Kind != "model" || el.Camera() == c || e.locked() || d != e.shown() {
		return
	}
	els, err := flowfile.SetAttr(f.Screens[screen].UI, path, "camera", c.String())
	if err != nil {
		return
	}
	f.Screens = slices.Clone(f.Screens)
	f.Screens[screen].UI = els
	d.change(f, "")
}

// drawnText is f as text telling the canvas when to draw it again: without the cameras of its own models, which those drawn from it follow, so a turned model keeps what it has built rather than starting over.
func drawnText(f flowfile.File) string {
	f = f.Clone()
	for _, s := range f.Screens {
		walk(s.UI, func(el flowfile.Element) {
			if el.Kind == "model" {
				delete(el.Attrs, "camera")
			}
		})
	}
	return f.Format()
}
