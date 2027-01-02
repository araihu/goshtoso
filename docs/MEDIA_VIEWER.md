# Media viewer and gallery

The [demo page](../site/internal/pages/demo/componentpages/mediaviewer/mediaviewer.templ)
at `/components/media-viewer` includes a gallery, a single photo, a paged
collection with retry and a route diagram in an application-owned dialog.
Use the [media viewport](MEDIA_VIEWPORT.md) directly for a custom presentation.

## Start with one image

Import `github.com/araihu/goshtoso/components/mediaviewer`. Serve the library's
`assets.Handler()` at `/assets/`. Load the two optional files once per document.
The viewer script includes the viewport runtime. Its stylesheet imports
`media-viewport.css` from the same directory. A standalone HTML exporter can
render the component and ship these three files together. The runtime uses
native custom elements and works without Alpine, HTMX or Markdown.

```templ
templ Photo() {
    <link rel="stylesheet" href={ mediaviewer.StylesURL }/>
    <script defer src={ mediaviewer.ScriptURL }></script>
    @mediaviewer.MediaViewer(mediaviewer.Config{
        ID: "harbor", Src: "/harbor.webp", Alt: "Fishing boats at dawn",
        Caption: "First light",
    })
}
```

Choose a unique `ID`. Reserve the suffix `-viewport` for the child viewport.
Pass `Content` for an existing image or trusted, host-rendered SVG with a
viewBox and an accessible name. The host owns sanitization and any diagram
renderer. The initial content is present in the HTML before scripts run.

### Choose one dialog owner

- By default the expansion button opens a native modal dialog. The viewer
  moves the existing content, starts at fit and keeps its inline space.
  On close it returns the same selection to the page, restores the previous
  inline view when the key is unchanged and focuses the opener. An opener
  replaced during a swap can be found again by ID.
- `InlineOnly: true` omits the dialog and expansion controls.
- `HostDialog: true` takes precedence. Supply a definite height and place
  the component inside the existing dialog. The host owns opening, closing,
  focus and scroll locking. Handle `gs-media-dismiss` once on the viewer.
  Call `reset()` when hiding an application surface without a native close
  event to cancel gestures and pending work.

```js
const route = document.getElementById("route");
route.addEventListener("gs-media-dismiss", () => route.closest("dialog").close());
```

The fullscreen button requests fullscreen on the content container when
available. A rejected request leaves the expanded view usable. The viewer
uses the visible viewport and safe-area insets for its own dialog. A
fullscreen exit keeps the dialog open. Escape closes the fit and pan
controls before closing the viewer.

## Supply a gallery

```templ
templ Album() {
    @mediaviewer.MediaGallery(mediaviewer.GalleryConfig{
        Viewer: mediaviewer.Config{ID: "trip", AriaLabel: "Coastal walk"},
        SelectedKey: "pier", HasPrevious: true, HasNext: true,
        Items: []mediaviewer.Item{
            {Key: "beach", Src: "/beach.jpg", Thumbnail: "/beach-small.jpg", Alt: "Empty beach"},
            {Key: "pier", Src: "/pier.jpg", Alt: "Wooden pier", Caption: "Sunset"},
        },
    })
}
```

The host chooses the order and supplies nonempty unique keys and sources.
Omitting `SelectedKey` selects the first item. The renderer rejects an empty
initial list or an unknown selection. Only the selected display image is
mounted. Supply separate thumbnail URLs when available. Missing or failed
thumbnails keep a numbered button. The counter appears when both ends are
known. The gallery never wraps.

### Page in either direction

The boundary event fires when a navigation command reaches an open end.
Call `respondWith` synchronously with an object or promise. Return a page
of new items in display order and the continuation flag for that side.
An example application could use the following adapter.

```js
const trip = document.getElementById("trip");
trip.addEventListener("gs-media-request", ({detail}) => {
  const {direction, key, signal, respondWith} = detail;
  respondWith(loadPage({direction, anchor: key, signal}));
});
// loadPage resolves to {items: [{key, src, alt, thumbnail, caption}], hasMore}.
```

The viewer allows one pending request. Successful navigation selects the
nearest new item. An empty final page marks an end. Rejections, duplicate
keys or an empty page that still promises more show a retry button and keep
the current item. Selecting elsewhere, replacing the list, dismissing or
disconnecting aborts the signal and invalidates late completion. See the
[working fixture](../site/assets/js/src/media-viewer-demo.js).

For a passive update use `setItems` with the complete new window. The
selected key stays put when earlier items arrive. Replacing the source at
the same key preserves zoom and the reading position after decode. Changing
the selection starts at fit. Omitting the current key is an authoritative
removal and requests dismissal. Keep the selected item in partial results
during transient failures. The host owns fetching, object URL lifetimes,
ordering, retention and application actions.

```js
await customElements.whenDefined("gs-media-viewer");
trip.setItems([earlier, ...windowItems], {hasPrevious: false, hasNext: true});
trip.select("pier");
```

### Browser interface

The root is a `gs-media-viewer` element in both variants.

| Member | Use |
| --- | --- |
| `open(opener?)`, `dismiss()`, `expanded` | Open the built-in dialog, request dismissal and inspect the expanded mode. |
| `viewport` | Access [zoom, fit, resize and source replacement](MEDIA_VIEWPORT.md#browser-api) directly. |
| `selectedKey`, `selectedItem` | Read the current gallery key and a copy of the current item. |
| `select(key)`, `previous()`, `next()` | Select by key or step once. A boundary can start an asynchronous page request. |
| `setItems(items, options?)` | Replace the ordered gallery window. Omitted boundary flags retain their values. |
| `reset()` | Cancel pending interactions, reveal controls and close the tools panel. |

Listen for these bubbling events on the viewer.

| Event | Payload |
| --- | --- |
| `gs-media-open` | `detail.key` when the built-in dialog opens |
| `gs-media-select` | `detail.key` and `detail.item` after a different gallery selection |
| `gs-media-request` | `detail.direction` (`previous` or `next`), `key`, `signal`, `respondWith` |
| `gs-media-dismiss` | `detail.key` and `detail.reason` on built-in dismissal or a host close request |
| `gs-media-change` | Read `event.target.mode`, `scale`, `ready` and scroll offsets on the viewport |

Use `Config.Actions` for host buttons. Read the current selection when
invoked. Localize viewer names, status and error strings with
`expressions.Set.MediaViewer` or `WithExpressions`. The zoom and pan
buttons inherit `expressions.Set.MediaViewport`. Supply accessible image
descriptions and localized captions with each item.

## Interaction defaults

- Inline touch keeps normal page gestures. In expanded mode a single tap
  toggles the controls without resizing the image. Keyboard focus reveals
  them. The tools button exposes fit modes and four directional buttons.
- Two taps or clicks within 300 ms and 28 CSS pixels zoom around the chosen
  point. Images at least twice as tall as wide fit their width, and panoramas
  at least twice as wide as tall fit their height. Diagrams, other images
  and already fitted axes use 2.5×. Repeat to return to fit.
- A touch locks direction after 10 CSS pixels. The dominant axis must exceed
  the other by a factor of 1.3. Horizontal navigation requires 18% of the
  width, clamped to 56–112 px. Pulling down requires 18% of the height,
  clamped to 84–160 px. Starting within 20 px of a side excludes these
  gestures. A second contact cancels navigation and dismissal until all
  contacts end. A drag begun enlarged stays a pan even at an edge.
- With viewport focus, left and right select adjacent images at fit. When
  enlarged the arrows pan. Use `+`, `-`, Ctrl+wheel, `Home` or `0` for zoom
  and fit. Browser keyboard zoom shortcuts remain available.
- Reduced motion disables transitions and inertial pan. A new interaction
  interrupts momentum.
