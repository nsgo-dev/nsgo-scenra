<!-- Generated from the linked Kiln library (format: "batch"); do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->

# Batch format

a YAML queue of render jobs and of build jobs that build sculpt, assembly or CAD variants over params and seeds; run with kiln batch <file>.

```text
Inputs resolve against this file's directory first, outputs against the working directory. Types: s string, b bool, i integer, n number, [t] list, {name:t} mapping. ! required, =default.
Render keys mirror kiln render's flags, camelCased. A build job's variants are its matrix's combinations (names sorted, first outermost) times its seeds; the same file builds the same outputs and manifest.
File: Defaults the jobs share. scene:s (scene of jobs without one), anim:s, size:s=960x540 (WxH), fps:i, buildManifest:s=out/<file>.variants.json (lists build outputs with params, seed, sha256), jobs!:[Job] (run in order; consecutive build jobs side by side (-workers))
Job: A render job, or with build a build job taking only name, build, o, params, matrix, seed, seeds, flags. name:s (default job-N, or the build file's name), build:s (*.sculpt.yaml, *.assembly.yaml or *.cad.yaml to build per variant), params:{name:n} (-param values), matrix:{name:[n]} (a variant per combination), seeds:i|[i]|'a..b' (a variant per seed), flags:[s] (more build flags, e.g. [-resolution, '32']), scene,anim:s, o:s (output; {name} {variant} {seed} {i} {<param>}, or _<variant> added; default out/<name>.png|.glb), size:s (WxH), ss,msaa:i, camera:s, view:s (as kiln render -view), frameObject:s, t:n s, frame,fps:i, format,shading:s, passes:[s], wireframe:b, wireframeColor:s, grid,bounds,guides,stamp,studio,transparent:b, exposure:n, tonemap:s, gamma:n, isolate,hide:[s], stereo:s, ipd,convergence:n, renderer:s, spp,bounces:i, seed:i (render: path tracer's; build: the file's)
Example:
scene: bike.scene.yaml
size: 480x270
jobs:
  - {name: front, view: front}
  - {name: hero, camera: hero, renderer: pathtrace, spp: 64}
  - name: rock
    build: rock.sculpt.yaml
    seeds: 1..20
    matrix: {size: [0.8, 1.2]}
```
