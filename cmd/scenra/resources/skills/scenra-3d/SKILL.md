---
name: scenra-3d
description: Author, inspect and display 3D models directly in Scenra designs using .cad.yaml, .sculpt.yaml, .assembly.yaml, .texture.yaml, .scene.yaml, .material.yaml, .animation.yaml and .cutscene.yaml source files (or .glb/.gltf/.obj/.stl meshes) under assets/ with the model element and Scenra's MCP tools. Load whenever a task creates, edits, animates or inspects a 3D model, prop, product or character in a Scenra design.
---

# Making and displaying 3D models in Scenra

Scenra compiles and draws 3D source files in place directly from `assets/`, and reloads a model automatically whenever its source or any file it depends on changes. Make 3D objects by writing their YAML source files with your own file tools and placing a `model` element in the `.scenra` design—do not shell out to external renderers or export intermediate `.glb`/PNG files for ordinary in-canvas models.

When a task needs what this built-in loop lacks—importing a generated or downloaded mesh, projecting concept art onto a model, rigging, animation clips, exports, turntables, sprite sheets, or fitting a model to reference pictures—use the `kiln` command line: Scenra puts its own Kiln on your `PATH`, the same version that draws the canvas. Run `kiln skill` first and follow the skill it prints only for those steps. Keep its outputs under `assets/`, keep using the `model` element, `get_view` and `get_model` rather than Kiln's own view sheets, previews and MCP server for what they cover, and never run `kiln assets key`, which manages the user's API keys.

## Format references

Before writing a source file, read the reference for its format so every key, unit and enum is exact:

- **Hard surfaces** (furniture, mugs, frames, wheels, props, machines): [references/cad.md](references/cad.md) (`*.cad.yaml`)
- **Organic forms & characters** (creatures, characters, bodies, heads, limbs, strands, cloth panels, feathers): [references/sculpt.md](references/sculpt.md) (`*.sculpt.yaml`)
- **Combining parts and procedural PBR materials**: [references/assembly.md](references/assembly.md) (`*.assembly.yaml`)
- **Procedural tileable textures**: [references/texture.md](references/texture.md) (`*.texture.yaml`)
- **Multi-object scenes and custom lighting**: [references/scene.md](references/scene.md) (`*.scene.yaml`) and [references/material.md](references/material.md) (`*.material.yaml`)
- **Keyframe animations and timeline cutscenes**: [references/animation.md](references/animation.md) (`*.animation.yaml`) and [references/cutscene.md](references/cutscene.md) (`*.cutscene.yaml`)

## Workflow

1. **Keep sources together in `assets/models/<name>/`**: put every file of a model in its own subfolder under `assets/models/`, such as `assets/models/mug/mug.cad.yaml`, `assets/models/mug/mug.assembly.yaml`, or `assets/models/fox/fox.sculpt.yaml`. Paths inside an assembly, scene or cutscene are relative to that file.
2. **Write a short checklist first**: before writing YAML, list the silhouette and proportions that make the subject recognisable, its defining features (for a pelican riding a bicycle, the long bill and pouch, wings on the handlebars, feet on the pedals), the parts that must touch cleanly, and the colors and materials the design needs.
3. **Choose the right format for each form**:
   - Model **organic forms** (bodies, heads, limbs, ears, tails, hair strands, cloth panels) as sculpts (`*.sculpt.yaml`). A pile of separate primitives reads as a toy: keep forms that flow together (such as a neck into a body) in one blended sculpt surface (`smoothness` / `k`), and taper thin parts (such as feathers, ears or tails) to a point instead of ending them flat.
   - Model **hard surfaces** (frames, wheels, furniture, cups, machines) as CAD (`*.cad.yaml`), using `params`, `revolve`, `sweep`, `loft`, `extrude2d`, booleans and bevels for crisp edges and exact alignment (`on`, `align`).
   - Combine parts and assign procedural PBR materials (`preset`, `color`, `roughness`, `metallic`, `edgeWear`, `creviceGrime`) in an assembly (`*.assembly.yaml`). An assembly references `cad:` and `sculpt:` sources directly; use `build:` on a `sculpt:` part (such as `targetTris`) when you need to tune its mesh density. Keep sculpt `resolution` reasonable (`64`–`96` for fast iteration, `112`–`144` when fine detail needs it) and set `triangles` when appropriate so full builds stay responsive.
   - Compose multi-object environments, custom lights, cameras or animated actors in a scene (`*.scene.yaml`), optionally driven by `*.animation.yaml` and `*.cutscene.yaml`.
4. **Place and configure the `model` element in a design**: reference the source or mesh directly (`*.cad.yaml`, `*.sculpt.yaml`, `*.assembly.yaml`, `*.scene.yaml`, `.glb`, `.gltf`, `.obj`, `.stl`):
   ```
   model "Ceramic mug" src="assets/models/mug/mug.assembly.yaml" camera="35 20" class="h-56"
   ```
   Built-in display attributes on `model` (all also overridable on component `use` instances):
   - `camera="az el"`: orbit angle in degrees (`0` front, `90` right) and elevation (`-89` to `89`, default `35 20`). When the user drags a model on the canvas, Scenra updates `camera=`—keep the file's `camera` unless asked to change it.
   - `scene-camera="<id>"`: frame through a named camera object or glTF camera node inside a `*.scene.yaml` (such as `scene-camera="hero"` or `scene-camera="char/HeadCam"`).
   - `spin=<deg/s>`: rotates the model continuously on the live canvas (`0`–`360`) while stills show it at `camera`.
   - `lighting="auto|studio|scene"` and `shading="lit|clay|wireframe|normal"`: control lookdev lighting and shading.
   - `sky="true|false"`, `grid="true|false"`, `floor="true|false"`: show the scene skybox instead of transparent compositing, overlay a Y=0 ground grid, or add a neutral floor under non-scene models.
   - `isolate="id1 id2"` / `hide="id1 id2"`: isolate or hide scene object IDs.
   - `params="k1=v1 k2=v2"` and `seed=<int>`: override CAD/sculpt/assembly parameters or procedural random seed so one source can display multiple variants in the same design.
   - `anim="assets/.../walk.cutscene.yaml"` and `anim-time=<seconds>`: play a timeline cutscene live on the canvas and pose it at `anim-time` (default `0`) in stills and thumbnails.
5. **Check for source problems**: call `get_view` (or run `scenra check` when working outside the app). It validates every 3D model and attached cutscene the folder's designs use and reports diagnostics with file, line and fix. Fix all `error` diagnostics—while a source fails to parse or build, the canvas keeps the last good model. Review `warning` diagnostics carefully: an intentional overlap (such as a handle sunk into a mug body) may stand, whereas disconnected pieces, tiny features or paint shapes missing the surface usually need fixing.
6. **Review from multiple angles and shading modes with `get_model`**: call the `scenra` MCP server's `get_model` tool with `tab` and `path` (such as `assets/models/mug/mug.assembly.yaml`).
   - Without `views`, `azimuth`/`elevation` or `scene_camera`, `get_model` renders a labelled 6-view turnaround sheet (`front`, `right`, `back`, `left`, `top`, `iso`) at full quality and returns the PNG path plus a structural summary (kind, triangle/object/material counts, dimensions and bounding box in metres, and camera IDs).
   - Pass `views` (such as `["front", "right"]`), `azimuth` and `elevation` (such as `azimuth=35, elevation=20`), or `scene_camera` for targeted checks, plus optional `size`.
   - Use `shading` (`lit`, `clay`, `wireframe`, `normal`, `unlit`, `depth`, `id`, `face-orientation`, `uv`, `matcap`, `ao`), `lighting`, `sky`, `grid`, `floor`, `isolate`, `hide`, `params`, `seed`, `anim` and `anim_time` to inspect silhouette, topology, UVs, normals, parameter variants or animation keyframes.
   - `get_model` always builds the full-quality model, never a draft. Complex sculpts can take over 30 seconds: if `get_model` reports that the model is still building in the background, wait a few seconds and call `get_model` again to retrieve the finished PNG rather than treating it as an error.
7. **Inspect and iterate**: read every rendered PNG and its summary against your checklist. Look for gaps, floating parts, misaligned joints, lumps, faceting, flat plates, square ends, wrong proportions, or poor color contrast. Edit the source files and re-check with `get_view` and `get_model` until the whole checklist holds—treat the first render as a draft. Call `get_image` on the `.scenra` design when you want to verify how the model looks in the full screen layout.
