# Changelog

Published release notes live on [GitHub Releases](https://github.com/nsgo-dev/nsgo-scenra/releases); upcoming changes wait in [`changelog.d/`](changelog.d/README.md).

## [0.6.0] - 2026-12-11

### Added

- Add a `model` element that draws a 3D model of `assets/` in place from its CAD, sculpt, assembly, scene, `.glb`, `.gltf`, `.obj` or `.stl` file with lighting, shading, sky, grid, floor, visibility filters, parameter overrides, scene cameras and cutscene animation playback, redraws it as its sources change, and turns by dragging it once selected. (#89, #96 by @oneo-me)
- Teach agents to author and inspect 3D models with a synced `scenra-3d` skill, model and cutscene diagnostics in `get_view` and `scenra check`, and multi-angle/shading renders with geometry summaries via `get_model`, while syncing a dedicated `kiln` skill for extended Kiln CLI workflows. (#94, #96 by @oneo-me)
- Build Windows on ARM installers and packages, so Windows 11 ARM PCs run Scenra natively. (#92 by @Laotree)
