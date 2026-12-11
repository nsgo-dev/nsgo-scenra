# Changelog

Published release notes live on [GitHub Releases](https://github.com/nsgo-dev/nsgo-scenra/releases); upcoming changes wait in [`changelog.d/`](changelog.d/README.md).

## [0.6.1] - 2026-12-11

### Changed

- Link Kiln once and give the assistant the full `kiln` command line and Kiln's own skill from the app itself, instead of shipping and looking for a separate `kiln` executable, and remove the 3D models settings page. (#95 by @oneo-me, #97 by @houko)

### Fixed

- Export images and render them for the assistant in the background, without a window flashing on screen or taking the focus, and stop cropping designs larger than the display. (#99 by @oneo-me)
- Stop crashing when exporting an image on Linux. (#99 by @oneo-me)
