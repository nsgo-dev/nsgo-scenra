---
name: scenra-3d
description: Author 3D models for Scenra designs by writing .cad.yaml, .sculpt.yaml, .assembly.yaml, .texture.yaml or .scene.yaml source files under assets/ and placing them with the model element. Load only when a task asks to create, edit or inspect a 3D model, prop, product or character in a Scenra design.
---

# Making 3D models in Scenra

Scenra compiles and draws 3D source files in place directly from `assets/`, and reloads a model automatically whenever its source or any file it depends on changes. Make 3D objects by writing their YAML source files with your own file tools and placing a `model` element in the `.scenra` design—do not run any 3D command-line tool and do not export `.glb`, PNG or video files yourself.

## Format references

Before writing a source file, read the reference for its format so every key, unit and enum is exact:

- **Hard surfaces** (furniture, mugs, frames, wheels, props, machines): [references/cad.md](references/cad.md) (`*.cad.yaml`)
- **Organic forms** (creatures, characters, bodies, heads, limbs, feathers, cloth): [references/sculpt.md](references/sculpt.md) (`*.sculpt.yaml`)
- **Combining parts and procedural PBR materials**: [references/assembly.md](references/assembly.md) (`*.assembly.yaml`)
- **Procedural tileable textures**: [references/texture.md](references/texture.md) (`*.texture.yaml`)
- **Multi-object scenes and custom lighting**: [references/scene.md](references/scene.md) (`*.scene.yaml`) and [references/material.md](references/material.md) (`*.material.yaml`)

## Workflow

1. **Keep sources together in `assets/models/<name>/`**: put every file of a model in its own subfolder under `assets/models/`, such as `assets/models/mug/mug.cad.yaml`, `assets/models/mug/mug.assembly.yaml`, or `assets/models/fox/fox.sculpt.yaml`. Paths inside an assembly or scene are relative to that file.
2. **Write a short checklist first**: before writing YAML, list the silhouette and proportions that make the subject recognisable, its defining features (for a pelican riding a bicycle, the long bill and pouch, wings on the handlebars, feet on the pedals), the parts that must touch cleanly, and the colors and materials the design needs.
3. **Choose the right format for each form**:
   - Model **organic forms** (bodies, heads, limbs, ears, tails, feathers, cloth) as sculpts (`*.sculpt.yaml`). A pile of separate primitives reads as a toy: keep forms that flow together (such as a neck into a body) in one blended sculpt surface (`smoothness` / `k`), and taper thin parts (such as feathers, ears or tails) to a point instead of ending them flat.
   - Model **hard surfaces** (frames, wheels, furniture, cups, machines) as CAD (`*.cad.yaml`), using `params`, `revolve`, `sweep`, `loft`, `extrude2d`, booleans and bevels for crisp edges and exact alignment (`on`, `align`).
   - Combine parts and assign procedural PBR materials (`preset`, `color`, `roughness`, `metallic`, `edgeWear`, `creviceGrime`) in an assembly (`*.assembly.yaml`). An assembly references `cad:` and `sculpt:` sources directly; use `build:` on a `sculpt:` part (such as `targetTris`) when you need to tune its mesh density. Keep sculpt `resolution` reasonable (`64`–`96` for fast iteration, `112`–`144` when fine detail needs it) and set `triangles` when appropriate so full builds stay responsive.
4. **Place the model in a design**: reference the source file directly with a `model` element in the `.scenra` file:
   ```
   model "Ceramic mug" src="assets/models/mug/mug.assembly.yaml" camera="35 20" class="h-56"
   ```
   `camera="az el"` sets the angle in degrees around the model (`0` front, `90` right) and above it (`-89` to `89`, default `35 20`); optional `spin=30` rotates it on the canvas while still renders show it at `camera`. When the user turns a model on the canvas, Scenra updates `camera=` in the `.scenra` file—keep the file's `camera` unless asked to change it.
5. **Check for source problems**: call `get_view` (or run `scenra check` when working outside the app). It validates every 3D model the folder's designs use and reports diagnostics with file, line and fix. Fix all `error` diagnostics—while a source fails to parse or build, the canvas keeps the last good model. Review `warning` diagnostics carefully: an intentional overlap (such as a handle sunk into a mug body) may stand, whereas disconnected pieces, tiny features or paint shapes missing the surface usually need fixing.
6. **Review from multiple angles with `get_model`**: call the `scenra` MCP server's `get_model` tool with `tab` and `path` (such as `assets/models/mug/mug.assembly.yaml`).
   - Without `views` or `azimuth`/`elevation`, `get_model` renders a labelled 6-view turnaround sheet (`front`, `right`, `back`, `left`, `top`, `iso`) at full quality and returns the PNG path.
   - Pass `views` (such as `["front", "right"]` or `["top"]`) for specific standard viewpoints, or `azimuth` and `elevation` (such as `azimuth=35, elevation=20`) for a close check of a particular angle or joint, and optional `size` for pixel resolution.
   - `get_model` always builds the full-quality model, never a draft. Complex sculpts can take over 30 seconds: if `get_model` reports that the model is still building in the background, wait a few seconds and call `get_model` again to retrieve the finished PNG rather than treating it as an error.
7. **Inspect and iterate**: read every rendered PNG against your checklist. Look for gaps, floating parts, misaligned joints, lumps, faceting, flat plates, square ends, wrong proportions, or poor color contrast. Edit the source files and re-check with `get_view` and `get_model` until the whole checklist holds—treat the first render as a draft. Call `get_image` on the `.scenra` design when you want to verify how the model looks in the full screen layout.
