# Changelog

All notable changes to Goshtoso are documented in this file.

## [v0.6.6] - 2027-01-02

### Added

- Use `MediaViewport` and `MediaControls` to zoom, pan and fit images or SVG diagrams. Inline content keeps normal page scrolling. Expanded views support pinch, drag and double-tap.
- `MediaViewer` can open its own dialog or use an application dialog. `MediaGallery` adds thumbnail navigation, keyboard shortcuts, swipes and pagination. Applications supply stable item keys and load more items on request.

### Upgrading

- Existing views need no changes. For the new components, serve the optional viewer or viewport CSS and JavaScript from the same version. The viewer script includes the viewport runtime. Keep both stylesheets together because `media-viewer.css` imports `media-viewport.css`. Tailwind CSS remains at 4.3.3.

## [v0.6.5] - 2026-12-29

### Added

- Drawers can show a leading header control and switch to nonmodal behavior above a configured viewport width. Existing drawers stay modal by default.
- Combobox options can display leading content without changing the selected label or submitted value.

### Fixed

- Scoped file input validation styles to reduce style recalculation when an application replaces unrelated page content. Validation still follows `aria-invalid`.

### Upgrading

- Update the bundled JavaScript and CSS together. Applications that build their own CSS should refresh `goshtoso-theme.css` to include the new file input variant. Tailwind CSS remains at 4.3.3.

## [v0.6.4] - 2026-11-16

### Fixed

- Expose Combobox multiple-selection support to assistive technology.

### Changed

- Update Go dependencies and build container images.

## [v0.6.3] - 2026-11-15

### Fixed

- Vertically center icons and text within segmented radio options.

## [v0.6.2] - 2026-11-13

### Added

- Public Card density, rich ChatBubble content and custom native Dialog headers.
- Banner content and action slots.

### Fixed

- Keep Popover panels in the viewport and scope their triggers to their owner.
- Keep Combobox search out of form values and expose multiselect state through
  the option. Restore Dropdown hover feedback and dismiss Tooltip before a
  custom trigger action.
- Ignore a queued native Dialog open after a fragment removes the dialog.
- Serve demonstration photographs from the site module so consumer builds
  do not embed them.

## [v0.6.0] - 2026-11-03

### Added

- `layout.Instance.WithContentDrag(true)` enables mouse or pen pickup from
  non-interactive content, item padding and nested collection background.
  Nested cards retain their own movement scope; controls keep their actions.
- Pointer dragging displays a passive ghost and insertion gap in Stack, Grid
  and Masonry. Real item order changes only after an accepted drop. Escape,
  blur, resize and rejected moves clear temporary feedback; reduced motion
  skips displacement animations.

### Changed

- Layout movement handles display six-dot grips with localized accessible
  names, matching tooltips and targets of at least 44 by 44 CSS pixels.

### Upgrading

- Public configuration structs are unchanged. Body dragging is opt-in and
  replaces non-interactive text selection. Default pickup remains handle-only;
  touch keeps native body scrolling and uses the movement handles.
- Update the library and served CSS/JavaScript together. Go 1.27.3, templ
  v0.3.1100, Tailwind 4.3.3, HTMX 4.0.0 and Alpine 3.17.2 remain unchanged.

## [v0.5.0] - 2026-11-01

### Added

- Core `layout.Container` arranges arbitrary components in responsive Stack,
  Grid or Masonry, with natural-height content and full-width items.
- Optional movement supports pointer, keyboard and named commands within and
  between compatible containers. Nested containers retain their own movement scope.
- Typed layout expressions provide accessible handle names, instructions and
  announcements. Native disabled fieldsets, identity collisions and structural
  changes during a gesture prevent stale moves.
- A public Layout documentation page demonstrates Card, Panel, chart, table,
  TextInput and plain content together, with nested groups and an empty inbox.

### Upgrading

- Existing components remain compatible. Layout is part of the core module;
  it does not require a separate dependency.
- Update the library and served CSS/JavaScript together. Go 1.27.3 and templ
  v0.3.1100 remain unchanged, as do Tailwind 4.3.3, HTMX 4.0.0 and Alpine 3.17.2.
- Applications own order, validation, drafts and persistence. `layout:move`
  reports an accepted local move, not a server save. Use distinct movement
  groups for page groups and the widgets inside them.
- Without JavaScript or ResizeObserver, Masonry falls back to responsive Grid.
  Movement handles stay hidden and disabled without JavaScript; applications
  needing editing in that mode must provide their own explicit server controls.

## [v0.4.7] - 2026-11-01

### Fixed

- Top-level Sidebar items honor `Collapsible` and `Open`, with a native
  disclosure button, keyboard controls and an accessible expanded state.

### Upgrading

- Existing public fields control this behavior. The templ requirement remains
  v0.3.1100. CSS and bundled JavaScript versions remain unchanged.

## [v0.4.6] - 2026-10-30

### Added

- Public Theme Editor and isolated Theme Playground components for configuring
  semantic colors, fonts, and live previews.

### Fixed

- Tooltip hover portals dismiss when their trigger is activated.
- Table click and keyboard actions, chat Enter-to-send, dropdown shortcut text,
  and inline keyboard examples retain their behavior with the new templ runtime.
- The documentation site preserves sidebar scroll position and reveals active
  navigation entries only when they are outside the viewport.

### Upgrading

- Use Go 1.27.3 or newer. Upgrade the templ runtime and generator to v0.3.1100
  together, then regenerate your application's own `.templ` files. Library
  components remain pre-generated; never regenerate the Go module cache.
- Native event handlers supplied through `templ.Attributes` require
  `templ.JSFuncCall`, or `templ.JSUnsafeFuncCall` for trusted application-authored
  JavaScript. Plain strings are sanitized. Use served image URLs for ordinary
  image attributes rather than relying on unrestricted data URLs.
- Update the library and served assets together. Tailwind CSS remains 4.3.3,
  HTMX remains 4.0.0, and Alpine.js remains 3.17.2. Refresh Arai Hû identity
  fallbacks from the pinned Assets v0.2.6 distribution.

## [v0.4.5] - 2026-10-26

### Fixed

- Escape closes the innermost open Popover or Dropdown and returns focus to its trigger. A nested action menu no longer closes its parent popover on the same key press.

### Upgrading

- Update the library and served Goshtoso JavaScript together. Public Go APIs, CSS, bundled HTMX and Alpine versions remain unchanged.

## [v0.4.4] - 2026-10-25

### Added

- Combobox options accept non-interactive trailing content through `Option.Trailing`. Supporting counts stay outside the closed selection label and submitted value.

### Fixed

- Escape cancels deferred keyboard opening and focus work, so a pending ArrowDown action cannot reopen a dismissed combobox.

### Upgrading

- Update the library and served Goshtoso JavaScript together. CSS, bundled HTMX and Alpine versions remain unchanged.

## [v0.4.3] - 2026-10-25

### Fixed

- Combobox options now receive keyboard focus after opening. Arrow navigation skips disabled options, Enter and Space select, and Escape returns focus to the trigger. Search inputs retain native Home/End caret movement.

## [v0.4.2] - 2026-10-25

### Site and asset maintenance

- Remove the retired product from the organization showcase and its captured
  site images.
- Refresh the catalog compatibility fixture from Assets v0.2.5 while preserving
  the existing generated Heroicons names.
- Keep the verified release image as the source of the public site update.

## [v0.4.0] - 2026-10-10

### Generic text diff

- Add `diff.Diff` to compare any text: prose, source code, logs, or configuration.
  The pull-request-style layout includes line-number gutters, change markers,
  aligned replacement padding, and native bounded scrolling. Sources stack on
  small screens and support Goshtoso and Minimal themes in light and dark modes.
- Add `diff.RowsFromText(before, after)`, backed by `sergi/go-diff` v1.4.0, to
  calculate complete line changes, independent source numbers, and unequal
  replacement blocks. Applications may also provide comparison rows directly.
- Preserve whitespace, Unicode, real blank lines, and escaped HTML-looking text.
  The helper recognizes LF and CRLF separators and includes separator changes
  in the comparison. No JavaScript is required to render or scroll the viewer.
- Support expression overrides and ordinary HTMX fragment replacement, with a
  specification, documentation examples, and calculation/browser coverage.

### Upgrading

- No breaking API changes or migration steps are required. Update the library
  and served CSS together to include the new Diff styles. Tailwind CSS remains
  at 4.3.3; bundled HTMX and Alpine versions are unchanged.

## [v0.3.4] - 2026-10-09

### Select change events

- Emit one bubbling `change` event after a mouse or keyboard pick changes the
  submitted value. HTMX filters can use `InputAttrs` with `hx-trigger="change"`
  without watching private Select state.
- Keep initialization, same-value picks, and programmatic model/input
  synchronization silent. Selecting an empty option follows the same
  value-change policy. Shell-mode children continue to own their events.
- Document the public event contract and add a working HTMX filter example,
  with browser coverage for keyboard selection, form inclusion, empty values,
  external synchronization, and light/dark themes.
- Consumers with custom selection watchers or manual change dispatch for HTMX
  filtering should remove that workaround to avoid duplicate requests. Update
  the bundled Goshtoso JavaScript together with the library; HTMX and Alpine
  dependency versions are unchanged.

### Documentation and build

- Build the documentation site against the repository checkout and verify the
  published package with a separate, isolated consumer fixture.
- Refresh the public consumer skill and simplify App Shells guides.
- Update build images and GitHub Actions dependencies, and accept unquoted
  Tailwind versions during release publication. CSS remains built with
  Tailwind CSS 4.3.3.

## [v0.3.3] - 2026-09-11

### Component text

- Allow applications to override built-in labels, status messages, and accessible
  names through typed expression sets. Configure application defaults, apply
  request-scoped overrides, or override an individual component. English remains
  the default; applications choose languages and provide translations.
- Load expression sets from JSON or YAML bytes, files, and Go filesystems,
  including embedded files. Validate properties and named placeholders, and use
  the generated JSON Schema for editor completion and validation.

### Documentation and examples

- Add an internationalization guide, file-format reference with SchemaTree, and
  live examples in English, Portuguese, Spanish, Simplified Chinese, and German.
- Simplify documentation and navigation, and add a Deployment Console example
  with its own navbar, responsive sidebar, search, creation, and approval flow.
  The example simulates deployments and preserves its state in the URL.

### Fixes

- Escape request text in demo HTML handlers to prevent reflected HTML injection.
- Correct standalone example dependency checksums and browser-test navigation.
- Existing applications can keep their current component configuration. No
  runtime asset upgrade or migration is required for this patch.

## [v0.3.2] - 2026-09-11

### Release images

- Publish the documentation site image under the release version after the
  full release gates and GitHub release publication succeed.
- Point the GHCR `latest` tag to the latest stable GitHub release, preventing
  older release reruns and main-branch builds from replacing it.
- Display the released library version in release images. No consumer API,
  runtime asset, or migration changes are required.

## [v0.3.1] - 2026-09-11

### Iconpack memory and integrity

- Generate icon libraries from verified disk-backed sources, reading and
  copying one image at a time instead of retaining the complete pack in memory.
- Preserve deterministic catalog, manifest, provenance, licensing and image
  bytes, with hash verification during publication and no overwrite of output.
- Capture source provenance under the mutation lock and propagate cancellation
  through source acquisition and cache publication using Muamba v0.0.6.
- Existing iconpack consumers require no configuration or API migration.

## [v0.3.0] - 2026-09-10

### Breaking runtime migration

- Upgrade bundled HTMX to 4.0.0 and Alpine.js, collapse, focus, and mask to
  3.17.2. Load the official HTMX Alpine compatibility extension before Alpine.
- Drop HTMX 2 compatibility. Components, application examples, SSE/WebSocket
  integrations, and app-shell navigation use the HTMX 4 contracts.
- Consumers must migrate custom HTMX event listeners and attributes, return
  fragments for `HX-Request-Type: partial`, and review explicit attribute
  inheritance. Field-validation requests now identify the field with the
  `X-Goshtoso-Field` form parameter instead of the removed `HX-Trigger-Name`
  header. See the tracked
  `.agents/skills/htmx/reference/migration.md` guide for the migration checklist.
- Upgrade application runtime assets and server handlers together. Custom
  runtime loaders must preserve the manifest's extension and Alpine load order.

### Component modernization

- Simplify request, streaming, and component lifecycle handling around native
  HTMX 4 and Alpine behavior, including tables, forms, comboboxes, overlays,
  and notifications.
- Preserve sidebar position during navigation and reveal the active entry only
  when it is outside the visible region.
- Improve dialog sizing and editor examples, contain and center the cookie
  banner preview, and correct Card example order and section spacing.

### Documentation

- Add interactive desktop and mobile app-shell examples on their dedicated pages.
- Remove duplicate sidebar sections and scope AI Agents navigation to its page.
- Update runtime manifests, generated assets, integration guidance, and browser
  regression coverage for the new runtime baseline.

## [v0.2.10] - 2026-09-09

### SchemaTree fixes

- Keep constraint code borderless when embedded in prose-styled pages, without
  resetting caller-owned rich description styling.
- Anchor nesting guides below disclosure chevrons independently of descriptions,
  constraints, and other branch content, preserving the original disclosure gap.
- Verify guide placement and code styling across mobile and desktop layouts,
  light and dark modes, and the Goshtoso and Minimal themes.

## [v0.2.9] - 2026-09-08

### SchemaTree

- Added the format-neutral `schematree.SchemaTree` component for read-only
  schema documentation, with native expandable branches and caller-owned lazy children.
- Descriptions accept escaped plain text or arbitrary `templ.Component` content,
  including caller-rendered and sanitized Markdown. Rich content takes precedence.
- Added field types, constraints, reference/component slots, and required,
  nullable, and deprecated annotations. Optional labels are opt-in.
- Uses italic monospace types, theme-aware danger-colored required labels,
  vertical nesting guides, and responsive layouts without horizontal dividers.
- Includes shared styles in both published CSS assets; no new browser runtime
  or external dependency is required. Existing component APIs are unchanged.

### Upgrade note

- Import `github.com/araihu/goshtoso/components/schematree`; callers retain
  schema parsing, reference resolution, cycle limits, and HTML sanitization.
- Includes the dependency refresh from `main`: Arai Hû Assets `v0.2.3` and
  `gofrs/flock` `v0.13.1`. Bundled Alpine.js and HTMX versions are unchanged.
- The documentation site adopts this API in the follow-up dependency-pin change.

## [v0.2.8] - 2026-09-03

### CodeBlock runtime and API

- Moved CodeBlock copying from inline Alpine expressions into Goshtoso's
  first-party progressive-enhancement bundle and a standalone
  `/assets/js/code-block.js` runtime.
- Added stable semantic hooks, delegated fragment handling, accessible success
  and error feedback, and hidden-by-default controls when no runtime is loaded.
- Added `codeblock.Config.DisableCopyButton` so consumers can omit the complete
  copy control while preserving syntax highlighting and layout.

### Upgrade note

- The zero-value CodeBlock configuration remains compatible and keeps the copy
  control. Consumers loading `head.Dependencies()` receive the new behavior
  automatically; selective consumers may load the standalone CodeBlock runtime.

## [v0.2.7] - 2026-08-24

### Go toolchain

- Raised the module, workspace, CI, and container toolchain baseline to Go
  1.27.0.
- Refreshed module metadata with Go 1.27.0.

### Upgrade note

- Consumers building Goshtoso from this release need Go 1.27.0 or newer.

## [v0.2.6] - 2026-08-19

### Consumer-agent guidance

- Reconciled the `using-goshtoso` ecosystem baseline with Goshtoso `v0.2.5`,
  Goshtoso Charts `v0.0.2`, Goshtoso App Shells `v0.1.6`, and Margo `v0.0.6`.
- Added selection guidance for Dropdown, Popover, Split Button, Action Group,
  and Navbar secondary navigation.
- Documented the current focused Charts APIs and Margo's layout-neutral `ssg`
  package.

### Release integrity

- Preserved hidden `.coverage/` files when uploading release artifacts so the
  verified coverage handoff reaches the publishing job.
- Installed Playwright's system dependencies in every Dagger browser container
  so a warm browser cache cannot omit required shared libraries.
- Raised the shared E2E action and navigation budgets to tolerate observed
  self-hosted runner latency without retrying assertions.

### Upgrade note

- No Go API or runtime changes are required. Consumer agents should reinstall
  the released `using-goshtoso` skill to receive the updated guidance and API
  reference.

## [v0.2.5] - 2026-08-18

### Site navigation and module showcases

- Mounted the Charts module landing page with static SVG, interactive, and 3D showcase frames.
- Restored the Examples family sidebar with module links and one entry for each runnable example.
- Aligned browser contracts with the dedicated Icon Catalog route and the current App Shells and Component Page APIs.

## [v0.2.4] - 2026-08-18

### Release integrity

- Removed duplicate social metadata from the component documentation shell so current-source SEO checks and crawlers see one canonical head contract.

## [v0.2.3] - 2026-08-18

### Release integrity

- Removed unused chart migration metadata and stale route code so the standalone site passes the release lint gate.
- Preserved rendered chart examples while keeping provenance documentation in the published attribution text.

## [v0.2.2] - 2026-08-18

### Release integrity

- Regenerated the bundled JavaScript artifact so release verification and downstream deployments consume source-synchronized assets.
- Pinned the demo site to the published `v0.2.1` module for standalone dependency resolution.

## [v0.2.1] - 2026-08-18

### Documentation and site navigation

- Added tab-style secondary navigation with scoped sidebars for Core, AI Agents, Icons, Charts, App Shells, and Examples.
- Migrated the Goshtoso Charts documentation into the site, including scoped routes, examples, and the theme playground.
- Added dedicated Icon Catalog, Icon Packs, App Shells, and Examples navigation while streamlining the AI Agents guidance.
- Added global search coverage across components, icons, charts, app shells, and examples, with contextual ranking.
- Added generated sitemap XML and `llms.txt` endpoints and linked them from the site footer.

### Component API

- Added the consumer-owned secondary-row contract to Navbar, including arbitrary templ content, links, actions, and menu composition.

## [v0.2.0] - 2026-08-16

### New composition primitives

- Added the public `components/popover` primitive for composing a positioned
  surface from a consumer-owned trigger and arbitrary content, with click,
  hover, and context activation plus placement, ARIA, and focus semantics.
- Added the public `components/splitbutton` primitive for composing one
  primary action beside a consumer-owned dropdown of related actions.
- Split button menu items support captions, leading and trailing icons,
  native links, new-tab metadata, HTMX attributes, and local handlers.

### Consumer iconpack integration

- Added the demo's consumer-local Heroicons pack, including its Muamba config,
  lockfile, generated sprite and Go bindings, provenance, and license output.
- Preserved SVG root paint attributes during iconpack generation so consumer
  icons can inherit `currentColor` when rendered from the generated sprite.

### Upgrade note

- These APIs are additive. Button now keeps leading icons and labels aligned in
  a single inline flex row; consumers that depended on the old default display
  behavior should review their custom overrides.
- The Heroicons pack is demo-owned and is not part of Goshtoso's embedded icon
  catalog; consumers should provide their own pack configuration and assets.

## [v0.1.16] - 2026-08-16

### Interaction and theme semantics

- Added reduced-motion behavior across the component and demo surfaces.
- Made click-triggered Tooltips persistent with reflected `aria-expanded` and
  `aria-controls` state, keyboard activation, Escape dismissal, and outside-click
  dismissal without moving focus.
- Moved Tooltip panels to the semantic radius contract and added governed
  backdrop and elevation roles for overlays and compact controls.

### Upgrade note

- Existing component APIs remain compatible. Custom themes may override the new
  backdrop and elevation roles documented in `docs/THEMING.md`.

## [v0.1.15] - 2026-08-15

### Iconify icon packs

- Extended `iconpack` to emit selected SVG icons as Iconify-compatible
  `icons.json`, with a configurable prefix and per-icon dimensions, alongside
  the existing sprite and typed Go bindings.

### Upgrade note

- Existing sprite, Go binding, provenance, and license outputs remain
  compatible. Consumers can load the generated `icons.json` as a Mermaid
  Iconify pack.

## [v0.1.14] - 2026-08-12

### Consumer-agent ecosystem discovery

- Made the `using-goshtoso` skill inspect Goshtoso components, Charts, Margo,
  App Shells, and Iconpack before authoring custom HTML, CSS, or JavaScript.
- Added version-aware ecosystem and runtime references, including reproducible
  selected-tag guidance for Iconpack generation.
- Strengthened distribution tests for the complete skill package and its
  self-contained streamed discovery guidance.

### Upgrade note

- No Go API or runtime changes are required. Consumers using the bundled agent
  skill should reinstall it from `v0.1.14` to receive the new discovery flow.

## [v0.1.13] - 2026-08-11

### Modern-based Arai Hû theme

- Adopted the verified Arai Hû Assets `v0.2.1` fallback release.
- Aligned Arai Hû typography and corner geometry with the Modern theme by
  using Lato and `--radius-sm`, while preserving the Arai Hû semantic palette.
- Kept Goshtoso's curated 67-symbol typed Heroicons surface separate from the
  broader Assets UI sprite.

### Upgrade note

- No Go API changes are required. Consumers serving the Arai Hû fallback
  should update the stylesheet and Goshtoso dependency together.

## [v0.1.12] - 2026-08-09

### TOFU iconpack sources

- Added the Muamba-backed `.iconpack.yaml` and `.iconpack.lock.yaml` flow for
  consumer-owned icon packs, without reading or changing an existing Muamba
  manifest in the consumer repository.
- Added Git tree, archive, single-file, and multi-source inputs with explicit
  first trust, later byte verification, deterministic names, typed Go bindings,
  sprites, provenance, licenses, and atomic output publication.
- Updated the Goshtoso site guide and Bootstrap Icons browser proof to exercise
  the generic source contract through the core `components/icon` API.

### Upgrade note

- Existing embedded icons and the previous source-manifest flags remain
  compatible. Consumers using the new config flow do not install Muamba; the
  generator uses Muamba `v0.0.5` as an in-memory Go library and never creates
  `.iconpack.engine.yaml`.

## [v0.1.11] - 2026-08-09

### Arbitrary consumer icon packs

- Extended `iconpack` beyond the Arai Hu Assets catalog: consumers can bring
  any SVG icon pack, or a single icon, through a hashed JSON or YAML source
  manifest and a source root or verified archive.
- Added deterministic standalone SVG normalization, typed consumer-local Go
  bindings, sprite output, provenance, licenses, and exact source hashes while
  preserving the existing `components/icon` rendering and accessibility
  contract.
- Added a checked-in Bootstrap Icons example and browser proof in the
  Goshtoso site, plus the `/docs/iconpack` usage guide for both source modes.

### Upgrade note

- Existing embedded Heroicons and the Arai Hu Assets release mode remain
  compatible. Consumers may adopt arbitrary packs without modifying the
  embedded Goshtoso icon package.

## [v0.1.9] - 2026-08-08

### Consumer-local icon packs

- Added consumer-local `iconpack` generation from a verified Arai Hu Assets
  release root or archive, preserving the catalog's canonical names and sprite
  symbols while generating a parallel Go package.
- Added generated `Icon`, `Lookup`, `Name`, `Glyph`, `Config`, and `SpriteURL`
  usage through the core `components/icon` API, with licenses, provenance, and
  manifest outputs kept beside the generated package.
- Added the Goshtoso `/docs/iconpack` guide, Icon workbench examples, and
  focused external-consumer/browser proof for generated icons and their sprite.

### Upgrade note

- Existing bundled Heroicons and the core `components/icon` API remain
  unchanged. Consumers should use the generator's exact release hashes and
  serve the generated sprite from the configured same-origin URL.

## [v0.1.8] - 2026-08-07

### Scroll region boundary cues

- Added `components/scrollregion` for bounded, independently scrollable content
  with semantic top and bottom boundary indicators.
- Added HTMX-aware runtime initialization and cleanup for scroll, resize, and
  dynamic-content changes without intercepting pointer input.
- Published the generated JavaScript, Tailwind CSS, and consumer-agent API
  references required by downstream renderers.

### Upgrade note

- Existing components are unchanged. Consumers can render
  `scrollregion.ScrollRegion(scrollregion.Config{...})` wherever a bounded
  vertical viewport needs non-interactive overflow cues.
- Stable component identity and the public catalog page follow in the site pin
  update after this root package is reachable as `v0.1.8`.

## [v0.1.7] - 2026-08-02

### Reduced-motion pressed cards

- Corrected `card.InteractionPressed` to transition the Tailwind v4 individual
  `translate` property, so its pressed movement animates as designed.
- Neutralized hover and active translation when `prefers-reduced-motion` is
  enabled, keeping pressed cards spatially still for reduced-motion users.

### Upgrade note

- No API changes are required. Consumers using `InteractionPressed` should
  update their Goshtoso stylesheet and dependency pin together.

## [v0.1.6] - 2026-08-02

### Expressive project cards and directional drawers

- Added `card.Config.Media` and `MediaClass` so consumers can supply arbitrary
  templ media while retaining Card structure, semantics, and content styling.
- Added the opt-in `card.InteractionPressed` treatment for linked or clickable
  cards, including reduced-motion-safe transform and transition behavior.
- Added `drawer.SideTop` and `drawer.SideBottom` with height presets from small
  through full-screen, while preserving existing left/right defaults.
- Added component demos, focused rendering tests, generated CSS, and updated
  consumer-agent references for all new configuration choices.

### Upgrade note

- Existing Card and Drawer configurations remain source compatible. Consumers
  opt into custom media, pressed interaction, or vertical drawer directions.

## [v0.1.5] - 2026-08-02

### Inline code

- Added `components/inlinecode`, a semantic, theme-aware primitive for short
  code fragments inside prose and documentation.
- Added consumer hooks through `WithRootClass` and `WithRootAttrs`, stable
  component identity, generated skill reference, usage guidance, and tests.
- Added `codeblock.DensityCompact` for short install and command snippets that
  need tighter header and code-body spacing without consumer CSS overrides.
- Preserved standalone site deployability with a version-aware catalog bridge;
  the public demo page follows after the site module pins this release.

## [v0.1.4] - 2026-08-02

### Muamba runtime acquisition

- Replaced the private vendoring downloader and compatibility JSON views with
  Muamba v0.0.2 SHA-384 locks plus a Goshtoso-owned metadata overlay.
- Added `assets.MuambaResources`, `assets.MuambaHash`, and
  `assets.RuntimeHash` for typed acquisition inspection and cache busting while
  preserving the original nine-field `RuntimeAsset` layout.
- Upgraded standalone Tailwind CSS to v4.3.3 with target-specific Muamba locks
  and retained its MIT license alongside runtime licenses and provenance.
- Kept runtime URLs, versions, ordering, enablement, SRI, attributions, and
  CDN-first/local-fallback behavior compatible.

## [v0.1.3] - 2026-08-02

### Canonical embedded runtime manifest

- Made the legacy JSON runtime inventory the ordered source of truth for
  embedded JavaScript pins, CDN URLs, SRI, local paths, loader defaults,
  attribution data, package provenance, and retained license notices.
- Added `head.WithRuntimeManifest` for typed ownership of dependency URLs,
  integrity, enablement, minimal-mode membership, and safe execution order.
  Existing per-dependency options remain supported and apply after the custom
  manifest snapshot.
- Added generated, caller-owned `assets.DefaultRuntimeMetadata()` for runtime
  identity and licensing. `assets.RuntimeAsset` remains the supported loading
  and override contract, with its original nine-field layout preserved for
  source compatibility, including positional literals.
- Added deterministic transactional generation/downloads, duplicate-module
  rejection, exact package-version provenance checks, and remote CDN/license
  hash verification. Configuration freedom does not imply arbitrary-version
  compatibility; the manifest pins remain the tested combination.
- Made the demo site select and order local runtime assets from the Goshtoso
  module linked into its binary, with explicit site-only enablement and
  v0.1.0-compatible fallbacks for optional roles.

### Upgrade note

- No migration is required for existing `head.Dependencies` or
  `head.DependenciesMinimal` consumers. Default full, minimal, CDN-first, and
  local-only rendering remain compatible. The manifest pins are the tested
  runtime combination; overriding versions configures loading but does not
  guarantee compatibility with arbitrary combinations.

### Release verification

- Updated Playwright Go to v0.6100.0 and its current
  `github.com/mxschmitt/playwright-go` module path after the retired v1.57.0
  driver archive made clean release-runner installation fail.

## [v0.1.2] - 2026-07-30

### Automated Arai Hû fallback assets

- Added a transactional updater for the bundled Arai Hû theme, mark, wordmark,
  favicon, and release manifest.
- Added authenticated release-dispatch enrollment so new Assets releases can
  propose verified fallback updates without personal access tokens.
- Preserved local bundled files as the server-rendered and no-JavaScript
  fallback while the optional presentation channel manages live branding.
- Documented archive-extraction and crash-durability hardening as follow-up
  technical debt.

## [v0.1.0] - 2026-07-29

### Accessible sprite icons and typed catalog

- Added `components/icon`, a brand-neutral accessible SVG sprite component with
  safe same-origin external references, inline-document mode, fixed sizes, and
  explicit labelled versus decorative rendering.
- Bundled the immutable 67-symbol Heroicons v2.2.0 UI sprite, MIT notice,
  typed `heroicons.Icon...` constants, enumerable glyph metadata, and the
  default same-origin `heroicons.SpriteURL` of `/assets/icons/heroicons.svg`.
- Added `iconcatalog`, a schema-v1 catalog generator for project-local typed
  bindings. It validates catalog structure, selected SVG sprite assets,
  monochrome/tintable color behavior, duplicate symbols, and Go identifier
  collisions before generating formatted source.
- Added the responsive icon showcase, configuration modal, copyable Go example,
  asset serving checks, generated-file drift checks, and real-browser coverage
  for every bundled symbol.

### Release-candidate compatibility evidence

- Prepared against Arai Hû Assets P1 source `246cb28`, integrated release
  candidate `80d43a3`; catalog schema is `1`.
- Recorded immutable upstream Arai Hû Assets `dist/catalog.json`: 302 records,
  schema `1`, SHA-256
  `d83be964fa411e87c61b49f0a0b6a2a1465f33ad43bea7cd93b2e434b59266af`.
- Recorded exact local 67-record Heroicons generator subset: namespace `ui`,
  product `heroicons`, and only objects from that immutable upstream catalog;
  SHA-256
  `0a420ad65e2fe7db3e2cc5dbb6c87167fcd6e85f64a3ebc409e2a58c9bd111ef`.
- Recorded immutable UI sprite SHA-256
  `75e282de7a19efba9cf0285b44af0641c1527361f921b7d7f8020efc1f1f0fb7`.
- Generated bundled bindings from that local subset with
  `go run ./cmd/iconcatalog -catalog internal/iconcatalog/testdata/heroicons-catalog.json -namespace ui -product heroicons -sprite-url /assets/icons/heroicons.svg -package heroicons -const-prefix Icon -out components/icon/heroicons/names_gen.go`.
- Release evidence covers approved Goshtoso functional head `ab05821`; tagging
  and downstream dependency pins remain deliberately deferred.

## [v0.0.13] - 2026-07-26

### Resilient dependency loading

- Refactored `head.Dependencies` and `head.DependenciesMinimal` to accept typed
  functional options while preserving zero-argument and zero-value use.
- Made exact-version unpkg URLs the default third-party sources, with ordered
  automatic fallback to the matching embedded assets when a browser cannot
  download a primary resource.
- Added generated SHA-384 Subresource Integrity for CDN and local runtime bytes,
  CSP nonce propagation, a public readiness promise, and fallback/ready/error
  browser events.
- Added Alpine Mask to the full runtime set so public components that emit
  `x-mask` work with the default head helper.
- Added `WithLocalRuntime` for offline PWAs, desktop/mobile WebViews, air-gapped
  deployments, and explicit no-network policies. Per-dependency URL, integrity,
  omission, fallback, stylesheet, loader, and combobox controls remain
  available for application-owned infrastructure.

### Documentation and verification

- Updated the consumer guide, README, component demo, installable agent skill,
  and generated component reference with the dependency modes and migration
  guidance.
- Added a durable head dependency audit and a real-browser fixture that forces
  every primary request to fail, then verifies Alpine Collapse, Focus, Mask,
  HTMX, and combobox behavior through the embedded fallbacks.

### Upgrade note

The default now makes version-pinned CDN requests before using local fallback.
Applications that must make no external runtime request should pass
`head.WithLocalRuntime()`. Custom runtime bytes should supply matching CDN and
local URLs plus `head.WithDependencyIntegrity`; an empty integrity string
explicitly disables SRI for that dependency.

## [v0.0.12] - 2026-07-25

### Breaking component API changes

This is an intentionally **Breaking** alpha release. The exact migration base
is `v0.0.11` (`10b4dcbf3da3c1dd534d8d2baa949d043b9d0f1f`).

Read the complete [component API migration guide](docs/MIGRATING_COMPONENT_API.md)
before upgrading.

#### Source-breaking

- Added the root `components.Component` / `Kind` identity contract and a stable
  74-entry `AllKinds()` registry. Sixty-seven same-name public constructors now
  return exported concrete instance types instead of `templ.Component`.
  Seven new or renamed split constructors complete the 74-constructor
  inventory.
- Replaced ambiguous component `Variant` and `Style` APIs with package-owned
  dimensions such as `Tone`, `Appearance`, and `Mode`. There is no universal
  `Variant` API and there are no compatibility aliases.
- Split primitives whose semantics or interaction contracts differ:
  `Banner` / `CookieBanner`, `Carousel` / `CardCarousel`, `Modal` /
  `AlertDialog`, `Rating` / `RatingDisplay`, and `Toast` / `MessageToast`,
  including their OOB toast forms.
- Replaced the exported Button, Link, Kbd, and Tooltip config constructors with
  required core arguments plus typed functional options.
- Removed or privatized accidental render fragments, mutable defaults,
  CSS-class assemblers, resolved-ID/default helpers, and render-only
  predicates. Notable removals include
  `accordion.AccordionItemData`, Card's inert price/rating API and
  `StarRating`, Combobox's six public fragments and five inert option
  presentation fields, Table's duplicate action/status helpers and initial
  head/body/pagination fragments, and `toast.Container`.

#### Behavior and effective defaults

- Carousel overlays are inferred from slide content; card carousel behavior is
  a separate primitive.
- Alert dialogs now own `role="alertdialog"`, semantic Tone, and their
  single-action contract. Read-only rating output now has its own non-form
  primitive and accessible-label behavior.
- Toast events distinguish semantic and message kinds; message actions render
  only when configured. Custom Tooltip triggers preserve consumer state and
  wire accessibility to the actual focus target. Search navigation targets are
  revalidated at the client-side sink.
- Constructor defaults are explicit for the four functional-option APIs.
  Several default Appearance/Mode constants now use the empty string while
  preserving their effective rendered treatment; consumers should compare
  typed constants rather than raw strings.

### Documentation and verification

- Published the consumer component model across source docs, the demo site, and
  the generated `using-goshtoso` reference.
- Replaced flat hand-written API tables with source-checked structured
  references covering 42 component pages, 74 Kinds, every supported public
  constructor/configuration type, and effective rendered defaults.
- Added registry-driven direct-load and HTMX-navigation smoke coverage for the
  complete component catalog plus a representative light/dark Goshtoso/Minimal
  theme matrix.

[v0.2.2]: https://github.com/araihu/goshtoso/compare/v0.2.1...v0.2.2
[v0.2.1]: https://github.com/araihu/goshtoso/compare/v0.2.0...v0.2.1
[v0.2.0]: https://github.com/araihu/goshtoso/compare/v0.1.16...v0.2.0
[v0.1.9]: https://github.com/araihu/goshtoso/compare/v0.1.8...v0.1.9
[v0.1.3]: https://github.com/araihu/goshtoso/compare/v0.1.2...v0.1.3
[v0.1.2]: https://github.com/araihu/goshtoso/compare/v0.1.1...v0.1.2
[v0.1.1]: https://github.com/araihu/goshtoso/compare/v0.1.0...v0.1.1
[v0.1.0]: https://github.com/araihu/goshtoso/compare/v0.0.13...v0.1.0
[v0.0.13]: https://github.com/araihu/goshtoso/compare/v0.0.12...v0.0.13
[v0.0.12]: https://github.com/araihu/goshtoso/compare/v0.0.11...v0.0.12
