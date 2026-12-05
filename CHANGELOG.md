# Changelog

## [Unreleased]

- Support macOS QuickLook previews and Finder thumbnails of `.scenra` files, backed by the reusable `scenraview.Preview` and `scenraview.Thumbnail`.
- Open the settings in a dialog from a gear at the end of the title bar, over any tab, leaving the Home tab to the recent folders.
- Float the sidebar and the assistant as cards over the canvas, which runs under them while **Fit** still centers between them, and make the title bar's tabs full-height rectangles, the Home tab named **Home**.
- Open a folder or a Scenra file by dropping it on the home page.
- Drop recent folders that no longer exist from the home page.
- Choose a light or dark theme, or follow the system, in **Settings** → **General**.
- Add design variables in a folder's `variables.yaml`, as Figma's: colors, lengths and words that classes name as `bg-brand` or `p-(--gutter)`, CSS values with `calc()`, `color-mix()`, relative colors and generated `shades()`, and modes such as brands or densities beside light and dark that designs, elements, uses and variants show with `mode=`, each component drawn beside it in the other modes, and a **Variables** page listing their values in light and dark in the modes picked there.
- Support Liquid Glass on design boxes, slots and component uses with `glass=regular`, `glass=clear`, `glass=none` and optional `interactive`.
- Add `scenraview.Still.Files` and `scenraview.ProjectFiles`, drawing a Scenra file from its project's files read on another machine, nested projects' inherited ones included, without touching the local disk.
- Add `OnElementMenu` and `OnNodeMenu` to `scenraview.Options`, telling the host app of right clicks on a design's elements and a flow chart's nodes, such as to open its own menus there.
- Add default visual, layout, multilingual, light/dark mode and render-check design guidelines to the bundled `scenra` and `scenra-app` skills so the assistant draws cleaner, adaptive interfaces by default.
- List a folder's files in icon tabs atop the sidebar, one per platform's screens, then flows, views and components, each grouped by `name=` as designs are, in place of the sidebar's single list and the **Components** page.
- Lay out an app on several platforms as one project sharing its components, views, flows, assets, catalogs and variables at the top, each platform's screens in a folder of its own such as `desktop/` and `mobile/`, switched to in place while the assistant keeps its conversations, its screens filling outlets with and tapping into the shared views, in the editor and `Check` alike, as the bundled skill now teaches.
- Fix `scenraview.Still`, and so `Preview` and `Thumbnail`, drawing a view that fills an outlet inside its host instead of alone at the outlet's size and in its look, as the editor does, without first showing it at its device's size.

## [0.3.0] - 2026-11-24

- Show designs in several languages: texts name messages of the folder's `locales/` catalogs, named as NSGo's, such as `en.yaml` and `zh-Hans.yaml`, with `key=`, and show them in the interface's language.
- Add `scenraview.Showcase`, drawing a project's components together as **Components** shows them, and draw flow charts with `scenraview.Still`, as the editor lays them out, both read-only, and pack a file's several designs in `scenraview.Still` under their names as the editor does instead of in one long column.
- Fix a chart holding a single flow taking no room, which kept **Fit** from framing it.
- Fix the names of designs and flows zoomed far out covering the row above.

## [0.2.0] - 2026-11-21

- Add `scenraview.Check`, telling the problems of a folder's or a file's Scenra files, as the MCP server reports them, without opening Scenra.
- Draw any design or view inside another with `use` by its name, leaving `components/` to the shared components.
- Shape a design's frame, its background, outline and corners, with `class=` on its line, so the assistant no longer draws a second frame inside it.
- Fix a view filling an outlet flashing at its device's size, a large rounded phone frame, before taking its outlet's, and framing its content with a device's outline and corners instead of its outlet's, which doubled a panel's or card's own.

## [0.1.1] - 2026-11-18

- Add a language setting choosing English, Simplified Chinese or the system's language, which applies at once and is kept for later starts.
- Redesign the website after Agio's, with screenshots of a music app's designs and flows in both languages and appearances.
- Fix a comment card opening at the corner of the icon or text pressed instead of beside the pointer.

## [0.1.0] - 2026-11-18

Scenra's first release: a desktop designer whose assistant, a coding agent you already use, draws an app's screens and flow charts in plain-text files.

- Add folder workspaces of plain-text `.scenra` files holding phone, tablet and desktop designs drawn from Tailwind-shaped primitives, or flow charts.
- Add an assistant run through Agio by Claude Code, Codex or another coding agent, which works on the selection, resolves comments and keeps each folder's conversations.
- Add components shared by designs, with variants, states, overrides and slots, shown together from **Components**.
- Add outlets filling a window's content with another design, and play designs as the app would through their taps.
- Add comments and notes on design elements, pictures from the folder's `assets/`, and each file's Git changes in the sidebar.
- Add a tab per folder beside a Home tab of recent folders and the settings, reopened at the next start.
- Add macOS, Windows and Linux builds in English and Simplified Chinese, which update themselves.
