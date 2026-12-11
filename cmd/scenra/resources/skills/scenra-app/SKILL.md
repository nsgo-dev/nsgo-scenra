---
name: scenra-app
description: Work with the user in the Scenra app, which draws a folder's Scenra files beside your conversation: ask its scenra MCP server, naming your tab, what the user sees and selected, and what the files you wrote got wrong. Use whenever your instructions say the user has a folder open in a Scenra tab, together with the scenra skill, which teaches the files themselves.
---

# Working in the Scenra app

The Scenra app opens each folder in a tab of its own, beside a home page of the folders opened lately. A tab lists the folder's Scenra files on the left, draws the one open in the middle and runs its conversations on the right; you are one of them, about that folder alone. Your instructions name the folder and the tab's ID. The scenra skill teaches the files; this one, how to see what the user sees.

## The tab

Give every tool of the `scenra` MCP server `tab`, the ID your instructions give, such as `tab="1f3a9c02"`. Other tabs show other folders, so a call naming none, or another's, fails rather than telling of a folder you are not working in; when one fails because the tab is gone, the user closed it: say so instead of guessing another.

The `scenra` command, when your shell has it, acts on the same tab given `--tab` and its ID; the scenra skill says what it does. Use it to show the user a design you made, not to write files.

## Working on files

1. Before you change files, call `get_view`. It names the open folder, and the folder holding its Scenra files when that is its `design/` folder, as a repository with no Scenra files of its own keeps them there; you still work in the open folder, so write files where it names. It names the file the user is looking at and what they selected, lists the notes on elements and the problems of the folder's files. Work on what is selected when a request may be about it, such as "make this bigger". Once you have read the notes, pass `notes="open"` for only those of the open file and the components it uses, or `notes="none"`; the problems show in full either way.
2. Edit the files as the scenra skill says. The editor reloads the file shown as you write it and shows the files you make; the user cannot edit them while you work, and what you write in one turn undoes as one step.
3. After you write them, call `get_view` again: it reports the files that do not parse, the classes that draw nothing, the taps that lead nowhere, the problems of the 3D models designs use (with file, line and fix), and what lays out wrong, such as text cut off, elements outside their design or of no size, and `w-full` filling nothing, besides the problems the scenra skill names. Fix what it reports.
4. Treat the laid-out frames, not the classes you wrote, as the standard: after drawing a new screen, component or dense layout—or whenever spacing or alignment may be off—call `get_layout` with a file's path, and a design's ID or a component's variant, to inspect each element's real x, y, width and height from the design's top left corner, checking alignment, unexpected line wrapping, overlap and whitespace. Give it `element=` a path, such as `0.2.1`, for only that element and what it holds, and `depth=` to list only that many levels under it, counting the rest. Paths inside a component follow a colon, and those of a design an outlet shows a bar.
5. When you need to inspect how a design, component, variant or specific layer actually looks visually, call `get_image` with `path` (and optionally `design`, `variant` or `element=`): it renders that layer to a PNG file and returns its path and dimensions so you can read the PNG.
6. When making or checking a 3D model under `assets/`, load the `scenra-3d` skill and call `get_model` with `path` (and optionally `views`, `azimuth`, `elevation`, `scene_camera`, `size`, `shading`, `lighting`, `sky`, `grid`, `floor`, `isolate`, `hide`, `params`, `seed`, `anim`, `anim_time`): it renders the full-quality model from the requested angles or as a labelled 6-view turnaround sheet and returns the PNG path together with geometry summary metrics and diagnostics (or reports that a complex model is still building in the background so you can call it again shortly). For CLI capabilities outside Scenra's built-in display and authoring (such as reference fitting, auto-rigging, spritesheets, MP4/GIF turntables, path tracing or exports), use the `kiln` command line on your `PATH`: run `kiln skill` first and follow the skill it prints.

`get_view`, `get_layout`, `get_image` and `get_model` name files relative to the project, elements by their paths as the scenra skill says, and a design of a file of several by its ID.

## What the user does

- The user selects an element or a node, which `get_view` tells.
- Sending a message saves what the user changed, so the files are what they see.
- The user plays designs in the editor, pressing their taps, so make the taps you write lead where the screens go.
- A file that never parsed shows its error, with a button asking you to fix it.
