package main

import (
	"context"
	"errors"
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

// Kiln models and renders 3D objects without a window, and `kiln mcp` serves it to agents, so the assistant makes pictures of 3D models for designs. Only kilns serving mcp count; older ones answer `kiln help mcp` with an unknown command.
const (
	kilnURL     = "https://github.com/nsgo-dev/kiln-app"
	kilnInstall = "go install github.com/nsgo-dev/kiln-app/apps/kiln/cmd/kiln@latest"
	kilnServer  = "kiln"
	// kilnProbe bounds `kiln help mcp`, which answers at once, so a kiln that hangs counts as none.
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
	kilnOutdated
	kilnMissing
)

// kilnFound is a kiln looked for: its status and, unless missing, its path.
type kilnFound struct {
	status kilnStatus
	path   string
}

// kiln looks for a kiln serving mcp, off the UI thread, and offers it to the conversations created while the settings leave it on. Its signals change on the UI thread; offer is read on any.
type kiln struct {
	cx      *core.Scope
	found   *core.Signal[kilnFound]
	looking *core.Signal[bool]
	on      *core.Signal[bool]
	offer   atomic.Pointer[kilnFound]
	// env is the login environment whose PATH is searched, read from the login shell when nil; home holds ~/go/bin; bundled is the app's own kiln's folder.
	env           []string
	home, bundled string
	run           int
}

// newKiln starts looking for kiln, offering the one found last meanwhile while it is still there, so the conversations restored at start have it.
func newKiln(cx *core.Scope, opts host.Options) *kiln {
	st := cx.Storage()
	off, _ := st.GetItem(keyKiln)
	home := opts.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	k := &kiln{cx: cx, found: core.NewSignal(cx, kilnFound{}), looking: core.NewSignal(cx, false), on: core.NewSignal(cx, off != "off"),
		env: opts.Env, home: home, bundled: filepath.Join(resourcesDir(), "bin")}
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
	env, home, bundled := k.env, k.home, k.bundled
	go func() {
		if env == nil {
			env = shellenv.Load()
		}
		f := findKiln(context.Background(), kilnDirs(bundled, env, home), env)
		k.cx.Post(func() {
			if run != k.run {
				return
			}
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

// publish offers the kiln found while it serves mcp and the settings leave it on.
func (k *kiln) publish() {
	if f := k.found.GetUntracked(); f.status == kilnReady && k.on.GetUntracked() {
		k.offer.Store(&f)
	} else {
		k.offer.Store(nil)
	}
}

// key changes when what the settings say of kiln does, so its page is built again.
func (k *kiln) key() string {
	f := k.found.Get()
	return strconv.Itoa(int(f.status)) + " " + f.path
}

// kilnDirs are where kiln is looked for, in order: the app's own, the login PATH, and where go install puts it, as kiln installs with Go.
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
	return slices.DeleteFunc(dirs, func(d string) bool { return d == "" })
}

// findKiln is the first kiln in dirs serving mcp, else the first older one, else none.
func findKiln(ctx context.Context, dirs, env []string) kilnFound {
	outdated := ""
	seen := map[string]bool{}
	for _, dir := range dirs {
		path := agent.LookPath("kiln", []string{"PATH=" + dir, "PATHEXT=" + agent.EnvValue(env, "PATHEXT")})
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		switch serves, ran := probeKiln(ctx, path, env); {
		case serves:
			return kilnFound{status: kilnReady, path: path}
		case ran && outdated == "":
			outdated = path
		}
	}
	if outdated != "" {
		return kilnFound{status: kilnOutdated, path: outdated}
	}
	return kilnFound{status: kilnMissing}
}

// probeKiln runs `kiln help mcp`: serves when it succeeds, ran when kiln answered at all, as an older one does with an error.
func probeKiln(ctx context.Context, path string, env []string) (serves, ran bool) {
	ctx, cancel := context.WithTimeout(ctx, kilnProbe)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "help", "mcp")
	cmd.Env = env
	cmd.WaitDelay = time.Second
	err := cmd.Run()
	if ctx.Err() != nil {
		return false, false
	}
	var exit *exec.ExitError
	return err == nil, err == nil || errors.As(err, &exit)
}

// kilnBackend is the host offering kiln to each conversation created while kiln.offer has it, with kiln's folder on its PATH for the commands the server has no tool for. Agio fixes a host's servers when it starts, before kiln is found, and a conversation's when it is created, so a change applies to the conversations created after it.
type kilnBackend struct {
	*host.Host
	k *kiln
}

// Create implements agio.Backend.
func (b kilnBackend) Create(c agio.Create) (string, error) {
	if f := b.k.offer.Load(); f != nil {
		c.MCPServers = append(slices.Clone(c.MCPServers), agent.MCPServer{Name: kilnServer, Command: f.path, Args: []string{"mcp"}})
		if _, ok := c.Env["PATH"]; !ok {
			c.Env = maps.Clone(c.Env)
			if c.Env == nil {
				c.Env = map[string]string{}
			}
			c.Env["PATH"] = agent.InheritedPath + string(filepath.ListSeparator) + filepath.Dir(f.path)
		}
	}
	return b.Host.Create(c)
}

// kilnSettings turns making 3D models with kiln on or off, says which kiln is used, and how to install one when none serves.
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
	case kilnOutdated:
		status = tr.KilnOutdated(homeRelative(f.path))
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
	if f.status == kilnOutdated || f.status == kilnMissing {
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
