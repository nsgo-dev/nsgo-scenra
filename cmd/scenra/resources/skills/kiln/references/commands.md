<!-- Generated from the linked Kiln CLI command table; do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->

# Kiln CLI commands

Capabilities `kiln` provides beyond Scenra's built-in `model` element, `get_view` checks and `get_model` renders. Pass `-json` on any command for structured output and run `kiln help <command>` for all flags.

## Reference fitting & visual QA

Match models against concept art or orthographic reference images, compare renders pixel-by-pixel, and check exposure.

| Command | Summary |
| --- | --- |
| `kiln reference` | Turn a concept image or turnaround sheet into reference masks and a *.reference.yaml for compare and fit: key out the background, split the views, and scale them to a stated real height |
| `kiln compare` | Compare a model's silhouettes with orthographic reference images at the reference's own scale: IoU, extents and over/under regions attributed to parts |
| `kiln fit` | Fit chosen numbers of a sculpt or CAD file to the silhouettes of reference images by a deterministic bounded search, and write them back into a copy of the file |
| `kiln diff` | Compare two PNG renders pixel-by-pixel (metrics, diff bounding box and optional visual diff) |
| `kiln scopes` | Measure image exposure, luminance distribution, highlight/black clipping, saturation and dynamic range, optionally writing a visual RGB/luminance histogram PNG |

## Rigging & character animation

Auto-rig meshes, synthesize humanoid locomotion/action clips with gameplay events, and retarget animations or BVH mocap.

| Command | Summary |
| --- | --- |
| `kiln rig` | Fit a humanoid skeleton named for NSGo Game's humanoid roles, or a quadruped one, to an unskinned mesh and weight it by geodesic voxel binding, so kiln retarget and gltfClip animate it |
| `kiln clip` | Generate a humanoid rig's walk, run or idle with planted feet or its attack or jump with hit, takeoff and landing events, mirror, reverse, retime or loop one of its clips with its events, or play an NSGo Game animation graph, as a named glTF animation a cutscene's gltfClip plays |
| `kiln retarget` | Carry a humanoid model's animation clips, or a BVH motion capture, onto another humanoid rig, as named glTF animations a cutscene's gltfClip plays |

## Spritesheets, videos & offline rendering

Bake 2D/2.5D game spritesheets and atlases, render 360° turntables or cutscene MP4/GIF videos, run CPU path tracing/AOV/HDR/EXR/panorama/stereo renders, batch queues, and material shader balls.

| Command | Summary |
| --- | --- |
| `kiln sprite` | Bake 3D scenes (static or animated) into a multi-direction transparent spritesheet PNG and an engine-ready JSON atlas for 2D/2.5D games |
| `kiln turntable` | Orbit a camera 360 degrees around the scene (or -target) to numbered frames, sheet, GIF or MP4 |
| `kiln frames` | Render the frames of -anim, a timeline cutscene at -fps, to frame-%06d.png, with manifest.json, a contact sheet and optionally a GIF and an MP4 |
| `kiln render` | Render the scene, posed at -t or -frame when -anim is given, or a model file under studio lights, to one PNG |
| `kiln batch` | Run a YAML queue of render jobs (multiple cameras, viewpoints, shading modes, lighting overrides or poses), reusing loaded scenes across jobs, and build jobs that build sculpt, assembly or CAD variants over params and seeds side by side and list them in a manifest |
| `kiln material` | Render a standalone Blender-style shader ball preview of a *.material.yaml file or procedural PBR preset under calibrated 3-point studio lighting |

## Mesh processing, baking & export

Modify meshes (decimation, LODs, repair, modifiers, auto-UV), bake lightmaps or high-to-low PBR maps, synthesize standalone texture files, audit UVs, export .glb/.obj/.stl/.3mf/.step, generate dimensioned SVG engineering drawings, and import external models.

| Command | Summary |
| --- | --- |
| `kiln mesh` | Run geometry modifiers (repair, Loop subdivision, mirror, Taubin smoothing, taper, twist, bend, QEM decimation, LOD chains, auto-UV unwrap, center, ground, normalize-size) and export to .glb, which keeps skins, vertex colours and PBR maps, or .obj, .stl, .3mf or .step, which warn about what they drop |
| `kiln bake` | Bake global illumination (lightmaps and light probes) for static objects into a *.lightmaps.yaml sidecar beside the scene |
| `kiln bakemaps` | Bake high-poly geometry and materials onto a low-poly mesh as tangent-space normal, AO, curvature, height, basecolor, packed ORM, emissive and opacity PBR maps embedded in .glb |
| `kiln texture` | Synthesize deterministic, tileable procedural PBR maps (BaseColor, Normal, packed ORM, Height and Emissive) and a *.material.yaml from a -preset or a *.texture.yaml layer stack, or apply them onto a 3D model .glb |
| `kiln uv` | Export a 2D [0,1] UV wireframe layout PNG and audit UV coverage, overlaps, out-of-bounds and zero-area UV triangles |
| `kiln export` | Export a 3D scene (and one or more timeline cutscenes as named glTF clips, or a posed frame) to .glb, .obj, .stl, .3mf or .step |
| `kiln draw` | Write a dimensioned SVG engineering drawing of a part or assembly: third-angle front, top and right views with hidden lines dashed, overall dimensions, bore and boss callouts with their positions, and a title block |
| `kiln cad` | Build a watertight parametric polyhedral hard-surface assembly from a *.cad.yaml file and export to .glb, .obj, .stl, .3mf or .step |
| `kiln sculpt` | Generate a watertight organic 3D mesh, optionally skinned to bones, from a declarative SDF / metaball smooth-blend YAML file and export to .glb, .obj, .stl, .3mf or .step |
| `kiln assemble` | Compile and combine organic *.sculpt.yaml parts (with skins), hard-surface *.cad.yaml parts and procedural PBR materials into a standard .glb and/or *.scene.yaml, or into .obj, .stl, .3mf or .step |
| `kiln import` | Import an external 3D model (.glb, .gltf, .obj or .stl) into a ready-to-render NSGo Game *.scene.yaml with auto-framed camera and studio lighting |

## Deep inspection & scaffolding

Measure clearances, contacts, cross-sections, wall thickness, 3D printability, topology and recognized CAD features, or scaffold starter templates.

| Command | Summary |
| --- | --- |
| `kiln inspect` | Report the built scene's counts, bounds, camera, lights, islands and, with -anim, its animation over every frame, with every diagnostic, and measure clearances, sections and wall thickness of a scene or model; CPU only unless -render |
| `kiln init` | Scaffold a game asset project: a ready-to-render character, prop or scene template with materials (and looping animations for character), a sculpt template (*.sculpt.yaml), a skinned template (a boned sculpt, its scene and a walk cutscene posing its joints), a cad template (*.cad.yaml), or an assembly template (*.assembly.yaml) of a sculpt and a CAD part |

## Free 3D asset libraries

Search and download CC0, CC-BY and public-domain models, materials and HDRIs with licence metadata (never run `kiln assets key`).

| Command | Summary |
| --- | --- |
| `kiln assets` | Search free model, material and HDRI libraries, download an asset with its licence and hashes, fetch its preview, and manage the API keys some libraries need |

## Already covered by Scenra built-in

Prefer Scenra's built-in `model` element and `scenra` MCP tools (`scenra-3d` skill) over these commands during normal design work:

| Command | Scenra equivalent |
| --- | --- |
| `kiln check` | Handled automatically by Scenra's `get_view` and `scenra check`; only run `kiln check` directly for CLI-only audits such as `-print fdm\|sla\|sls`, `-min-wall`, `-min-clearance` or `-budget`. |
| `kiln help` | Run `kiln help <command>` to check any command's exact flags. |
| `kiln mcp` | Scenra already connects agents to its own `scenra` MCP server. |
| `kiln preview` | Scenra's canvas already renders and live-reloads 3D models in place; do not launch `kiln-preview`. |
| `kiln schema` | Full JSON Schema dump when you need field-level schema descriptions beyond the synced references. |
| `kiln spec` | Synced into `scenra-3d/references/` and `kiln/references/`; run `kiln spec <format>` only if checking a user-installed newer kiln. |
| `kiln views` | Handled by Scenra's `get_model` MCP tool (supports turnaround sheets, custom angles, shading modes, lighting, isolate/hide, params/seed and cutscene poses). |
