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
	exportMaxDimension   = 16384
)

type exportSpec struct {
	format  exportFormat
	quality int
	width   int
	height  int
}

// exportScaleCache retains the last resampled and matte-composited images so
// dragging JPEG quality re-encodes without repeating resampling or compositing.
type exportScaleCache struct {
	width  int
	height int
	scaled image.Image
	matte  color.RGBA
	opaque *image.RGBA
}

func scaledDimensions(origW, origH, pct int) (int, int) {
	if origW <= 0 || origH <= 0 {
		return 0, 0
	}
	pct = min(max(pct, exportMinScale), exportMaxScale)
	w := max(exportMinDimension, int(math.Round(float64(origW)*float64(pct)/100)))
	h := max(exportMinDimension, int(math.Round(float64(origH)*float64(pct)/100)))
	return min(w, exportMaxDimension), min(h, exportMaxDimension)
}

func proportionalDimension(value, from, to int) int {
	if from <= 0 || to <= 0 {
		return min(max(value, exportMinDimension), exportMaxDimension)
	}
	v := int(math.Round(float64(value) * float64(to) / float64(from)))
	return min(max(v, exportMinDimension), exportMaxDimension)
}

func compositeOverMatte(img image.Image, matte color.RGBA) *image.RGBA {
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	matte.A = 0xff
	draw.Draw(dst, dst.Bounds(), image.NewUniform(matte), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Over)
	return dst
}

// encodeExportImage scales and encodes sourceImg according to spec.
// When spec is PNG at the original pixel dimensions, sourcePNG is returned directly.
func encodeExportImage(sourcePNG []byte, sourceImg image.Image, spec exportSpec, matte color.RGBA, cache *exportScaleCache) ([]byte, error) {
	if sourceImg == nil {
		return nil, errors.New("no image to export")
	}
	if spec.width < exportMinDimension || spec.height < exportMinDimension {
		return nil, errors.New("invalid export dimensions")
	}
	origB := sourceImg.Bounds()
	origW, origH := origB.Dx(), origB.Dy()
	if spec.format == exportFormatPNG && spec.width == origW && spec.height == origH && len(sourcePNG) > 0 {
		return sourcePNG, nil
	}

	var img image.Image
	switch {
	case spec.width == origW && spec.height == origH:
		img = sourceImg
	case cache != nil && cache.scaled != nil && cache.width == spec.width && cache.height == spec.height:
		img = cache.scaled
	default:
		dst := image.NewNRGBA(image.Rect(0, 0, spec.width, spec.height))
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), sourceImg, origB, xdraw.Src, nil)
		img = dst
		if cache != nil {
			cache.width, cache.height = spec.width, spec.height
			cache.scaled = dst
			cache.opaque = nil
		}
	}

	var buf bytes.Buffer
	switch spec.format {
	case exportFormatJPEG:
		q := min(max(spec.quality, exportMinQuality), exportMaxQuality)
		var opaque *image.RGBA
		if cache != nil && cache.opaque != nil && cache.width == spec.width && cache.height == spec.height && cache.matte == matte {
			opaque = cache.opaque
		} else {
			opaque = compositeOverMatte(img, matte)
			if cache != nil {
				cache.width, cache.height = spec.width, spec.height
				cache.matte = matte
				cache.opaque = opaque
			}
		}
		if err := jpeg.Encode(&buf, opaque, &jpeg.Options{Quality: q}); err != nil {
			return nil, err
		}
	default:
		enc := png.Encoder{CompressionLevel: png.DefaultCompression}
		if err := enc.Encode(&buf, img); err != nil {
			return nil, err
		}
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
	pendingSpec   *exportSpec
	pendingSave   bool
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
		w := min(max(s.customW.Get(), exportMinDimension), exportMaxDimension)
		h := min(max(s.customH.Get(), exportMinDimension), exportMaxDimension)
		return w, h
	}
	return scaledDimensions(ow, oh, s.scalePct.Get())
}

func (s *exportState) currentSpecUntracked() (exportSpec, bool) {
	ow, oh := s.origW.GetUntracked(), s.origH.GetUntracked()
	if ow <= 0 || oh <= 0 {
		return exportSpec{}, false
	}
	var w, h int
	if s.sizeMode.GetUntracked() == exportSizeCustom {
		w = min(max(s.customW.GetUntracked(), exportMinDimension), exportMaxDimension)
		h = min(max(s.customH.GetUntracked(), exportMinDimension), exportMaxDimension)
	} else {
		w, h = scaledDimensions(ow, oh, s.scalePct.GetUntracked())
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
	w = min(max(w, exportMinDimension), exportMaxDimension)
	s.customW.Set(w)
	if s.lockAspect.GetUntracked() {
		ow, oh := s.origW.GetUntracked(), s.origH.GetUntracked()
		if ow > 0 && oh > 0 {
			s.customH.Set(proportionalDimension(w, ow, oh))
		}
	}
}

func (s *exportState) setCustomHeight(h int) {
	h = min(max(h, exportMinDimension), exportMaxDimension)
	s.customH.Set(h)
	if s.lockAspect.GetUntracked() {
		ow, oh := s.origW.GetUntracked(), s.origH.GetUntracked()
		if ow > 0 && oh > 0 {
			s.customW.Set(proportionalDimension(h, oh, ow))
		}
	}
}

func (s *exportState) toggleLockAspect() {
	next := !s.lockAspect.GetUntracked()
	s.lockAspect.Set(next)
	if next {
		ow, oh := s.origW.GetUntracked(), s.origH.GetUntracked()
		if ow > 0 && oh > 0 {
			s.customH.Set(proportionalDimension(s.customW.GetUntracked(), ow, oh))
		}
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
	if s.encodedSpec == spec && len(s.encodedData) > 0 {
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
		s.mu.Unlock()

		data, err := encodeExportImage(srcPNG, srcImg, spec, matte, &cache)

		s.mu.Lock()
		if s.session != sid {
			if s.workerSession == sid {
				s.workerSession = 0
			}
			s.mu.Unlock()
			return
		}
		s.cache = cache
		if err == nil {
			s.encodedSpec = spec
			s.encodedData = data
		}
		more := s.pendingSpec != nil
		if !more && s.workerSession == sid {
			s.workerSession = 0
		}
		s.mu.Unlock()

		if !more {
			s.cx.Post(func() {
				s.finishEncode(sid, spec, data, err)
			})
			return
		}
		if err == nil {
			n := int64(len(data))
			s.cx.Post(func() {
				s.mu.Lock()
				same := s.session == sid
				s.mu.Unlock()
				if same {
					s.previewBytes.Set(n)
				}
			})
		}
	}
}

func (s *exportState) finishEncode(sid uint64, spec exportSpec, data []byte, err error) {
	s.mu.Lock()
	if s.session != sid {
		s.mu.Unlock()
		return
	}
	hasMore := s.pendingSpec != nil
	save := s.pendingSave
	if !hasMore {
		s.pendingSave = false
	}
	s.mu.Unlock()

	if hasMore {
		s.syncEncode()
		return
	}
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
	name := sanitizeExportName(s.stem.GetUntracked()) + spec.format.ext()
	s.cx.SaveFile(core.SaveOptions{Name: name, MIME: spec.format.mime(), Data: data}, func(saved bool, path string, err error) {
		s.saving.Set(false)
		if err != nil {
			s.e.showExportError(err)
			return
		}
		if !saved {
			return
		}
		s.close()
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
				LeadingText: "W",
				Min:         exportMinDimension,
				Max:         exportMaxDimension,
				Step:        1,
				NoSnap:      true,
				Value:       func() float64 { return float64(s.customW.Get()) },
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
				LeadingText: "H",
				Min:         exportMinDimension,
				Max:         exportMaxDimension,
				Step:        1,
				NoSnap:      true,
				Value:       func() float64 { return float64(s.customH.Get()) },
				OnChange: func(v float64) {
					s.setCustomHeight(int(math.Round(v)))
				},
				Disabled: disabled,
				Label:    tr.ExportHeight(),
				TestID:   "export-height",
				Style:    core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Width: core.Pt(0), FontVariant: core.FontTabularNums},
			},
			core.Text{
				Content:  "px",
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
				text := fmt.Sprintf("%s %s – %d × %d px", tr.ExportFileSize(), sizeText, w, h)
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
