---
name: kiln
description: Use the kiln command-line tool for 3D workflows beyond Scenra's built-in model element and MCP tools: reference-image silhouette comparison and fitting, auto-rigging and procedural animation clips, 2D spritesheets, turntable/cutscene MP4/GIF renders, CPU path tracing and AOV/HDR/EXR exports, mesh modifiers and map baking, .glb/.obj/.stl/.3mf/.step exports, dimensioned SVG engineering drawings, deep geometry inspection, and free 3D asset library search/download. Load only when a task asks for one of these CLI capabilities; use scenra-3d for normal in-canvas 3D authoring and display.
---

# Kiln CLI for extended 3D workflows

Scenra already compiles, checks (`get_view` / `scenra check`), renders (`get_model`) and displays (`model` element with lighting, shading, sky, grid, floor, isolate/hide, params/seed, scene cameras and cutscene playback) 3D models in place. Use the `scenra-3d` skill for ordinary 3D authoring and canvas display.

Load this skill when a task needs capabilities **outside** Scenra's built-in loop. First check that `command -v kiln` succeeds (Scenra bundles `kiln` matched to its linked version and puts it on the agent's `PATH` when enabled in Settings › 3D models). If `kiln` is unavailable, ask the user to enable Kiln in Settings › 3D models or install it.

Always pass `-json` to receive a single structured JSON document on stdout (including on errors), and run `kiln help <command>` to verify exact flags.

## References (synced with the bundled Kiln)

- **All CLI commands and Scenra boundaries**: [references/commands.md](references/commands.md)
- **Reference-sheet format (`*.reference.yaml`)**: [references/reference.md](references/reference.md)
- **Batch render/build queue format (`*.batch.yaml`)**: [references/batch.md](references/batch.md)
- For model, scene, material, texture, animation and cutscene YAML specs, read the `scenra-3d` skill's references.

## Common workflows

1. **Match concept art or reference photos (`reference`, `compare`, `fit`)**:
   - Turn a concept image or turnaround sheet into masks and a `*.reference.yaml`:
     `kiln reference -json -height <metres> -views <front,side,...> -o assets/models/<name>/<name>.reference.yaml <image>`
   - Measure silhouette IoU and per-part over/under mismatches:
     `kiln compare -json -suggest <source> <reference.yaml>`
   - Fit sculpt or CAD parameters deterministically before refining by eye:
     `kiln fit -json -ref <reference.yaml> -auto <source>` (or `-vary <params>` for CAD)
2. **Rigging, locomotion/action clips & retargeting (`rig`, `clip`, `retarget`)**:
   - Auto-rig an unskinned humanoid or quadruped mesh with geodesic voxel weights: `kiln rig -json ...`
   - Generate planted-foot walk/run/idle or attack/jump clips with gameplay events, or edit/loop/mirror clips: `kiln clip -json ...`
   - Retarget glTF animations or BVH mocap onto another humanoid rig: `kiln retarget -json ...`
   - Display the resulting rigged `.glb` and `*.cutscene.yaml` directly in Scenra with `model src=... anim=...`.
3. **Spritesheets & offline video renders (`sprite`, `turntable`, `frames`, `render`, `batch`, `material`)**:
   - Bake multi-direction transparent or pixel-art spritesheets + TexturePacker JSON atlas:
     `kiln sprite -json -o assets/<name>-sprite.png <source>`
   - Render a 360° turntable or cutscene video (`-mp4` needs `ffmpeg`; fall back to `-gif` only if `-mp4` fails):
     `kiln turntable -json -mp4 -o <tmp-dir> <source>` or `kiln frames -json -anim <cutscene> -mp4 -o <tmp-dir> <scene>`
     Copy `anim.mp4` into `assets/` and show it with a `video` element plus a still `poster=` PNG.
   - Run offline CPU path tracing (`kiln render -renderer pathtrace -denoise`), HDR/OpenEXR AOV passes (`-format exr -passes all`), panoramas, stereo, motion blur, batch queues (`kiln batch`), or shader-ball previews (`kiln material`).
4. **Mesh processing, baking, export & engineering drawings (`mesh`, `bake`, `bakemaps`, `texture`, `uv`, `export`, `draw`, `cad`, `sculpt`, `assemble`, `import`)**:
   - Run modifiers (repair, subdivide, decimate, LOD chains, auto-UV unwrap, mirror/taper/twist/bend) with `kiln mesh`.
   - Bake lightmaps/probes (`kiln bake`), high-to-low PBR maps (`kiln bakemaps`), standalone procedural PBR texture files (`kiln texture`), or UV audits (`kiln uv`).
   - Export `.glb`, `.obj`, `.stl`, `.3mf` (3D printing) or `.step` (CAD B-rep) with `kiln export`, `kiln cad`, `kiln sculpt`, or `kiln assemble`.
   - Generate dimensioned third-angle SVG engineering drawings with `kiln draw`.
5. **Deep geometry inspection & printability (`inspect`, `check`)**:
   - Measure clearances, contacts, cross-sections, wall thickness, topology, CAD features and 3D printability: `kiln inspect -json ...`
   - Run printability/budget gates: `kiln check -json -print fdm|sla|sls -min-wall ... -min-clearance ... -budget mobile|desktop|hero <source>`.
6. **Free 3D asset libraries (`assets`)**:
   - Search and download CC0, CC-BY and public-domain models, materials and HDRIs with licence and credit files:
     `kiln assets search -json <query>`, `kiln assets preview`, `kiln assets get -json ...`
   - **Never run `kiln assets key`**, which manages the user's API keys.

## Guardrails

- Do not invoke `kiln views`, `kiln preview`, `kiln mcp`, or basic `kiln check` when Scenra's built-in `model` element, `get_view` and `get_model` already cover the task.
- Keep model sources under `assets/models/<name>/`, and only reference files in `.scenra` designs that `kiln` reported writing under `assets/`.
