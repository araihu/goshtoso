# Media viewport and controls

Use [the demo](../site/internal/pages/demo/componentpages/mediaviewport/mediaviewport.templ)
at `/components/media-viewport` to try an inline picture, a dialog with local
touch gestures and an SVG diagram. Each viewport owns one image and its
position. The host owns selection, loading policy, captions, dialog focus,
scroll locking and dismissal.

For a complete dialog and keyed navigation, see the [media viewer and gallery](MEDIA_VIEWER.md).

## Using templ

Import `github.com/araihu/goshtoso/components/mediaviewport` and serve
[Goshtoso assets](USAGE.md) at `/assets/`. Include the two optional resources
once when a page first needs them. The default JavaScript bundle omits this
runtime.

```templ
templ Picture() {
    <link rel="stylesheet" href={ mediaviewport.StylesURL }/>
    <script defer src={ mediaviewport.ScriptURL }></script>
    @mediaviewport.MediaViewport(mediaviewport.Config{
        ID: "map", Src: "/images/map.webp", Alt: "Trail from the lake to the summit",
    })
    @mediaviewport.MediaControls(mediaviewport.ControlsConfig{Target: "map"})
}
```

Use a unique ID per viewport. Set `Content` to render a single direct
`<img>` or trusted `<svg viewBox="…">` instead of `Src`. Supply alt text or an
accessible SVG name. Render and sanitize diagrams in the host. An image uses
its natural CSS dimensions and an SVG uses its viewBox width and height.
Set `--gs-media-height` on the viewport to override `min(60dvh, 35rem)`.
For example, use `100%` inside a dialog region with a definite height.

`MediaControls` can be placed separately in the same document. Use
`HideZoom`, `HideFit` and `HidePan` to omit groups and `Actions` to append
host controls. Leave the direction buttons available or provide an alternative
to dragging. Both components read `expressions.Set.MediaViewport` from the
render context and accept local overrides through `WithExpressions`.

```go
controls := mediaviewport.MediaControls(mediaviewport.ControlsConfig{
    Target: "map", Actions: downloadLink,
}).WithExpressions(expressions.MediaViewport{
    FitLabel: "Ajustar", ZoomInAriaLabel: "Ampliar",
})
```

## Standalone HTML

The same two assets register light DOM custom elements. They work without
Go, Alpine, HTMX or Markdown. Load the script with `defer` so the markup is
available when the elements upgrade. With JavaScript disabled the original
content remains visible.

```html
<link rel="stylesheet" href="/assets/media-viewport.css">
<script defer src="/assets/js/media-viewport.js"></script>
<gs-media-viewport id="plan" role="group" aria-label="Floor plan" tabindex="0">
  <svg viewBox="0 0 800 400" role="img" aria-label="Two adjoining rooms">
    <path d="M10 10H790V390H10Z M400 10V390" fill="none" stroke="currentColor" stroke-width="5"/>
  </svg>
</gs-media-viewport>
<gs-media-controls for="plan" role="group" aria-label="Plan controls">
  <button type="button" aria-controls="plan" data-media-action="out" disabled>Zoom out</button>
  <output data-media-scale aria-label="Zoom" aria-live="off"></output>
  <button type="button" aria-controls="plan" data-media-action="in" disabled>Zoom in</button>
  <button type="button" aria-controls="plan" data-media-action="fit" disabled>Fit</button>
</gs-media-controls>
```

Supported button actions are `out`, `in`, `fit`, `width`, `height`, `actual`,
`left`, `up`, `down` and `right`. Controls update their percentage, disabled
states and pressed fit mode automatically. You can also omit the entire
controls element and bind your own interface to the viewport.

## Browser API

Use `await customElements.whenDefined("gs-media-viewport")` before calling
methods from a separate script. Read `ready` before using geometry. Listen
for the bubbling `gs-media-change` event on the viewport and read
`event.target.ready`, `mode`, `scale`, `maxScale` and native scroll offsets.
The event can fire several times during a gesture or a layout change.

| Method | Behavior |
| --- | --- |
| `fit()` | Center the entire image, capped at natural size. This is `100%` and the initial mode. |
| `fitWidth(point?)`, `fitHeight(point?)` | Fill one axis. Anchor the other axis at client coordinates `{x, y}` or keep its reading position where possible. |
| `actualSize()` | Render one CSS pixel per intrinsic unit, even for very long images. |
| `zoom(scale, point?)` | Set an absolute multiple of fit, anchored at client coordinates `{x, y}` or the viewport center. The minimum is 0.25. The maximum permits at least 8×, both axis fits and actual size. |
| `resize()` | Measure again after a host layout change. Image load, direct child replacement and viewport resize are observed automatically. |
| `await replaceSource(node, options?)` | Commit a prepared image or SVG. Returns a boolean indicating whether the replacement won. |
| `cancelInteraction()` | Release active pointers and invalidate a pending source replacement without changing zoom. |
| `dispose()` | Release observers, listeners, pointer capture and pending work. Removing either element disposes it automatically. Reinserting it reconnects it once. |

The modes are `fit`, `width`, `height`, `actual` and `zoom`. A hidden viewport
waits for visible dimensions. Resizing recomputes the chosen mode and keeps
the normalized image point at the center, bounded by the nearest edge.

```js
const view = document.getElementById("map");
const full = new Image();
full.alt = view.firstElementChild.alt;
full.src = "/images/map-full.webp";
const applied = await view.replaceSource(full, {preserveView: true});
```

Use `preserveView: true` for the same picture at higher resolution or a
redrawn diagram with the same layout. A different selection starts fitted
by default. Pass a new node with its accessible description. The old node
remains visible during image decoding. A failed decode, invalid dimensions,
a newer request or disposal makes the pending call return `false`. Hosts
remain responsible for revoking object URLs and managing any fetches.

## Input and host boundaries

- Focus the viewport for `+`, `−`, `0` or `Home` and the arrow keys. Browser
  keyboard zoom shortcuts remain available. Ctrl+wheel zooms around the
  pointer. Ordinary wheel scrolling stays native.
- Drag overflowing content with the primary or middle mouse button.
  Inline touch retains native scrolling and page zoom.
- Set `Expanded: true` or the boolean `expanded` attribute only on a dedicated
  gesture surface. A pinch zooms around its moving midpoint. Lifting one
  finger hands off to pan. Cancellation and capture loss clear the affected
  pointer. The surrounding document retains its own touch policy.
- The viewport leaves dialog behavior, fullscreen and gallery navigation to
  the host. The print stylesheet hides controls and fits the source.

The gesture handling is adapted from
[Margo's shared viewer](https://github.com/araihu/margo/blob/cad2306/assets/media-viewer.js).
Its MIT notice is included in the source and distributed script.
