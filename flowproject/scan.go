package flowproject

import (
	"crypto/sha256"
	"io/fs"
	"strings"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
)

// Project is what a scan finds of a project.
type Project struct {
	// Files are its Scenra files, those outside its layout too, and
	// Nested the folders of the projects nested in it, whose files it
	// leaves out.
	Files  []Entry
	Nested []string
	// Parts are the components and designs uses draw, Designs its files
	// of designs and Assets what designs draw from, those it lacks of its
	// own drawn from the projects it is nested in.
	Parts   Components
	Designs Designs
	Assets  Assets
	// Cache is what the scan read, for the next one of the project.
	Cache map[string]Scanned
}

// Entry is a Scenra file found in the open folder: its path relative to
// the folder, with slashes, what it holds, no kind when it does not
// parse, the name it gives itself, the key of the message naming it in
// its place and the line of its first design,
// with a component's variants, read again with the file.
type Entry struct {
	Path string
	Kind flowfile.Kind
	Name string
	Key  string
	head *flowfile.Screen
}

// Screen is the line of the file's first design, without its elements.
func (en Entry) Screen() flowfile.Screen {
	if en.head == nil {
		return flowfile.Screen{}
	}
	return *en.head
}

// Title is the name a file shows by: the one it gives itself, or its
// file name's.
func (en Entry) Title() string {
	if en.Name != "" {
		return en.Name
	}
	return BaseName(en.Path)
}

// Scanned is what a scan read of a file, kept while the file stays the
// same: a component's elements too, a picture's bytes or lazy loader, or a
// catalog's messages or why they do not read.
type Scanned struct {
	Stamp Stamp
	// File is what a Scenra file holds, nil when it does not parse, and
	// Err why a file does not read or parse.
	File *flowfile.File
	Err  string

	entry  Entry
	part   flowfile.Part
	data   []byte
	blob   *assetBlob
	hash   [32]byte
	width  int
	height int
	msgs   flowfile.Messages
	vars   *flowfile.Variables
}

// scanLimit is how many files and folders a scan of the open folder looks
// at, so a folder as large as a home folder stays quick to read.
const scanLimit = 20000

// Scan finds the Scenra files under root, those outside the project's
// layout too, which the server tells of, and the pictures of its assets
// folder, catalogs of its locales folder and its variables, reading
// again only those that changed since the scan whose files were cache.
// What root's project lacks of these it draws from the projects it is
// nested in.
func (t Tree) Scan(root string, cache map[string]Scanned) Project {
	var out []Entry
	var nested []string
	parts := Components{}
	docs := Designs{}
	docPaths := map[string]string{}
	pics := Assets{}
	s := scanner{t, cache, map[string]Scanned{}}
	seen := 0
	t.walk(root, func(p string, d fs.DirEntry, err error) error {
		if seen++; seen > scanLimit {
			return fs.SkipAll
		}
		if p == root {
			return err
		}
		if err != nil || Skipped(d.Name()) {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		rel, _ := t.Rel(root, p)
		if d.IsDir() {
			if nestable(rel) && t.HasProject(p) {
				nested = append(nested, rel)
				return fs.SkipDir
			}
			return nil
		}
		if a, ok := s.asset(p, rel); ok {
			pics[rel] = a
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".scenra") {
			return nil
		}
		c := s.scenra(p)
		c.entry.Path = rel
		out = append(out, c.entry)
		if name, ok := flowfile.ComponentName(rel); ok && c.entry.Kind == flowfile.Component {
			c.part.Path = rel
			parts[name] = c.part
		}
		// A design at the top wins over a view of its name, which the
		// server tells of.
		if name, ok := DesignName(rel); ok && c.File != nil && c.File.Kind == flowfile.Design {
			if _, taken := docs[name]; !taken || !strings.Contains(rel, "/") {
				docs[name] = *c.File
				docPaths[name] = rel
			}
		}
		return nil
	})
	s.inherit(root, parts, pics, docs, docPaths)
	for name, f := range docs {
		if _, taken := parts[name]; !taken && len(f.Screens) > 0 && flowfile.ValidComponentName(name) {
			parts[name] = flowfile.Part{Path: docPaths[name], UI: f.Screens[0].UI}
		}
	}
	// The views a project shares fill the outlets of the screens of the
	// projects nested in it, which their in= names.
	for _, rel := range nested {
		entries, _ := t.ReadDir(t.Join(root, rel))
		for _, en := range entries {
			name, ok := strings.CutSuffix(en.Name(), ".scenra")
			if _, taken := docs[name]; en.IsDir() || !ok || taken || Skipped(en.Name()) {
				continue
			}
			if c := s.scenra(t.Join(root, rel, en.Name())); c.File != nil && c.File.Kind == flowfile.Design {
				docs[name] = *c.File
			}
		}
	}
	return Project{Files: out, Nested: nested, Parts: parts, Designs: docs, Assets: pics, Cache: s.next}
}

// scanner reads the files a scan finds, reading again only those that
// changed since the scan whose files were cache, and keeps what it read
// in next for the following scan.
type scanner struct {
	Tree
	cache, next map[string]Scanned
}

// read is what the scan reads of the file at p, which parse reads when
// the cache has no version of it.
func (s scanner) read(p string, parse func(c *Scanned)) Scanned {
	st, _ := s.Stat(p)
	c, ok := s.cache[p]
	if !ok || c.Stamp != st {
		c = Scanned{Stamp: st}
		parse(&c)
	}
	s.next[p] = c
	return c
}

// asset reads the file at p, at rel in its project, when it is one
// designs draw from, and says whether the project has it: a picture or
// font of its assets folder, too large for none, a video or 3D model of it, a catalog of its
// locales folder or its variables.
func (s scanner) asset(p, rel string) (Asset, bool) {
	switch {
	case flowfile.IsVideo(rel):
		// A video plays from its file, so the scan reads none of it and only notices it change.
		c := s.read(p, func(*Scanned) {})
		a := Asset{Stamp: c.Stamp}
		if s.Files == nil {
			a.File = s.Abs(p)
		}
		return a, true
	case flowfile.IsModel(rel), flowfile.IsCutscene(rel):
		// What draws a model follows its file and those it is built from, so the scan only tells it is there, and one that changed draws no design again.
		s.read(p, func(*Scanned) {})
		return Asset{File: s.Abs(p), Files: s.Files}, true
	case flowfile.IsAsset(rel):
		c := s.read(p, func(c *Scanned) {
			if c.Stamp.Size > 0 && c.Stamp.Size <= assetLimit {
				if s.Files == nil {
					c.blob = &assetBlob{path: p}
				} else {
					c.data, _ = s.ReadFile(p)
					c.width, c.height = decodeImageSize(c.data)
				}
			}
		})
		a := Asset{Stamp: c.Stamp, Data: c.data, blob: c.blob, width: c.width, height: c.height}
		return a, a.Present()
	case flowfile.IsFont(rel):
		c := s.read(p, func(c *Scanned) {
			if c.Stamp.Size > 0 && c.Stamp.Size <= assetLimit {
				c.data, _ = s.ReadFile(p)
				if len(c.data) > 0 {
					c.hash = sha256.Sum256(c.data)
				}
			}
		})
		return Asset{Stamp: c.Stamp, Data: c.data, Hash: c.hash}, len(c.data) > 0
	case flowfile.IsLocale(rel):
		c := s.read(p, func(c *Scanned) {
			if data, err := s.ReadFile(p); err != nil {
				c.Err = err.Error()
			} else if c.msgs, err = flowfile.ParseLocale(data); err != nil {
				c.Err = err.Error()
			}
		})
		return Asset{Stamp: c.Stamp, Messages: c.msgs, Err: c.Err}, true
	case rel == flowfile.VariablesFile:
		c := s.read(p, func(c *Scanned) {
			if data, err := s.ReadFile(p); err != nil {
				c.Err = err.Error()
			} else if c.vars, err = flowfile.ParseVariables(data); err != nil {
				c.Err = err.Error()
			}
		})
		return Asset{Stamp: c.Stamp, Variables: c.vars, Err: c.Err}, true
	}
	return Asset{}, false
}

// scenra reads the Scenra file at p: what it holds and the line of its
// first design, its parsed file and any read or parse error, and a
// component's elements.
func (s scanner) scenra(p string) Scanned {
	return s.read(p, func(c *Scanned) {
		data, err := s.ReadFile(p)
		if err != nil {
			c.Err = err.Error()
			return
		}
		f, err := flowfile.Parse(string(data))
		if err != nil {
			c.Err = err.Error()
			return
		}
		c.entry.Kind, c.entry.Name, c.entry.Key = f.Kind, f.Title(), f.TitleKey()
		if len(f.Screens) > 0 {
			head := f.Screens[0]
			head.UI = nil
			c.entry.head = &head
		}
		c.File = &f
		if f.Kind == flowfile.Component && len(f.Screens) > 0 {
			c.part = flowfile.Part{UI: f.Screens[0].UI, Variants: f.Screens[0].Variants}
		}
	})
}

// inherit gives the project at root the components, views, pictures,
// messages and variables it lacks of its own from the projects it is
// nested in, the nearest first, so a project of a folder, such as a
// phone app's beside the desktop's, keeps only its screens and shares
// the rest. Its components and views keep their paths relative to root
// in parts and paths, which docs, the files of designs, are drawn from.
func (s scanner) inherit(root string, parts Components, pics Assets, docs Designs, paths map[string]string) {
	top := s.Abs(root)
	for up := s.ParentProject(root); up != ""; up = s.ParentProject(up) {
		top = up
		entries, _ := s.ReadDir(s.Join(up, ViewsDir))
		for _, en := range entries {
			name, ok := strings.CutSuffix(en.Name(), ".scenra")
			if _, taken := docs[name]; en.IsDir() || !ok || taken || Skipped(en.Name()) {
				continue
			}
			p := s.Join(up, ViewsDir, en.Name())
			if c := s.scenra(p); c.File != nil && c.File.Kind == flowfile.Design {
				docs[name] = *c.File
				paths[name], _ = s.Rel(root, p)
			}
		}
		for _, sub := range []string{flowfile.ComponentsDir, flowfile.AssetsDir, flowfile.LocalesDir} {
			s.walk(s.Join(up, sub), func(p string, d fs.DirEntry, err error) error {
				if err != nil || Skipped(d.Name()) {
					if d != nil && d.IsDir() {
						return fs.SkipDir
					}
					return nil
				}
				if d.IsDir() {
					return nil
				}
				rel, _ := s.Rel(up, p)
				if a, ok := s.asset(p, rel); ok {
					pics.inherit(rel, a)
					return nil
				}
				name, ok := flowfile.ComponentName(rel)
				if _, taken := parts[name]; !ok || taken {
					return nil
				}
				if c := s.scenra(p); c.entry.Kind == flowfile.Component {
					c.part.Path, _ = s.Rel(root, p)
					parts[name] = c.part
				}
				return nil
			})
		}
		if p := s.Join(up, flowfile.VariablesFile); s.Exists(p) {
			if a, ok := s.asset(p, flowfile.VariablesFile); ok {
				pics.inherit(flowfile.VariablesFile, a)
			}
		}
	}
	if design, repo, ok := s.designRoot(top); ok {
		if design != top {
			s.inheritAssets(design, pics)
		}
		s.inheritAssets(repo, pics)
	}
}

// inheritAssets adds the pictures, videos and 3D models of dir's assets folder to pics,
// leaving any picture pics already holds alone, so a project's own
// assets take precedence.
func (s scanner) inheritAssets(dir string, pics Assets) {
	seen := 0
	s.walk(s.Join(dir, flowfile.AssetsDir), func(p string, d fs.DirEntry, err error) error {
		if seen++; seen > scanLimit {
			return fs.SkipAll
		}
		if err != nil || Skipped(d.Name()) {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		rel, ok := s.Rel(dir, p)
		if !ok || (!flowfile.IsAsset(rel) && !flowfile.IsVideo(rel) && !flowfile.IsModel(rel) && !flowfile.IsCutscene(rel) && !flowfile.IsFont(rel)) {
			return nil
		}
		if _, taken := pics[rel]; taken {
			return nil
		}
		if a, ok := s.asset(p, rel); ok {
			pics.inherit(rel, a)
		}
		return nil
	})
}
