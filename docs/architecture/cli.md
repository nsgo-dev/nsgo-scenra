# Command line

`scenra <command>` acts on the running app, so what it asks shows in the window at once, or checks files without it. It is the app's own executable: `main` hands a known command to `cmd/scenra/cli` before `nsgo.Run`, since NSGo's `commands:` cannot take the app's name.

## Reaching the app

- The app runs a second loopback MCP server, `scenraview`'s `Control`, beside the agents' one. Agents never get its address or token, as Agio lists a server's tools to every caller, so tools that change what the user sees stay out of their reach; the agents' tools answer through both from one implementation.
- Each window publishes a session file of its process, URL, token and whether it is a development build, under the user's configuration folder in `<app id>/control`. The folder is the user's alone and the file is written whole before it gets its name. NSGo's data folder would do, but no API gives it outside a running app.
- The app removes its file as the window closes; a client removes those whose process is gone, tries the rest, those of its own kind of build first, and takes no answer from any as Scenra not running.
- Any process of the user may drive the window, the commands agents run included, as they may write the files anyway. A page in a browser cannot: it knows no token, and the server refuses other origins.

## Naming the tab

- A call names its tab by ID, by folder, by a file in it, by the working directory, or else acts on the tab shown, and the deepest folder holding a path wins. The server decides, comparing paths with their links resolved, since a tab's ID hashes its folder as opened and `/tmp` is `/private/tmp` on macOS.
- A call ends once its tab closes instead of waiting for its caller to give up, as the editor's scope drops the work posted to it; this holds for agents too.
- Reading a hidden tab lays it out as the shown one, since hidden tabs stay laid out.

## Words and results

- Its words are English only, like the tools' descriptions, as it runs before NSGo knows the user's language.
- Exit codes tell callers apart: 0 done, 1 refused or problems found, 2 misused, 3 Scenra not running, 4 timed out. `--json` writes what a script reads.
- `check` needs no app: it reports what the server would through `scenraview.Checked`, without layout.
