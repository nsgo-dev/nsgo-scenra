// Package cli is Scenra's command line, the app's own executable run with a command: it acts on the running app through the control server the app publishes a session file for, so what it asks shows in the window at once, and checks files without the app. Its words are English only, as it runs before NSGo knows the user's language.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/nsgo-agio/mcp"

	"github.com/oneo-me/nsgo-scenra/scenraview"
)

// The exit codes of a command.
const (
	ExitOK = iota
	// ExitFailed is a command the app or the check refused or found problems with.
	ExitFailed
	// ExitUsage is a command line that names no command or misuses one.
	ExitUsage
	// ExitUnreachable is no running Scenra answering.
	ExitUnreachable
	// ExitTimeout is the app answering too late.
	ExitTimeout
)

// ToolTabs is the app's tool listing its tabs, as JSON of []Tab.
const ToolTabs = "list_tabs"

// Tab is a folder open in the app: the ID its tools take, the folder, the file shown, whether the tab shows, its file has unsaved changes and an agent works in it.
type Tab struct {
	ID      string `json:"id"`
	Folder  string `json:"folder"`
	File    string `json:"file,omitempty"`
	Shown   bool   `json:"shown"`
	Unsaved bool   `json:"unsaved"`
	Working bool   `json:"working"`
}

// command is a command of the command line: what it takes, what it does, whether it needs the running app, and how it runs.
type command struct {
	name, args, summary string
	app                 bool
	flags               func(fs *flag.FlagSet) func(c *run, args []string) int
}

// commands are the command line's commands, in the order help lists them.
var commands = []command{
	{name: "tabs", summary: "List the open tabs, * marking the one shown.", app: true, flags: func(fs *flag.FlagSet) func(*run, []string) int {
		return (*run).tabs
	}},
	{name: "view", summary: "Tell what the tab shows: the file open, the selection, the notes and the problems of its files.", app: true, flags: func(fs *flag.FlagSet) func(*run, []string) int {
		notes := fs.String("notes", scenraview.NotesAll, "which notes to list: all, open or none")
		return func(c *run, args []string) int { return c.view(args, *notes) }
	}},
	{name: "layout", args: "FILE", summary: "Tell where the elements of FILE's designs or component lay out.", app: true, flags: func(fs *flag.FlagSet) func(*run, []string) int {
		design := fs.String("design", "", "the `ID` of one design of a file of several")
		variant := fs.String("variant", "", "the `ID` of the component's variant to lay out")
		element := fs.String("element", "", "the `PATH` of one element, such as 0.2.1, to tell only it and what it holds")
		depth := fs.Int("depth", -1, "how many `LEVELS` under the element to list; all when negative")
		return func(c *run, args []string) int {
			a := map[string]any{"design": *design, "variant": *variant, "element": *element}
			if *depth >= 0 {
				a["depth"] = *depth
			}
			return c.file(scenraview.ToolLayout, args, a)
		}
	}},
	{name: "image", args: "FILE", summary: "Render a design, component, variant or element of FILE to a PNG.", app: true, flags: func(fs *flag.FlagSet) func(*run, []string) int {
		design := fs.String("design", "", "the `ID` of one design of a file of several")
		variant := fs.String("variant", "", "the `ID` of the component's variant to render")
		element := fs.String("element", "", "the `PATH` of one element to render alone")
		out := fs.String("o", "", "the `PNG` file to write, instead of telling where the app wrote one")
		return func(c *run, args []string) int {
			return c.image(args, map[string]any{"design": *design, "variant": *variant, "element": *element}, *out)
		}
	}},
	{name: "check", args: "PATH...", summary: "Tell the problems of the Scenra files of folders or files, without the app; exits 1 when there are some.", flags: func(fs *flag.FlagSet) func(*run, []string) int {
		return (*run).check
	}},
}

// run is a command running: where it writes, its common flags, and the session it found.
type run struct {
	stdout, stderr io.Writer
	json           bool
	tab, folder    string
	timeout        time.Duration
	dev            bool
}

// Main runs the command args name, before the app starts, and returns its exit code; ok is false when args name no command, so the app starts with them.
func Main(args []string) (code int, ok bool) {
	if len(args) == 0 {
		return 0, false
	}
	if !isHelp(args[0]) && !slices.ContainsFunc(commands, func(c command) bool { return c.name == args[0] }) {
		return 0, false
	}
	return Run(args, os.Stdout, os.Stderr), true
}

// isHelp says arg asks for help.
func isHelp(arg string) bool { return slices.Contains([]string{"help", "-h", "-help", "--help"}, arg) }

// Run runs the command args name, writing to stdout and stderr, and returns its exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || isHelp(args[0]) {
		if len(args) > 1 {
			if i := slices.IndexFunc(commands, func(c command) bool { return c.name == args[1] }); i >= 0 {
				fs, _ := commands[i].flagSet(&run{}, stdout)
				fs.Usage()
				return ExitOK
			}
		}
		usage(stdout)
		if len(args) == 0 {
			return ExitUsage
		}
		return ExitOK
	}
	i := slices.IndexFunc(commands, func(c command) bool { return c.name == args[0] })
	if i < 0 {
		fmt.Fprintf(stderr, "scenra: no command %s\n", args[0])
		usage(stderr)
		return ExitUsage
	}
	c := &run{stdout: stdout, stderr: stderr}
	fs, do := commands[i].flagSet(c, stderr)
	rest, err := parse(fs, args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return ExitOK
	}
	if err != nil {
		return ExitUsage
	}
	return do(c, rest)
}

// flagSet is the flags of the command, the common ones with its own, which write their usage to w, and what runs the command.
func (cmd command) flagSet(c *run, w io.Writer) (*flag.FlagSet, func(*run, []string) int) {
	fs := flag.NewFlagSet("scenra "+cmd.name, flag.ContinueOnError)
	fs.SetOutput(w)
	fs.BoolVar(&c.json, "json", false, "write JSON")
	if cmd.app {
		fs.StringVar(&c.tab, "tab", "", "the `ID` of the tab to act on, as scenra tabs lists it")
		fs.StringVar(&c.folder, "folder", "", "the `DIR` open in the tab to act on; else the tab holding FILE or the working directory, else the tab shown")
		fs.DurationVar(&c.timeout, "timeout", 30*time.Second, "how long to wait for the app; 0 waits as long as it takes")
		fs.BoolVar(&c.dev, "dev", false, "prefer a development build of the app, run by nsgo dev, to the installed one")
	}
	do := cmd.flags(fs)
	fs.Usage = func() {
		fmt.Fprintf(w, "usage: scenra %s [flags] %s\n\n%s\n\n", cmd.name, cmd.args, cmd.summary)
		fs.PrintDefaults()
	}
	return fs, do
}

// parse parses args with fs, flags after the arguments too, and returns the arguments.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var out []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return out, nil
		}
		out, args = append(out, args[0]), args[1:]
	}
}

// usage tells the commands.
func usage(w io.Writer) {
	fmt.Fprint(w, "usage: scenra <command> [flags] [arguments]\n\nCommands acting on the running Scenra, or checking files without it:\n\n")
	for _, c := range commands {
		fmt.Fprintf(w, "  %-28s %s\n", strings.TrimSpace(c.name+" "+c.args), c.summary)
	}
	fmt.Fprint(w, "\nRun scenra help <command> for a command's flags. Without a command, scenra starts the app.\n\nExit codes: 0 done, 1 refused or problems found, 2 misused, 3 Scenra not running, 4 timed out.\n")
}

// failed tells why the command failed and returns code.
func (c *run) failed(code int, text string) int {
	text = strings.TrimSpace(text)
	if c.json {
		c.writeJSON(map[string]any{"error": text})
	} else {
		fmt.Fprintln(c.stderr, text)
	}
	return code
}

// writeJSON writes v as JSON to stdout.
func (c *run) writeJSON(v any) {
	enc := json.NewEncoder(c.stdout)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

// say writes text, or {"text": text} as JSON.
func (c *run) say(text string) int {
	if c.json {
		c.writeJSON(map[string]any{"text": text})
	} else {
		fmt.Fprint(c.stdout, strings.TrimRight(text, "\n")+"\n")
	}
	return ExitOK
}

// call calls the tool name of the running app with args, naming the tab the flags name and the working directory, and returns what it answered or the exit code of why it did not.
func (c *run) call(name string, args map[string]any) (string, int) {
	if args == nil {
		args = map[string]any{}
	}
	for k, v := range args {
		if v == "" {
			delete(args, k)
		}
	}
	if c.tab != "" {
		args["tab"] = c.tab
	}
	if c.folder != "" {
		abs, err := filepath.Abs(c.folder)
		if err != nil {
			return "", c.failed(ExitUsage, "scenra: "+err.Error())
		}
		args["folder"] = abs
	}
	if wd, err := os.Getwd(); err == nil {
		args["cwd"] = wd
	}
	ctx := context.Background()
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}
	found, err := sessions(c.dev || core.App().Development)
	if err != nil {
		return "", c.failed(ExitUnreachable, "scenra: "+err.Error())
	}
	last := errors.New("Scenra is not running")
	for _, s := range found {
		text, refused, err := mcp.CallTool(ctx, s.server(), name, args)
		switch {
		case ctx.Err() != nil:
			return "", c.failed(ExitTimeout, "scenra: Scenra did not answer within "+c.timeout.String())
		case err != nil:
			// Another app may have the process's ID now, or the app is closing.
			last = fmt.Errorf("Scenra is not running, or did not answer: %w", err)
		case refused:
			return "", c.failed(ExitFailed, text)
		default:
			return text, ExitOK
		}
	}
	return "", c.failed(ExitUnreachable, "scenra: "+last.Error())
}

// tabs lists the open tabs.
func (c *run) tabs(args []string) int {
	if len(args) > 0 {
		return c.failed(ExitUsage, "scenra tabs: takes no arguments")
	}
	text, code := c.call(ToolTabs, nil)
	if code != ExitOK {
		return code
	}
	var tabs []Tab
	if err := json.Unmarshal([]byte(text), &tabs); err != nil {
		return c.failed(ExitFailed, "scenra: the app listed its tabs unreadably: "+err.Error())
	}
	if c.json {
		if tabs == nil {
			tabs = []Tab{}
		}
		c.writeJSON(tabs)
		return ExitOK
	}
	for _, t := range tabs {
		mark := " "
		if t.Shown {
			mark = "*"
		}
		line := mark + " " + t.ID + "  " + t.Folder
		if t.File != "" {
			if rel, err := filepath.Rel(t.Folder, t.File); err == nil && !strings.HasPrefix(rel, "..") {
				line += "  " + filepath.ToSlash(rel)
			} else {
				line += "  " + t.File
			}
		}
		if t.Unsaved {
			line += "  (unsaved)"
		}
		if t.Working {
			line += "  (agent working)"
		}
		fmt.Fprintln(c.stdout, line)
	}
	return ExitOK
}

// view tells what the tab shows.
func (c *run) view(args []string, notes string) int {
	if len(args) > 0 {
		return c.failed(ExitUsage, "scenra view: takes no arguments")
	}
	text, code := c.call(scenraview.ToolView, map[string]any{"notes": notes})
	if code != ExitOK {
		return code
	}
	return c.say(text)
}

// fileArg is the file a command names in args: its absolute path when it is there from the working directory, so it names the tab holding it too, else as given, relative to the tab's project.
func (c *run) fileArg(name string, args []string) (string, int) {
	if len(args) != 1 {
		return "", c.failed(ExitUsage, "scenra "+name+": takes one FILE")
	}
	path := args[0]
	if _, err := os.Stat(path); err == nil {
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
	}
	return path, ExitOK
}

// file calls the tool name about the file args name.
func (c *run) file(name string, args []string, a map[string]any) int {
	path, code := c.fileArg(strings.TrimPrefix(name, "get_"), args)
	if code != ExitOK {
		return code
	}
	a["path"] = path
	text, code := c.call(name, a)
	if code != ExitOK {
		return code
	}
	return c.say(text)
}

// image renders what args and a name to a PNG, copied to out when set.
func (c *run) image(args []string, a map[string]any, out string) int {
	path, code := c.fileArg("image", args)
	if code != ExitOK {
		return code
	}
	a["path"] = path
	text, code := c.call(scenraview.ToolImage, a)
	if code != ExitOK {
		return code
	}
	png := scenraview.RenderedPNG(text)
	if out != "" {
		if png == "" {
			return c.failed(ExitFailed, "scenra: the app told of no PNG: "+text)
		}
		data, err := os.ReadFile(png)
		if err != nil {
			return c.failed(ExitFailed, "scenra: "+err.Error())
		}
		if err := os.WriteFile(out, data, 0o644); err != nil {
			return c.failed(ExitFailed, "scenra: "+err.Error())
		}
		os.Remove(png)
		if abs, err := filepath.Abs(out); err == nil {
			out = abs
		}
		text, png = strings.Replace(text, png, out, 1), out
	}
	if c.json {
		c.writeJSON(map[string]any{"path": png, "text": text})
		return ExitOK
	}
	return c.say(text)
}

// check tells the problems of the files and folders args name.
func (c *run) check(args []string) int {
	if len(args) == 0 {
		return c.failed(ExitUsage, "scenra check: takes a folder or file, or several")
	}
	type result struct {
		Path     string `json:"path"`
		Text     string `json:"text,omitempty"`
		Problems bool   `json:"problems"`
		Error    string `json:"error,omitempty"`
	}
	var results []result
	code := ExitOK
	for _, path := range args {
		text, found, err := scenraview.Checked(path)
		r := result{Path: path, Text: text, Problems: found}
		if err != nil {
			r.Error = err.Error()
		}
		if err != nil || found {
			code = ExitFailed
		}
		results = append(results, r)
	}
	if c.json {
		c.writeJSON(results)
		return code
	}
	for i, r := range results {
		if i > 0 {
			fmt.Fprintln(c.stdout)
		}
		if r.Error != "" {
			fmt.Fprintln(c.stderr, "scenra check: "+r.Error)
			continue
		}
		fmt.Fprint(c.stdout, r.Text)
	}
	return code
}
