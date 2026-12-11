# 3D models

A design holds a 3D object as a `model` element naming a source or mesh file of `assets/`, and Scenra draws it in place by linking [Kiln](https://github.com/nsgo-dev/headless-kiln) as a Go library. An agent authors ordinary models by writing YAML source files and checking them through Scenra's server, while the bundled `kiln` CLI provides capabilities beyond Scenra's built-in display and authoring loop.

## Why library plus CLI

- **In-canvas models stay live source files**: linking Kiln lets the canvas render and hot-reload sources directly without intermediate exports that go stale when sources change.
- **Built-in display covers lookdev and playback**: the `model` element exposes Kiln's full `modelview` display surface (lighting, shading, sky, grid, floor, object visibility, parametric/seed overrides, named scene cameras, and timeline cutscene playback) directly in `.scenra` files.
- **Extended 3D pipelines stay in `kiln` CLI**: workflows outside design display and basic authoring—reference-image fitting, auto-rigging and procedural clips, 2D spritesheets, MP4/GIF turntables, CPU path tracing and AOV/EXR renders, mesh modifiers and baking, CAD/3D-print exports, SVG engineering drawings, deep geometry inspection, and free asset libraries—stay in the bundled `kiln` executable rather than bloating Scenra's UI or MCP surface.
- **One version, synced together**: `tools/kiln.sh` bundles the exact Kiln version linked in `go.mod`, `tools/kiln.sh sync` updates `go.mod` and regenerates both `scenra-3d` and `kiln` skill references, and drift tests fail when Kiln adds formats, display properties, or CLI commands Scenra has not reviewed yet.

## Boundaries

- Kiln owns the source formats, their checks and references, building, and the component that shows a model, so other NSGo apps use the same one.
- `flowfile` knows only the element, its display/animation attributes, and where its files lie, never what the files hold.
- `scenraview` draws models through interfaces its host gives and never imports Kiln, so apps embedding it do not carry a 3D engine. `cmd/scenra/models` implements those interfaces with Kiln for the app alone; the macOS QuickLook preview and thumbnail extensions do not link Kiln because App Sandbox denies reading sibling `assets/` directories outside the previewed `.scenra` file, so they draw a box placeholder instead.
- Sources live in `assets/` beside the pictures. What is built from them is a cache of the app's, never part of the project.

## Drawing

- A model at rest is a still picture, and goes live only while it spins, plays a cutscene, or the user turns it. A folder may show many models, and each live one holds a GPU surface.
- Drawings that do not play, such as thumbnails and rendered PNGs, show the still picture posed at `anim-time` (or rest), so a model needs no poster. Hosts passing `Models` to `Preview` show a draft while the full model builds in the background, and `Thumbnail` tries the full build within half of a short time budget before falling back to a draft and then a placeholder.
- Models build in the background, as building takes from milliseconds for a part to over half a minute for a detailed sculpt. A draft shows first where supported, and the last good model stays when a build fails.
- A model depends on the files its source uses, which only Kiln knows, so what draws a model follows them. The scan tells only that a model or cutscene is there, and a source changing draws no design again.
- A design drawn again mounts its models afresh, as any change to its file does while an agent writes. A picture kept of each model covers the new drawing until it is ready, and stays while the source does not build.
- A model selected rests, so the user turns it from its camera rather than from wherever its spin or cutscene got to.
- Turning a model takes the drag on a layer of the canvas's content over that model alone, so the camera around it still hears the wheel, pinches and presses. The design follows the camera without drawing again, and the file takes it once, as the drag ends.
- A use's model is turned in its component, or by the use's `camera`, not by dragging the use.

## Authoring and syncing with Kiln

- `scenra-3d` teaches built-in 3D authoring and display, carrying generated format references for all in-canvas formats (`cad`, `sculpt`, `assembly`, `texture`, `scene`, `material`, `animation`, `cutscene`).
- `kiln` teaches the CLI capabilities outside Scenra's built-in loop, carrying a generated command catalog and CLI-only format references (`reference`, `batch`).
- The editor's server reports each model and cutscene's problems by line in `get_view`, and `get_model` renders full-quality views (including diagnostic shading modes, lookdev toggles, parameter overrides, and cutscene poses) alongside geometry summary metrics.
- Updating Kiln runs `tools/kiln.sh sync [commit]` (or `go get` + `go generate ./cmd/scenra/models`), followed by `go tool nsgo check && go tool nsgo test` to catch any new Kiln formats, `modelview` display options, or CLI commands.
