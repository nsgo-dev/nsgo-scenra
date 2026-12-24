package flowproject

import (
	"image"
	"io/fs"
	"maps"
	"os"
	"slices"
	"sync"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
)

// Components are what the open folder's designs use, by name: its
// components, and its designs, which any design may draw as one, as
// their first design draws, unless a component has their name.
type Components map[string]flowfile.Part

// Find finds a component of parts by its name.
func (parts Components) Find(name string) (flowfile.Part, bool) {
	p, ok := parts[name]
	return p, ok
}

// Assets are the files of the open folder designs draw from, by their
// path in the folder with slashes: the pictures of its assets folder and
// the catalogs of its locales folder, and its variables.
type Assets map[string]Asset

// Same says a and b are the same files at the same versions.
func (a Assets) Same(b Assets) bool { return maps.EqualFunc(a, b, Asset.Same) }

// Variables are the project's variables, nil without a variables file
// or with one that does not read.
func (a Assets) Variables() *flowfile.Variables { return a[flowfile.VariablesFile].Variables }

// LocaleSource is the language a project's messages fall back to when the
// language shown has none, as NSGo's catalogs are written in English,
// else the first of its languages.
const LocaleSource = "en"

// LocalePath is the path in the project of the catalog of lang.
func LocalePath(lang string) string { return flowfile.LocalesDir + "/" + lang + ".yaml" }

// Languages returns the languages of the project's catalogs, the one its
// messages fall back to first, nil without any.
func (a Assets) Languages() []string {
	var out []string
	for p, pic := range a {
		if lang, ok := flowfile.LocaleLanguage(p); ok && pic.Messages != nil {
			out = append(out, lang)
		}
	}
	slices.Sort(out)
	if i := slices.Index(out, LocaleSource); i > 0 {
		out = slices.Insert(slices.Delete(out, i, i+1), 0, LocaleSource)
	}
	return out
}

// Messages returns the messages of the catalog of lang, nil without one.
func (a Assets) Messages(lang string) flowfile.Messages {
	return a[LocalePath(lang)].Messages
}

// inherit adds the file at rel of a project the project of a is nested
// in, unless it has its own, when a catalog lends the messages it lacks.
// Files that do not read, or catalogs of no language, stay their
// project's problems.
func (a Assets) inherit(rel string, from Asset) {
	if _, lang := flowfile.LocaleLanguage(rel); from.Err != "" || flowfile.IsLocale(rel) && !lang {
		return
	}
	own, ok := a[rel]
	switch {
	case !ok:
		a[rel] = from
	case flowfile.IsLocale(rel) && own.Err == "":
		msgs := maps.Clone(from.Messages)
		maps.Copy(msgs, own.Messages)
		own.Messages, own.lent = msgs, append(slices.Clone(own.lent), from.Stamp)
		a[rel] = own
	}
}

// Asset is a picture's bytes, a catalog's messages or the variables, or
// why they do not read, and the version of its file they are, with those
// of the catalogs of the projects it is nested in lending it messages,
// which tells them apart without comparing them. The bytes stay the same
// slice while the file does, so NSGo keeps the picture it decoded.
// A video's file is where it is on the local disk, which the player opens, "" for one of files a host gives; a model's is its path there or, for one of those, in Files.
type Asset struct {
	Stamp     Stamp
	lent      []Stamp
	File      string
	Files     fs.FS
	Data      []byte
	blob      *assetBlob
	Hash      [32]byte
	width     int
	height    int
	Messages  flowfile.Messages
	Variables *flowfile.Variables
	Err       string
}

// Same says a and b are the same version of a file, with the same
// messages lent.
func (a Asset) Same(b Asset) bool { return a.Stamp == b.Stamp && slices.Equal(a.lent, b.lent) }

// Present reports whether the image asset exists and is within assetLimit,
// without forcing a disk read for lazy blobs.
func (a Asset) Present() bool {
	return a.blob != nil || len(a.Data) > 0
}

// Bytes returns the asset's raw bytes, reading from disk on first use for lazy
// image assets.
func (a Asset) Bytes() []byte {
	if a.blob != nil {
		return a.blob.bytes()
	}
	return a.Data
}

// Dimensions returns the cached pixel dimensions of the image asset.
func (a Asset) Dimensions() (int, int) {
	if a.blob != nil {
		return a.blob.dimensions()
	}
	if a.width > 0 && a.height > 0 {
		return a.width, a.height
	}
	return decodeImageSize(a.Data)
}

// StillFrame returns the decoded first frame of a GIF asset for static
// thumbnails, or nil when the asset is not a decodable GIF.
func (a Asset) StillFrame() *image.RGBA {
	if a.blob != nil {
		return a.blob.stillFrame()
	}
	return decodeGIFStillFrame(a.Data)
}

// assetLimit is the size of the largest picture a scan reads, so a stray
// video in the assets folder does not fill the memory.
const assetLimit = 20 << 20

// assetBlob lazily reads an image file's bytes from disk on first use and
// caches its pixel dimensions and static first frame. Sharing one *assetBlob
// across scans while the file's stamp is unchanged keeps the same byte slice
// pointer so NSGo keeps its decoded image.
type assetBlob struct {
	path string

	once   sync.Once
	data   []byte
	width  int
	height int

	stillOnce sync.Once
	still     *image.RGBA
}

func (b *assetBlob) load() {
	b.once.Do(func() {
		b.data, _ = os.ReadFile(b.path)
		b.width, b.height = decodeImageSize(b.data)
	})
}

func (b *assetBlob) bytes() []byte {
	b.load()
	return b.data
}

func (b *assetBlob) dimensions() (int, int) {
	b.load()
	return b.width, b.height
}

func (b *assetBlob) stillFrame() *image.RGBA {
	b.stillOnce.Do(func() {
		b.still = decodeGIFStillFrame(b.bytes())
	})
	return b.still
}
