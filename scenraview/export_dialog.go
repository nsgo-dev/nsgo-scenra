package scenraview

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/nsgo-dev/nsgo-scenra/scenraview/locales"
)

type exportFormat string

const (
	exportFormatPNG  exportFormat = "png"
	exportFormatJPEG exportFormat = "jpeg"
)

func (f exportFormat) ext() string {
	if f == exportFormatJPEG {
		return ".jpg"
	}
	return ".png"
}

func (f exportFormat) mime() string {
	if f == exportFormatJPEG {
		return "image/jpeg"
	}
	return "image/png"
}

type exportSizeMode string

const (
	exportSizeScaled exportSizeMode = "scaled"
	exportSizeCustom exportSizeMode = "custom"
)

const (
	exportDefaultQuality = 85
	exportMinQuality     = 1
	exportMaxQuality     = 100
	exportDefaultScale   = 100
	exportMinScale       = 10
	exportMaxScale       = 400
	exportMinDimension   = 1
	// exportMaxDimension and exportMaxPixels bound what an export is enlarged to, so that its pixels fit in memory. A capture already beyond them still exports at its own size.
	exportMaxDimension = 16384
	exportMaxPixels    = 100_000_000
	// exportMaxTyped is the most the size fields take, the largest side a JPEG can have.
	exportMaxTyped = 65535
)

// errExportSuperseded stops an encoding whose options have changed since.
var errExportSuperseded = errors.New("export superseded")

type exportSpec struct {
	format  exportFormat
	quality int
	width   int
	height  int
}

// exportScaleCache retains the last image resampled or flattened, so that
// dragging JPEG quality re-encodes without repeating either.
type exportScaleCache struct {
	width  int
	height int
	format exportFormat
	matte  color.RGBA
	img    image.Image
}

// exportLimits is the longest side and the most pixels an image captured at
// origW × origH exports with.
func exportLimits(origW, origH int) (side, pixels int) {
	return max(exportMaxDimension, origW, origH), max(exportMaxPixels, origW*origH)
}

// fitDimensions scales origW × origH by factor, or by the most the limits
// allow, keeping its aspect ratio.
func fitDimensions(origW, origH int, factor float64) (int, int) {
	if origW <= 0 || origH <= 0 {
		return 0, 0
	}
	w, h := float64(origW), float64(origH)
	side, pixels := exportLimits(origW, origH)
	factor = min(factor, float64(side)/max(w, h), math.Sqrt(float64(pixels)/(w*h)))
	return max(exportMinDimension, int(math.Round(w*factor))), max(exportMinDimension, int(math.Round(h*factor)))
}

func scaledDimensions(origW, origH, pct int) (int, int) {
	return fitDimensions(origW, origH, float64(min(max(pct, exportMinScale), exportMaxScale))/100)
}

// boundedDimension holds one side of an image captured at origW × origH to
// the limits, given the other side.
func boundedDimension(value, other, origW, origH int) int {
	side, pixels := exportLimits(origW, origH)
	return max(exportMinDimension, min(value, side, pixels/max(other, 1)))
}

// supersedableWriter collects an encoding until superseded says it is no
// longer wanted, which ends it with errExportSuperseded.
type supersedableWriter struct {
	bytes.Buffer
	superseded func() bool
}

func (w *supersedableWriter) Write(p []byte) (int, error) {
	if w.superseded() {
		return 0, errExportSuperseded
	}
	return w.Buffer.Write(p)
}

// encodeExportImage scales and encodes sourceImg according to spec, ending
// early with errExportSuperseded once superseded reports true.
// When spec is PNG at the original pixel dimensions, sourcePNG is returned directly.
func encodeExportImage(sourcePNG []byte, sourceImg image.Image, spec exportSpec, matte color.RGBA, cache *exportScaleCache, superseded func() bool) ([]byte, error) {
	if sourceImg == nil {
		return nil, errors.New("no image to export")
	}
	if spec.width < exportMinDimension || spec.height < exportMinDimension {
		return nil, errors.New("invalid export dimensions")
	}
	origB := sourceImg.Bounds()
	original := spec.width == origB.Dx() && spec.height == origB.Dy()
	if spec.format == exportFormatPNG && original && len(sourcePNG) > 0 {
		return sourcePNG, nil
	}

	matte.A = 0xff
	var img image.Image
	switch {
	case spec.format == exportFormatPNG && original:
		img = sourceImg
	case cache.img != nil && cache.width == spec.width && cache.height == spec.height && cache.format == spec.format && (spec.format == exportFormatPNG || cache.matte == matte):
		img = cache.img
	default:
		// The one kept goes first, so that both are never in memory.
		*cache = exportScaleCache{}
		// The scaler draws fast only into an image.RGBA.
		dst := image.NewRGBA(image.Rect(0, 0, spec.width, spec.height))
		op := draw.Src
		if spec.format == exportFormatJPEG {
			draw.Draw(dst, dst.Bounds(), image.NewUniform(matte), image.Point{}, draw.Src)
			op = draw.Over
		}
		if original {
			draw.Draw(dst, dst.Bounds(), sourceImg, origB.Min, op)
		} else {
			xdraw.CatmullRom.Scale(dst, dst.Bounds(), sourceImg, origB, op, nil)
		}
		img = dst
		*cache = exportScaleCache{width: spec.width, height: spec.height, format: spec.format, matte: matte, img: dst}
	}
	if superseded() {
		return nil, errExportSuperseded
	}

	buf := supersedableWriter{superseded: superseded}
	var err error
	if spec.format == exportFormatJPEG {
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: min(max(spec.quality, exportMinQuality), exportMaxQuality)})
	} else {
		err = png.Encode(&buf, img)
	}
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// exportState holds the Export dialog's options, live preview encoding state,
// and remembered format/quality/scale defaults.
type exportState struct {
	e  *Editor
	cx *core.Scope

	// Persisted user preferences.
	format   *core.Signal[exportFormat]
	quality  *core.Signal[int]
	scalePct *core.Signal[int]

	// Active dialog session state.
	open         *core.Signal[bool]
	stem         *core.Signal[string]
	sizeMode     *core.Signal[exportSizeMode]
	customW      *core.Signal[int]
	customH      *core.Signal[int]
	lockAspect   *core.Signal[bool]
	origW        *core.Signal[int]
	origH        *core.Signal[int]
	capturing    *core.Signal[bool]
	captureErr   *core.Signal[string]
	encoding     *core.Signal[bool]
	previewBytes *core.Signal[int64]
	previewErr   *core.Signal[string]
	saving       *core.Signal[bool]

	mu            sync.Mutex
	session       uint64
	workerSession uint64
	sourcePNG     []byte
	sourceImg     image.Image
	matte         color.RGBA
	cache         exportScaleCache
	encodedSpec   exportSpec
	encodedData   []byte
	// wanted is what the options ask for now: an encoding of anything else is stale.
	wanted      exportSpec
	pendingSpec *exportSpec
	pendingSave bool
}

func newExportState(cx *core.Scope, e *Editor, rememberPrefix string) *exportState {
	s := &exportState{
		e:            e,
		cx:           cx,
		format:       core.NewSignal(cx, exportFormatPNG),
		quality:      core.NewSignal(cx, exportDefaultQuality),
		scalePct:     core.NewSignal(cx, exportDefaultScale),
		open:         core.NewSignal(cx, false),
		stem:         core.NewSignal(cx, ""),
		sizeMode:     core.NewSignal(cx, exportSizeScaled),
		customW:      core.NewSignal(cx, 0),
		customH:      core.NewSignal(cx, 0),
		lockAspect:   core.NewSignal(cx, true),
		origW:        core.NewSignal(cx, 0),
		origH:        core.NewSignal(cx, 0),
		capturing:    core.NewSignal(cx, false),
		captureErr:   core.NewSignal(cx, ""),
		encoding:     core.NewSignal(cx, false),
		previewBytes: core.NewSignal(cx, int64(-1)),
		previewErr:   core.NewSignal(cx, ""),
		saving:       core.NewSignal(cx, false),
	}
	if rememberPrefix != "" {
		rememberText(cx, rememberPrefix+".exportFormat", s.format,
			func(f exportFormat) string {
				if f == exportFormatJPEG {
					return string(exportFormatJPEG)
				}
				return ""
			},
			func(v string) exportFormat {
				if v == string(exportFormatJPEG) {
					return exportFormatJPEG
				}
				return exportFormatPNG
			},
		)
		rememberText(cx, rememberPrefix+".exportQuality", s.quality,
			func(q int) string {
				if q == exportDefaultQuality {
					return ""
				}
				return strconv.Itoa(q)
			},
			func(v string) int {
				q, err := strconv.Atoi(v)
				if err != nil {
					return exportDefaultQuality
				}
				return min(max(q, exportMinQuality), exportMaxQuality)
			},
		)
		rememberText(cx, rememberPrefix+".exportScale", s.scalePct,
			func(p int) string {
				if p == exportDefaultScale {
					return ""
				}
				return strconv.Itoa(p)
			},
			func(v string) int {
				p, err := strconv.Atoi(v)
				if err != nil {
					return exportDefaultScale
				}
				return min(max(p, exportMinScale), exportMaxScale)
			},
		)
	}

	cx.Effect(func() {
		if !s.open.Get() || s.capturing.Get() {
			return
		}
		if s.origW.Get() <= 0 || s.origH.Get() <= 0 {
			return
		}
		// Subscribe to every option that affects output bytes.
		_ = s.format.Get()
		_ = s.quality.Get()
		_ = s.sizeMode.Get()
		_ = s.scalePct.Get()
		_ = s.customW.Get()
		_ = s.customH.Get()
		core.Untracked(cx, func() bool {
			s.syncEncode()
			return true
		})
	})

	return s
}

func (s *exportState) targetDims() (int, int) {
	ow, oh := s.origW.Get(), s.origH.Get()
	if ow <= 0 || oh <= 0 {
		return 0, 0
	}
	if s.sizeMode.Get() == exportSizeCustom {
		return max(s.customW.Get(), exportMinDimension), max(s.customH.Get(), exportMinDimension)
	}
	return scaledDimensions(ow, oh, s.scalePct.Get())
}

func (s *exportState) currentSpecUntracked() (exportSpec, bool) {
	var w, h int
	s.cx.Untrack(func() { w, h = s.targetDims() })
	if w <= 0 || h <= 0 {
		return exportSpec{}, false
	}
	f := s.format.GetUntracked()
	q := 0
	if f == exportFormatJPEG {
		q = min(max(s.quality.GetUntracked(), exportMinQuality), exportMaxQuality)
	}
	return exportSpec{format: f, quality: q, width: w, height: h}, true
}

func (s *exportState) beginSession(stem string, matte color.RGBA) uint64 {
	s.mu.Lock()
	s.session++
	sid := s.session
	s.sourcePNG = nil
	s.sourceImg = nil
	s.matte = matte
	s.cache = exportScaleCache{}
	s.encodedSpec = exportSpec{}
	s.encodedData = nil
	s.wanted = exportSpec{}
	s.pendingSpec = nil
	s.pendingSave = false
	s.mu.Unlock()

	s.stem.Set(stem)
	s.sizeMode.Set(exportSizeScaled)
	s.lockAspect.Set(true)
	s.origW.Set(0)
	s.origH.Set(0)
	s.customW.Set(0)
	s.customH.Set(0)
	s.capturing.Set(true)
	s.captureErr.Set("")
	s.encoding.Set(false)
	s.previewBytes.Set(-1)
	s.previewErr.Set("")
	s.saving.Set(false)
	s.open.Set(true)
	return sid
}

func (s *exportState) finishCapture(sid uint64, data []byte, err error) {
	s.mu.Lock()
	if s.session != sid {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()

	if err != nil {
		s.capturing.Set(false)
		s.captureErr.Set(err.Error())
		return
	}
	go func() {
		img, decErr := png.Decode(bytes.NewReader(data))
		s.cx.Post(func() {
			s.mu.Lock()
			if s.session != sid {
				s.mu.Unlock()
				return
			}
			if decErr != nil {
				s.mu.Unlock()
				s.capturing.Set(false)
				s.captureErr.Set(decErr.Error())
				return
			}
			s.sourcePNG = data
			s.sourceImg = img
			s.cache = exportScaleCache{}
			s.encodedSpec = exportSpec{}
			s.encodedData = nil
			s.mu.Unlock()

			b := img.Bounds()
			ow, oh := b.Dx(), b.Dy()
			s.origW.Set(ow)
			s.origH.Set(oh)
			cw, ch := scaledDimensions(ow, oh, s.scalePct.GetUntracked())
			s.customW.Set(cw)
			s.customH.Set(ch)
			s.capturing.Set(false)
			s.syncEncode()
		})
	}()
}

func (s *exportState) close() {
	s.mu.Lock()
	s.session++
	s.sourcePNG = nil
	s.sourceImg = nil
	s.cache = exportScaleCache{}
	s.encodedSpec = exportSpec{}
	s.encodedData = nil
	s.wanted = exportSpec{}
	s.pendingSpec = nil
	s.pendingSave = false
	s.mu.Unlock()

	s.capturing.Set(false)
	s.encoding.Set(false)
	s.saving.Set(false)
	s.open.Set(false)
}

func (s *exportState) setSizeMode(mode exportSizeMode) {
	if mode == s.sizeMode.GetUntracked() {
		return
	}
	if mode == exportSizeCustom {
		ow, oh := s.origW.GetUntracked(), s.origH.GetUntracked()
		if ow > 0 && oh > 0 {
			w, h := scaledDimensions(ow, oh, s.scalePct.GetUntracked())
			s.customW.Set(w)
			s.customH.Set(h)
		}
	}
	s.sizeMode.Set(mode)
}

func (s *exportState) setCustomWidth(w int) {
	ow, oh := s.origW.GetUntracked(), s.origH.GetUntracked()
	if ow <= 0 || oh <= 0 {
		return
	}
	if s.lockAspect.GetUntracked() {
		s.setCustomSize(fitDimensions(ow, oh, float64(max(w, exportMinDimension))/float64(ow)))
		return
	}
	s.customW.Set(boundedDimension(w, s.customH.GetUntracked(), ow, oh))
}

func (s *exportState) setCustomHeight(h int) {
	ow, oh := s.origW.GetUntracked(), s.origH.GetUntracked()
	if ow <= 0 || oh <= 0 {
		return
	}
	if s.lockAspect.GetUntracked() {
		s.setCustomSize(fitDimensions(ow, oh, float64(max(h, exportMinDimension))/float64(oh)))
		return
	}
	s.customH.Set(boundedDimension(h, s.customW.GetUntracked(), ow, oh))
}

func (s *exportState) setCustomSize(w, h int) {
	s.customW.Set(w)
	s.customH.Set(h)
}

func (s *exportState) toggleLockAspect() {
	next := !s.lockAspect.GetUntracked()
	s.lockAspect.Set(next)
	if next {
		s.setCustomWidth(s.customW.GetUntracked())
	}
}

func (s *exportState) syncEncode() {
	spec, ok := s.currentSpecUntracked()
	if !ok {
		return
	}
	s.mu.Lock()
	if s.sourceImg == nil {
		s.mu.Unlock()
		return
	}
	s.wanted = spec
	if s.encodedSpec == spec && len(s.encodedData) > 0 {
		s.pendingSpec = nil
		n := int64(len(s.encodedData))
		data := s.encodedData
		save := s.pendingSave
		s.pendingSave = false
		s.mu.Unlock()
		s.encoding.Set(false)
		s.previewBytes.Set(n)
		s.previewErr.Set("")
		if save {
			s.saveEncoded(spec, data)
		}
		return
	}
	origB := s.sourceImg.Bounds()
	if spec.format == exportFormatPNG && spec.width == origB.Dx() && spec.height == origB.Dy() && len(s.sourcePNG) > 0 {
		s.pendingSpec = nil
		s.encodedSpec = spec
		s.encodedData = s.sourcePNG
		n := int64(len(s.sourcePNG))
		data := s.sourcePNG
		save := s.pendingSave
		s.pendingSave = false
		s.mu.Unlock()
		s.encoding.Set(false)
		s.previewBytes.Set(n)
		s.previewErr.Set("")
		if save {
			s.saveEncoded(spec, data)
		}
		return
	}
	specCopy := spec
	s.pendingSpec = &specCopy
	sid := s.session
	start := s.workerSession != sid
	if start {
		s.workerSession = sid
	}
	s.mu.Unlock()

	s.encoding.Set(true)
	s.previewErr.Set("")
	if start {
		go s.encodeLoop(sid)
	}
}

func (s *exportState) encodeLoop(sid uint64) {
	for {
		s.mu.Lock()
		if s.session != sid || s.pendingSpec == nil || s.sourceImg == nil {
			if s.workerSession == sid {
				s.workerSession = 0
			}
			s.mu.Unlock()
			return
		}
		spec := *s.pendingSpec
		s.pendingSpec = nil
		srcPNG := s.sourcePNG
		srcImg := s.sourceImg
		matte := s.matte
		cache := s.cache
		// The encoding holds the only reference, to drop it before it makes another.
		s.cache = exportScaleCache{}
		s.mu.Unlock()

		data, err := encodeExportImage(srcPNG, srcImg, spec, matte, &cache, func() bool {
			s.mu.Lock()
			defer s.mu.Unlock()
			return s.session != sid || s.wanted != spec
		})

		s.mu.Lock()
		if s.session != sid {
			s.mu.Unlock()
			return
		}
		s.cache = cache
		if s.wanted != spec || errors.Is(err, errExportSuperseded) {
			// What is wanted now is pending, or was encoded already.
			s.mu.Unlock()
			continue
		}
		if err == nil {
			s.encodedSpec = spec
			s.encodedData = data
		}
		s.pendingSpec = nil
		s.workerSession = 0
		s.mu.Unlock()
		s.cx.Post(func() { s.finishEncode(sid, spec, data, err) })
		return
	}
}

func (s *exportState) finishEncode(sid uint64, spec exportSpec, data []byte, err error) {
	s.mu.Lock()
	if s.session != sid || s.wanted != spec {
		s.mu.Unlock()
		return
	}
	save := s.pendingSave
	s.pendingSave = false
	s.mu.Unlock()

	if err != nil {
		s.encoding.Set(false)
		s.previewErr.Set(err.Error())
		if save {
			s.saving.Set(false)
			s.e.showExportError(err)
		}
		return
	}
	s.encoding.Set(false)
	s.previewBytes.Set(int64(len(data)))
	s.previewErr.Set("")
	if save {
		s.saveEncoded(spec, data)
	}
}

func (s *exportState) confirm() {
	if s.capturing.GetUntracked() || s.captureErr.GetUntracked() != "" || s.saving.GetUntracked() {
		return
	}
	spec, ok := s.currentSpecUntracked()
	if !ok {
		return
	}
	s.mu.Lock()
	if s.encodedSpec == spec && len(s.encodedData) > 0 {
		data := s.encodedData
		s.mu.Unlock()
		s.saveEncoded(spec, data)
		return
	}
	s.pendingSave = true
	s.mu.Unlock()
	s.saving.Set(true)
	s.syncEncode()
}

func (s *exportState) saveEncoded(spec exportSpec, data []byte) {
	s.saving.Set(true)
	s.mu.Lock()
	sid := s.session
	s.mu.Unlock()
	name := sanitizeExportName(s.stem.GetUntracked()) + spec.format.ext()
	s.cx.SaveFile(core.SaveOptions{Name: name, MIME: spec.format.mime(), Data: data}, func(saved bool, path string, err error) {
		// The folder may have changed meanwhile, and another export begun.
		s.mu.Lock()
		same := s.session == sid
		s.mu.Unlock()
		if same {
			s.saving.Set(false)
		}
		if err != nil {
			s.e.showExportError(err)
			return
		}
		if !saved {
			return
		}
		if same {
			s.close()
		}
		shown := name
		if path != "" {
			shown = filepath.Base(path)
		}
		s.e.toasts.Show(ui.ToastContent{Type: ui.ToastSuccess, Title: locales.For(s.cx).Exported(shown)})
	})
}

func formatPercent(v float64) string {
	return fmt.Sprintf("%d%%", int(math.Round(v)))
}

func parsePercent(s string) (float64, bool) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "%"))
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil && !math.IsNaN(v) && !math.IsInf(v, 0)
}

type exportChoice[T comparable] struct {
	value  T
	label  string
	testID string
}

// exportDropdown renders a field-styled trigger that opens a checked menu,
// marking the active choice with a checkmark instead of a filled selected bar.
func exportDropdown[T comparable](cx *core.Scope, value func() T, onChange func(T), disabled func() bool, label, testID string, choices []exportChoice[T]) core.Node {
	open := core.NewSignal(cx, false)
	currentLabel := func() string {
		v := value()
		for _, c := range choices {
			if c.value == v {
				return c.label
			}
		}
		return ""
	}
	face := core.View{
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          6,
			Width:        core.Pct(100),
			Height:       core.Pt(ui.ButtonHeight),
			Padding:      core.Edges{Left: 10, Right: 8},
			CornerRadius: ui.RadiusControl,
			BorderCurve:  core.BorderCurveContinuous,
			BorderWidth:  1,
			Background:   core.ColorSurface,
			GroupStyle: &core.GroupStyle{
				Hover:  &core.Style{Background: core.ColorSurfaceHover},
				Active: &core.Style{Background: core.ColorSurfacePressed},
			},
		},
		StyleFunc: func() core.Style {
			st := core.Style{BorderColor: ui.ColorFieldBorder}
			if open.Get() {
				st.BorderColor = core.ColorAccent
			}
			if disabled != nil && disabled() {
				st.Opacity = core.Alpha(0.5)
			}
			return st
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: currentLabel,
				MaxLines:    1,
				Style:       ui.TypeBody.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Color: core.ColorText}),
			},
			core.Icon{
				SVG:   lucide.ChevronDown(),
				Style: core.Style{Width: core.Pt(14), Height: core.Pt(14), FlexShrink: core.NoShrink, Color: core.ColorTextMuted},
			},
		},
	}
	items := make([]core.Node, 0, len(choices))
	for _, c := range choices {
		c := c
		trailing := core.Show{
			When: func() bool { return value() == c.value },
			Then: func(*core.Scope) core.Node {
				return core.Icon{
					SVG:   lucide.Check(),
					Style: core.Style{Width: core.Pt(12), Height: core.Pt(12), FlexShrink: core.NoShrink, Color: core.ColorAccent},
				}
			},
			Else: func(*core.Scope) core.Node {
				return core.View{Style: core.Style{Width: core.Pt(12), Height: core.Pt(12), FlexShrink: core.NoShrink}}
			},
		}
		items = append(items, ui.MenuItem{
			Text:     c.label,
			Trailing: trailing,
			Disabled: disabled,
			OnSelect: func() { onChange(c.value) },
			TestID:   c.testID,
		})
	}
	return ui.Menu{
		Open: open.Get,
		OnOpenChange: func(o bool, _ base.Reason) {
			if o && disabled != nil && disabled() {
				return
			}
			open.Set(o)
		},
		Trigger:   ui.Button{Style: core.Style{Width: core.Pct(100)}},
		Face:      face,
		Label:     label,
		Placement: core.PlaceBottom,
		Align:     core.AlignStart,
		Children:  items,
		TestID:    testID,
	}
}

func exportDialog(cx *core.Scope, e *Editor) core.Node {
	tr := locales.For(cx)
	s := e.export

	const labelW core.Points = 72
	const rowGap core.Points = 10

	formRow := func(label string, control core.Node) core.Node {
		var lead core.Node
		if label != "" {
			lead = core.Text{
				Content:  label,
				MaxLines: 1,
				Style:    ui.TypeBody.Merge(core.Style{Width: core.Pt(labelW), FlexShrink: core.NoShrink, TextAlign: core.TextAlignRight, Color: core.ColorText}),
			}
		} else {
			lead = core.View{Style: core.Style{Width: core.Pt(labelW), FlexShrink: core.NoShrink}}
		}
		return core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: rowGap},
			Children: []core.Node{
				lead,
				core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}, Children: []core.Node{control}},
			},
		}
	}

	disabled := func() bool {
		return s.capturing.Get() || s.captureErr.Get() != "" || s.saving.Get()
	}

	formatSelect := exportDropdown(cx,
		func() exportFormat { return s.format.Get() },
		s.format.Set,
		s.saving.Get,
		tr.ExportFormat(),
		"export-format",
		[]exportChoice[exportFormat]{
			{value: exportFormatPNG, label: "PNG", testID: "export-format-png"},
			{value: exportFormatJPEG, label: "JPEG", testID: "export-format-jpeg"},
		},
	)

	qualityControl := core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10},
		Children: []core.Node{
			ui.Slider{
				Min:   10,
				Max:   100,
				Step:  5,
				Value: func() float64 { return float64(s.quality.Get()) },
				OnChange: func(v float64) {
					s.quality.Set(min(max(int(math.Round(v)), exportMinQuality), exportMaxQuality))
				},
				Disabled:  s.saving.Get,
				Label:     tr.ExportQuality(),
				ValueText: formatPercent,
				TestID:    "export-quality",
				Style:     core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(80)},
			},
			ui.NumberInput{
				Min:          exportMinQuality,
				Max:          exportMaxQuality,
				Step:         1,
				NoSnap:       true,
				HideSteppers: true,
				Format:       formatPercent,
				Parse:        parsePercent,
				Value:        func() float64 { return float64(s.quality.Get()) },
				OnChange: func(v float64) {
					s.quality.Set(min(max(int(math.Round(v)), exportMinQuality), exportMaxQuality))
				},
				Disabled: s.saving.Get,
				Label:    tr.ExportQuality(),
				TestID:   "export-quality-input",
				Style:    core.Style{Width: core.Pt(58), FlexShrink: core.NoShrink, FontVariant: core.FontTabularNums},
			},
		},
	}

	sizeModeSelect := exportDropdown(cx,
		func() exportSizeMode { return s.sizeMode.Get() },
		s.setSizeMode,
		s.saving.Get,
		tr.ExportSize(),
		"export-size-mode",
		[]exportChoice[exportSizeMode]{
			{value: exportSizeScaled, label: tr.ExportSizeScaled(), testID: "export-size-scaled"},
			{value: exportSizeCustom, label: tr.ExportSizeCustom(), testID: "export-size-custom"},
		},
	)

	scaledControl := ui.NumberInput{
		Min:    exportMinScale,
		Max:    exportMaxScale,
		Step:   10,
		NoSnap: true,
		Format: formatPercent,
		Parse:  parsePercent,
		Value:  func() float64 { return float64(s.scalePct.Get()) },
		OnChange: func(v float64) {
			s.scalePct.Set(min(max(int(math.Round(v)), exportMinScale), exportMaxScale))
		},
		Disabled: s.saving.Get,
		Label:    tr.ExportScale(),
		TestID:   "export-scale",
		Style:    core.Style{Width: core.Pt(112), FontVariant: core.FontTabularNums},
	}

	lockIcon := func() *core.SVG {
		if s.lockAspect.Get() {
			return lucide.Link2()
		}
		return lucide.Unlink2()
	}
	lockTint := func() core.Color {
		if s.lockAspect.Get() {
			return core.ColorAccent
		}
		return core.ColorTextMuted
	}

	customControl := core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
		Children: []core.Node{
			ui.NumberInput{
				LeadingText:  tr.ExportWidthMark(),
				Min:          exportMinDimension,
				Max:          exportMaxTyped,
				Step:         1,
				NoSnap:       true,
				HideSteppers: true,
				Value:        func() float64 { return float64(s.customW.Get()) },
				OnChange: func(v float64) {
					s.setCustomWidth(int(math.Round(v)))
				},
				Disabled: disabled,
				Label:    tr.ExportWidth(),
				TestID:   "export-width",
				Style:    core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Width: core.Pt(0), FontVariant: core.FontTabularNums},
			},
			ui.IconButton{
				Icon:     lockIcon,
				Tint:     lockTint,
				Selected: s.lockAspect.Get,
				Label:    tr.ExportLockAspect(),
				Disabled: disabled,
				OnPress:  s.toggleLockAspect,
				TestID:   "export-lock-aspect",
			},
			ui.NumberInput{
				LeadingText:  tr.ExportHeightMark(),
				Min:          exportMinDimension,
				Max:          exportMaxTyped,
				Step:         1,
				NoSnap:       true,
				HideSteppers: true,
				Value:        func() float64 { return float64(s.customH.Get()) },
				OnChange: func(v float64) {
					s.setCustomHeight(int(math.Round(v)))
				},
				Disabled: disabled,
				Label:    tr.ExportHeight(),
				TestID:   "export-height",
				Style:    core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Width: core.Pt(0), FontVariant: core.FontTabularNums},
			},
			core.Text{
				Content:  tr.ExportPixels(),
				MaxLines: 1,
				Style:    ui.TypeCaption.Merge(core.Style{FlexShrink: core.NoShrink, Color: core.ColorTextMuted}),
			},
		},
	}

	summaryRow := core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            6,
			Margin:         core.Edges{Top: 6},
			MinHeight:      core.Pt(18),
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				if s.capturing.Get() {
					return core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
						Children: []core.Node{
							ui.Spinner{Variant: ui.SpinnerSpokes, Size: 12, Label: tr.ExportRendering()},
							core.Text{
								Content: tr.ExportRendering(),
								TestID:  "export-file-size",
								Style:   ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted}),
							},
						},
					}
				}
				if errMsg := s.captureErr.Get(); errMsg != "" {
					return core.Text{
						Content: errMsg,
						TestID:  "export-error",
						Style:   ui.TypeCaption.Merge(core.Style{Color: core.ColorDanger}),
					}
				}
				if errMsg := s.previewErr.Get(); errMsg != "" {
					return core.Text{
						Content: errMsg,
						TestID:  "export-error",
						Style:   ui.TypeCaption.Merge(core.Style{Color: core.ColorDanger}),
					}
				}
				w, h := s.targetDims()
				if w <= 0 || h <= 0 {
					return core.Group{}
				}
				sizeText := "…"
				if n := s.previewBytes.Get(); n >= 0 {
					sizeText = fileSize(n)
				}
				text := fmt.Sprintf("%s %s – %d × %d %s", tr.ExportFileSize(), sizeText, w, h, tr.ExportPixels())
				children := []core.Node{
					core.Text{
						Content: text,
						TestID:  "export-file-size",
						Style:   ui.TypeCaption.Merge(core.Style{FontVariant: core.FontTabularNums, Color: core.ColorTextMuted}),
					},
				}
				if s.encoding.Get() {
					children = append(children, ui.Spinner{Variant: ui.SpinnerSpokes, Size: 11})
				}
				return core.View{
					Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
					Children: children,
				}
			}),
		},
	}

	return ui.Dialog{
		Open: s.open.Get,
		OnOpenChange: func(o bool, _ base.Reason) {
			if !o {
				s.close()
			}
		},
		Title:  tr.ExportTitle(),
		TestID: "export-dialog",
		Style:  core.Style{Width: core.Pt(380)},
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					formRow(tr.ExportFormat(), formatSelect),
					core.Show{
						When: func() bool { return s.format.Get() == exportFormatJPEG },
						Then: func(*core.Scope) core.Node {
							return formRow(tr.ExportQuality(), qualityControl)
						},
					},
					formRow(tr.ExportSize(), sizeModeSelect),
					core.Show{
						When: func() bool { return s.sizeMode.Get() == exportSizeScaled },
						Then: func(*core.Scope) core.Node {
							return formRow("", scaledControl)
						},
						Else: func(*core.Scope) core.Node {
							return formRow("", customControl)
						},
					},
					summaryRow,
				},
			},
		},
		Footer: []core.Node{
			ui.Button{
				Text:     tr.Cancel(),
				Variant:  ui.ButtonSecondary,
				Disabled: s.saving.Get,
				OnPress:  s.close,
				TestID:   "export-cancel",
			},
			ui.Button{
				Text:      tr.ExportAction(),
				Variant:   ui.ButtonPrimary,
				AutoFocus: true,
				Disabled:  disabled,
				Busy:      s.saving.Get,
				OnPress:   s.confirm,
				TestID:    "export-confirm",
			},
		},
	}
}
