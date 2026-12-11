# 3D models

A design holds a 3D object as a `model` element naming a source file of `assets/`, and Scenra draws it in place by linking [Kiln](https://github.com/nsgo-dev/headless-kiln) as a Go library. An agent makes one by writing files, as it makes designs.

## Why a library

- The files stay the only channel between the user and the agent. A command line makes pictures that go stale once their source changes, and a new angle needs a new render.
- An MCP server of Kiln's would still ship a second executable and still hand designs finished pictures.
- Simple solids written in the `.scenra` file itself would repeat Kiln in a smaller form, and make only simple shapes.

## Boundaries

- Kiln owns the source formats, their checks and references, building, and the component that shows a model, so other NSGo apps use the same one.
- `flowfile` knows only the element and where its file lies, never what the file holds.
- `scenraview` draws models through an interface its host gives and never imports Kiln, so apps embedding it do not carry a 3D engine. `cmd/scenra/models` implements that interface with Kiln for the app alone; the macOS QuickLook preview and thumbnail extensions do not link Kiln because App Sandbox denies reading sibling `assets/` directories outside the previewed `.scenra` file, so they draw a box placeholder instead.
- Sources are files of `assets/` beside the pictures. What is built from them is a cache of the app's, never part of the project.

## Drawing

- A model at rest is a still picture, and goes live only while it spins or the user turns it. A folder may show many models, and each live one holds a GPU surface.
- Drawings that do not play, such as thumbnails and rendered PNGs, show the same still picture, so a model needs no poster. Hosts passing `Models` to `Preview` show a draft while the full model builds in the background, and `Thumbnail` tries the full build within half of a short time budget before falling back to a draft and then a placeholder.
- Models build in the background, as building takes from milliseconds for a part to over half a minute for a detailed sculpt. A draft shows first, and the last good model stays when a build fails.
- A model depends on the files its source uses, which only Kiln knows, so what draws a model follows them. The scan tells only that a model is there, and a source changing draws no design again.
- A design drawn again mounts its models afresh, as any change to its file does while an agent writes. A picture kept of each model covers the new drawing until it is ready, and stays while the source does not build.
- A model selected rests, so the user turns it from its camera rather than from wherever its spin got to.
- Turning a model takes the drag on a layer of the canvas's content over that model alone, so the camera around it still hears the wheel, pinches and presses. The design follows the camera without drawing again, and the file takes it once, as the drag ends.
- A use's model is turned in its component, or by the use's `camera`, not by dragging the use.

## Making models

- A skill of its own teaches modelling and carries the format references, generated from the linked Kiln so they cannot disagree with it.
- The editor's server reports each source's problems by line and renders a model from several angles, since an agent cannot see the canvas.
- The user turns a model on the canvas, which saves its angle in the design. Its shape is the agent's to change, as Scenra has no modelling tools.
- Sprite sheets, turntable clips and comparing a model with a reference picture stay out, as they serve exports rather than designs.
