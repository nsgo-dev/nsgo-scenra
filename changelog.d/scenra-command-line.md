### Added

- Add the `scenra` command line, which lists the open tabs, tells what a tab shows, lays out and renders designs from the running app, and checks files without it. (#71 by @houko)
- `scenra open` shows a folder or Scenra file in its tab and brings the window to the front, `scenra home` shows the home page, and commands start Scenra when it is not running, never a second copy beside one running. (#72, #80 by @houko)
- `scenra show`, `select`, `zoom` and `set` show a design, select an element or node, move the canvas and change view settings in a tab without bringing the window forward. (#73 by @houko)
- `scenra write` writes a Scenra file through the app, which shows it at once and opens a new one, refusing while there are unsaved changes or an agent works unless `--force`, and `scenra save`, `undo` and `redo` act on the file shown. (#74 by @houko)
- `scenra` is on the PATH of Windows installs, and the macOS app menu's Install Command Line Tool… links it into `~/.local/bin`. (#75 by @houko)
