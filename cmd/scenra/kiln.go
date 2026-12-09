package main

import (
	"context"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	agio "github.com/oneo-me/nsgo-agio"
	"github.com/oneo-me/nsgo-agio/agent"
	"github.com/oneo-me/nsgo-agio/host"
	"github.com/oneo-me/nsgo-agio/shellenv"

	"github.com/oneo-me/nsgo-scenra/cmd/scenra/locales"
)

// Kiln models and renders 3D objects without a window, a command line agents run as they run any other, so the assistant makes pictures of 3D models for designs. Any kiln that runs counts: the scenra skill teaches the commands every build has and a fallback for `kiln spec`, which older ones lack.
const (
	kilnURL     = "https://github.com/nsgo-dev/kiln-app"
	kilnInstall = "go install github.com/nsgo-dev/kiln-app/apps/kiln/cmd/kiln@latest"
	// kilnProbe bounds `kiln help`, which answers at once, so a kiln that hangs counts as none.
	kilnProbe = 5 * time.Second
)

// Storage keys of kiln: keyKiln "off" when the settings turned it off, keyKilnPath the kiln found last, offered at the next start before looking again.
const (
	keyKiln     = "kiln"
	keyKilnPath = "kiln.path"
)

// kilnStatus is what looking for kiln found.
type kilnStatus int

const (
	kilnLooking kilnStatus = iota
	kilnReady
	kilnMissing
)

// kilnFound is a kiln looked for: its status and, unless missing, its path.
type kilnFound struct {
	status kilnStatus
	path   string
}

// kiln looks for a kiln that runs, off the UI thread, and offers it to the conversations created while the settings leave it on. Its signals change on the UI thread; offer, the PATH of the conversations offered it, is read on any.
type kiln struct {
	cx      *core.Scope
	found   *core.Signal[kilnFound]
	looking *core.Signal[bool]
	on      *core.Signal[bool]
	offer   atomic.Pointer[string]
	// ctx ends looking when the window closes; env is the login environment whose PATH is searched, read from the login shell when nil; home holds ~/go/bin; bundled is the app's own kiln's folder.
	ctx           context.Context
	env           []string
	home, bundled string
	run           int
	// inherited is the agents' own PATH once looking has read it, so a folder already there is not added again.
	inherited []string
}

// newKiln starts looking for kiln, offering the one found last meanwhile while it is still there, so the conversations restored at start have it.
func newKiln(cx *core.Scope, opts host.Options) *kiln {
	st := cx.Storage()
	off, _ := st.GetItem(keyKiln)
	home := opts.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	var bundled string
	if dir := resourcesDir(); dir != "" {
		bundled = filepath.Join(dir, "bin")
	}
	k := &kiln{cx: cx, found: core.NewSignal(cx, kilnFound{}), looking: core.NewSignal(cx, false), on: core.NewSignal(cx, off != "off"),
		ctx: cx.Context(), env: opts.Env, home: home, bundled: bundled}
	if path, _ := st.GetItem(keyKilnPath); path != "" && agent.IsExecutable(path) {
		k.found.Set(kilnFound{status: kilnReady, path: path})
	}
	k.publish()
	k.look()
	return k
}

// look looks for kiln again, such as after installing it; the last look wins.
func (k *kiln) look() {
	k.run++
	run := k.run
	k.looking.Set(true)
	ctx, env, home, bundled := k.ctx, k.env, k.home, k.bundled
	go func() {
		if env == nil {
			env = shellenv.Load()
		}
		f := findKiln(ctx, kilnDirs(bundled, env, home), env)
		k.cx.Post(func() {
			if run != k.run {
				return
			}
			k.inherited = filepath.SplitList(agent.EnvValue(env, "PATH"))
			k.looking.Set(false)
			k.found.Set(f)
			if f.status == kilnReady {
				k.cx.Storage().SetItem(keyKilnPath, f.path)
			} else {
				k.cx.Storage().RemoveItem(keyKilnPath)
			}
			k.publish()
		})
	}()
}

// setOn turns offering kiln on or off for the conversations created from now.
func (k *kiln) setOn(on bool) {
	k.on.Set(on)
	if on {
		k.cx.Storage().RemoveItem(keyKiln)
	} else {
		k.cx.Storage().SetItem(keyKiln, "off")
	}
	k.publish()
}

// publish offers the kiln found while the settings leave it on, unless its folder is on the agents' PATH already.
func (k *kiln) publish() {
	f := k.found.GetUntracked()
	if f.status != kilnReady || !k.on.GetUntracked() {
		k.offer.Store(nil)
		return
	}
	dir := filepath.Dir(f.path)
	if slices.ContainsFunc(k.inherited, func(d string) bool { return d != "" && filepath.Clean(d) == dir }) {
		k.offer.Store(nil)
		return
	}
	path := kilnPath(dir, k.bundled)
	k.offer.Store(&path)
}

// kilnPath is the PATH putting dir, the found kiln's folder, where looking for kiln searched it: the app's own folder, which holds kiln alone, before the agent's PATH so it wins over a kiln of the user's as it did when looking, and the user's folders after it, so their order and what else they hold stay as the user set them.
func kilnPath(dir, bundled string) string {
	sep := string(filepath.ListSeparator)
	if bundled != "" && filepath.Clean(dir) == filepath.Clean(bundled) {
		return dir + sep + agent.InheritedPath
	}
	return agent.InheritedPath + sep + dir
}

// key changes when what the settings say of kiln does, so its page is built again.
func (k *kiln) key() string {
	f := k.found.Get()
	return strconv.Itoa(int(f.status)) + " " + f.path
}

// kilnDirs are where kiln is looked for, in order: the app's own, the login PATH, and where go install puts it, as kiln installs with Go. Relative folders are left out, as they name wherever the app runs, such as a project.
func kilnDirs(bundled string, env []string, home string) []string {
	var dirs []string
	if bundled != "" {
		dirs = append(dirs, bundled)
	}
	dirs = append(dirs, filepath.SplitList(agent.EnvValue(env, "PATH"))...)
	if gobin := agent.EnvValue(env, "GOBIN"); gobin != "" {
		dirs = append(dirs, gobin)
	}
	for _, gopath := range filepath.SplitList(agent.EnvValue(env, "GOPATH")) {
		if gopath != "" {
			dirs = append(dirs, filepath.Join(gopath, "bin"))
		}
	}
	if home != "" {
		dirs = append(dirs, filepath.Join(home, "go", "bin"))
	}
	return slices.DeleteFunc(dirs, func(d string) bool { return !filepath.IsAbs(d) })
}

// findKiln is the first kiln in dirs that runs, else none.
func findKiln(ctx context.Context, dirs, env []string) kilnFound {
	seen := map[string]bool{}
	for _, dir := range dirs {
		path := agent.LookPath("kiln", []string{"PATH=" + dir, "PATHEXT=" + agent.EnvValue(env, "PATHEXT")})
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		if probeKiln(ctx, path, env) {
			return kilnFound{status: kilnReady, path: path}
		}
	}
	return kilnFound{status: kilnMissing}
}

// probeKiln tells whether `kiln help`, which every kiln answers with its commands, succeeds.
func probeKiln(ctx context.Context, path string, env []string) bool {
	ctx, cancel := context.WithTimeout(ctx, kilnProbe)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "help")
	cmd.Env = env
	cmd.WaitDelay = time.Second
	hideConsole(cmd)
	return cmd.Run() == nil && ctx.Err() == nil
}

// kilnBackend is the host putting kiln's folder on the PATH of each conversation created while kiln.offer has it, so its agent runs kiln as any command. Agio reads the agents' environment once, when the host starts, before kiln is found, and fixes a conversation's when it is created, so a change applies to the conversations created after it.
type kilnBackend struct {
	*host.Host
	k *kiln
}

// Create implements agio.Backend, leaving a PATH the conversation sets its own.
func (b kilnBackend) Create(c agio.Create) (string, error) {
	if path := b.k.offer.Load(); path != nil {
		if _, ok := c.Env["PATH"]; !ok {
			c.Env = maps.Clone(c.Env)
			if c.Env == nil {
				c.Env = map[string]string{}
			}
			c.Env["PATH"] = *path
		}
	}
	return b.Host.Create(c)
}

// kilnSettings turns making 3D models with kiln on or off, says which kiln is used, and how to install one when none runs.
func kilnSettings(cx *core.Scope, k *kiln) ui.SettingsCategory {
	tr := locales.For(cx)
	f := k.found.GetUntracked()
	keywords := searchWords(tr.KilnKeywords(), "3D", "model", "kiln", "render", "turntable", "sprite")
	var status string
	switch f.status {
	case kilnLooking:
		status = tr.KilnLooking()
	case kilnReady:
		status = tr.KilnReady(homeRelative(f.path))
	case kilnMissing:
		status = tr.KilnMissing()
	}
	refresh := ui.IconButton{Icon: lucide.RefreshCw, Size: 20, IconSize: 11.375, TestID: "kiln-refresh", Label: tr.KilnRefresh(),
		Disabled: k.looking.Get, OnPress: k.look}
	groups := []ui.SettingsGroup{{ID: "kiln", Title: "Kiln", Actions: []core.Node{refresh}, Items: []ui.SettingsItem{{
		ID: "kiln", Title: tr.KilnUse(), Description: status, Keywords: keywords,
		Control: core.Func(func(cx *core.Scope) core.Node {
			return ui.Switch{Checked: k.on.Get, OnChange: k.setOn, Label: tr.KilnUse(), TestID: "kiln-switch"}
		}),
	}}}}
	if f.status == kilnMissing {
		groups = append(groups, ui.SettingsGroup{ID: "kiln-install", Items: []ui.SettingsItem{{
			ID: "kiln-install", Title: tr.KilnInstall(), Keywords: keywords, Stacked: true, Control: kilnCommand(cx),
		}, {
			ID: "kiln-source", Title: tr.SourceCode(), Keywords: keywords, Leading: aboutIconTile(cx, lucide.CodeXml),
			Control: aboutLink(cx, "kiln-source", "GitHub", kilnURL),
		}}})
	}
	return ui.SettingsCategory{ID: "models", Title: tr.KilnSection(), Icon: lucide.Box, Groups: groups}
}

// kilnCommand is the command installing kiln, with a button copying it.
func kilnCommand(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Padding: core.Symmetric(6, 10), CornerRadius: 6},
		StyleFunc: ui.Filled(colors.Inset), Children: []core.Node{
			core.Text{TestID: "kiln-command", Content: kilnInstall, Style: ui.TypeCode.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)})},
			ui.IconButton{Icon: lucide.Copy, Size: 24, IconSize: 13, Label: tr.CopyCommand(), TestID: "kiln-copy", OnPress: func() { cx.SetClipboard(kilnInstall) }},
		}}
}
