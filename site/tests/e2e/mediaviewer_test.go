//go:build e2e && (full || mediaviewer)

package e2e

import (
	"testing"

	"github.com/araihu/goshtoso/assets"
	"github.com/mxschmitt/playwright-go"
	"github.com/stretchr/testify/require"
)

func viewerPage(t *testing.T, opts ...playwright.BrowserNewPageOptions) playwright.Page {
	t.Helper()
	page := newPage(t, sharedBrowser, opts...)
	failures := watchPageFailures(page)
	t.Cleanup(func() { failures.RequireEmpty(t) })
	_, err := page.Goto(baseURL + "/components/media-viewer")
	require.NoError(t, err)
	viewerWait(t, page, `document.querySelector("#colors-viewport")?.ready && customElements.get("gs-viewer-examples") !== undefined`)
	prompt := page.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Use without storage"})
	if visible, err := prompt.IsVisible(); err == nil && visible {
		require.NoError(t, prompt.Click())
	}
	return page
}

func viewerWait(t *testing.T, page playwright.Page, condition string) {
	t.Helper()
	_, err := page.WaitForFunction("() => "+condition, nil)
	require.NoError(t, err, condition)
}

func TestMediaViewerKeyboardAndOwnership(t *testing.T) {
	page := viewerPage(t)
	gallery := page.Locator("#colors")
	expand := gallery.Locator("[data-viewer-action=expand]")
	view := gallery.Locator("gs-media-viewport")
	for _, theme := range []string{"goshtoso", "minimal"} {
		for _, dark := range []bool{false, true} {
			setThemeMode(t, page, theme, dark)
			require.NoError(t, expand.Press("Enter"))
			viewerWait(t, page, `colors.expanded && document.activeElement === colors.viewport`)
			require.NoError(t, page.Keyboard().Press("ArrowRight"))
			viewerWait(t, page, `colors.selectedKey === "orchid" && colors.viewport.ready`)
			require.NoError(t, page.Keyboard().Press("+"))
			require.NoError(t, page.Keyboard().Press("ArrowLeft"))
			viewerWait(t, page, `colors.selectedKey === "orchid" && colors.viewport.scale === 1.25`)
			require.NoError(t, page.Keyboard().Press("Home"))
			require.NoError(t, page.Keyboard().Press("ArrowLeft"))
			viewerWait(t, page, `colors.selectedKey === "amber" && colors.viewport.ready`)
			next := gallery.Locator("[data-viewer-action=next]")
			require.NoError(t, next.Press("Enter"))
			require.NoError(t, next.Press("Enter"))
			viewerWait(t, page, `colors.selectedKey === "orchid" && document.activeElement.dataset.viewerAction === "next"`)
			require.NoError(t, view.Press("ArrowLeft"))
			viewerWait(t, page, `colors.selectedKey === "amber" && colors.viewport.ready`)
			require.NoError(t, gallery.Locator("[data-viewer-action=tools]").Click())
			require.NoError(t, page.Keyboard().Press("Escape"))
			viewerWait(t, page, `colors.expanded && colors.querySelector("[data-viewer-tools]").hidden`)
			require.NoError(t, page.Keyboard().Press("Escape"))
			viewerWait(t, page, `!colors.expanded && document.activeElement.dataset.viewerAction === "expand"`)
		}
	}
	require.NoError(t, page.Locator("#open-route").Click())
	viewerWait(t, page, `route.viewport.ready && route.querySelectorAll("dialog").length === 0`)
	require.NoError(t, page.Locator("#route-viewport").Dblclick())
	viewerWait(t, page, `route.viewport.scale === 2.5`)
	require.NoError(t, page.Locator("#route [data-viewer-action=close]").Click())
	viewerWait(t, page, `!document.querySelector("#route-dialog").open && document.activeElement.id === "open-route"`)
}

func TestMediaGalleryPaging(t *testing.T) {
	page := viewerPage(t)
	g := page.Locator("#collection")
	require.NoError(t, g.Locator("[data-viewer-action=expand]").Click())
	viewerWait(t, page, `collection.viewport.ready && !collection.querySelector("[data-viewer-key] img")`)
	require.NoError(t, g.Locator("[data-viewer-action=next]").Click())
	viewerWait(t, page, `!collection.action("retry").hidden && collection.selectedKey === "watch"`)
	require.NoError(t, g.Locator("[data-viewer-action=retry]").Click())
	viewerWait(t, page, `collection.selectedKey === "headset" && collection.viewport.ready`)
	require.NoError(t, g.Locator("[data-viewer-action=previous]").Click())
	require.NoError(t, g.Locator("[data-viewer-action=previous]").Click())
	viewerWait(t, page, `collection.selectedKey === "laptop" && collection.querySelector("[data-viewer-position]").textContent === "1 / 3"`)
	_, err := page.Evaluate(`async () => {
    const g = document.querySelector("#collection");
    const first = g.selectedItem;
    const view = g.viewport;
    await view.firstElementChild.decode();
    view.zoom(3);
    const original = view.firstElementChild;
    const prior = {...first, key: "prior", thumbnail: ""};
    g.setItems([prior, first]);
    if (view.firstElementChild !== original || view.scale !== 3 || g.selectedKey !== "laptop") throw Error("prepend");
    const change = new Promise((resolve,reject) => {
        const timeout = setTimeout(() => reject(Error("source replacement timeout")), 3000);
        const observer = new MutationObserver(() => { clearTimeout(timeout); observer.disconnect(); resolve(); });
        observer.observe(view, {childList:true});
    });
    const item = {...first, src:first.src+"?higher"};
    g.setItems([prior,item]);
    await change;
    await new Promise(resolve=>requestAnimationFrame(resolve));
    if (view.scale !== 3 || !view.firstElementChild.src.endsWith("?higher")) throw Error("upgrade");
    let pending;
    g.addEventListener("gs-media-request",event=>{
      event.stopPropagation();
      pending = event.detail;
      event.detail.respondWith(new Promise(resolve=>window.finishPage = resolve));
    },{once:true});
    g.setItems([item],{hasNext:true});
    g.next();
    g.dismiss();
    if (!pending.signal.aborted) throw Error("request not aborted");
    window.finishPage({items:[prior]});
    await Promise.resolve();
    if (g.selectedKey !== first.key || g.expanded || g.querySelectorAll("[data-viewer-key]").length !== 1) throw Error("late page");
    g.open();
    let dismissed;
    g.addEventListener("gs-media-dismiss", e => dismissed = e.detail, {once:true});
    g.setItems([prior]);
    if (dismissed?.reason !== "removed" || dismissed.key !== first.key) throw Error("dismissal identity");
    if (g.expanded || g.selectedKey || view.firstElementChild) throw Error("removed selection");
 }`)
	require.NoError(t, err)
}

func TestMediaViewerStandalone(t *testing.T) {
	page := newPage(t, sharedBrowser)
	failures := watchPageFailures(page)
	asset := func(name string) string {
		data, err := assets.ReadFile(name)
		require.NoError(t, err)
		return string(data)
	}
	html, err := page.Goto(baseURL + "/components/media-viewer")
	require.NoError(t, err)
	require.True(t, html.Ok())
	viewer, err := page.Locator("#coast").Evaluate("el=>el.outerHTML", nil)
	require.NoError(t, err)
	standalone := newPage(t, sharedBrowser)
	errors := watchPageFailures(standalone)
	require.NoError(t, standalone.SetContent(`<base href="`+baseURL+`/"><link rel="stylesheet" href="/assets/media-viewer.css">`+viewer.(string)))
	_, err = standalone.AddScriptTag(playwright.PageAddScriptTagOptions{Content: new(asset("js/media-viewer.js"))})
	require.NoError(t, err)
	viewerWait(t, standalone, `coast.viewport.ready && !window.Alpine && !window.htmx`)
	_, err = standalone.Evaluate(`() => {
    const g = document.querySelector("#coast");
    g.viewport.zoom(2);
    const opener = document.createElement("button");
    opener.id = "opener";
    document.body.append(opener);
    g.open(opener);
    opener.replaceWith(opener.cloneNode(true));
    const stage=g.querySelector("[data-viewer-stage]");
    stage.requestFullscreen=()=>{ window.requested = true; return Promise.reject(new Error("unsupported")); };
    g.action("fullscreen").click();
 }`)
	require.NoError(t, err)
	viewerWait(t, standalone, `window.requested && coast.expanded && !document.fullscreenElement && coast.viewport.scale===1`)
	require.NoError(t, standalone.Keyboard().Press("Escape"))
	viewerWait(t, standalone, `!coast.expanded && document.activeElement.id==="opener" && coast.viewport.scale===2`)
	_, err = standalone.Evaluate(`() => {
    const g = document.querySelector("#coast");
    for(let i=0;i<3;i++){
      g.open();
      g.remove();
      document.body.append(g);
      if (g.expanded || document.querySelector("dialog[open]")) throw Error("leaked dialog");
    }
    g.open();
    g.querySelector("[data-media-action=in]").click();
    if(g.viewport.scale!==1.25) throw Error("duplicate mount");
 }`)
	require.NoError(t, err)
	failures.RequireEmpty(t)
	errors.RequireEmpty(t)
}

func TestMediaViewerTouch(t *testing.T) {
	page := viewerPage(t, playwright.BrowserNewPageOptions{
		Viewport: &playwright.Size{Width: 390, Height: 844}, IsMobile: new(true), HasTouch: new(true),
		ReducedMotion: playwright.ReducedMotionReduce,
	})
	require.NoError(t, page.Locator("#colors [data-viewer-action=expand]").Tap())
	viewerWait(t, page, `colors.expanded && colors.viewport.ready && getComputedStyle(colors.querySelector("dialog")).animationName==="none"`)
	cdp, err := page.Context().NewCDPSession(page)
	require.NoError(t, err)
	finger := func(id, x, y int) map[string]any { return map[string]any{"id": id, "x": x, "y": y} }
	touch := func(kind string, points ...map[string]any) {
		t.Helper()
		if points == nil {
			points = []map[string]any{}
		}
		_, err := cdp.Send("Input.dispatchTouchEvent", map[string]any{"type": kind, "touchPoints": points})
		require.NoError(t, err)
	}
	swipe := func(x, y int, end string) {
		t.Helper()
		touch("touchStart", finger(1, 190, 410))
		touch("touchMove", finger(1, 190+x/2, 410+y/2))
		touch("touchMove", finger(1, 190+x, 410+y))
		touch(end)
	}
	tap := func() {
		touch("touchStart", finger(1, 190, 410))
		touch("touchEnd")
	}
	geometry := func() *playwright.Rect {
		t.Helper()
		box, err := page.Locator("#colors-viewport img").BoundingBox()
		require.NoError(t, err)
		return box
	}
	start := geometry()
	tap()
	viewerWait(t, page, `colors.hasAttribute("data-immersive")`)
	require.Equal(t, start, geometry())
	require.NoError(t, page.Keyboard().Press("Tab"))
	viewerWait(t, page, `!colors.hasAttribute("data-immersive") && colors.querySelector("dialog").contains(document.activeElement)`)
	tap()
	tap()
	viewerWait(t, page, `colors.viewport.scale === 2.5 && !colors.hasAttribute("data-immersive")`)
	swipe(-130, 0, "touchEnd")
	swipe(0, 225, "touchEnd")
	viewerWait(t, page, `colors.expanded && colors.selectedKey==="amber" && colors.viewport.scale===2.5`)
	tap()
	tap()
	viewerWait(t, page, `colors.viewport.scale===1`)
	swipe(-155, 0, "touchCancel")
	swipe(0, 56, "touchEnd")
	swipe(-140, 140, "touchEnd")
	viewerWait(t, page, `colors.expanded && colors.selectedKey==="amber"`)
	// A second finger cancels a pending swipe, even when the pinch ends at fit.
	touch("touchStart", finger(1, 290, 400))
	touch("touchMove", finger(1, 180, 400))
	touch("touchStart", finger(1, 180, 400), finger(2, 290, 400))
	touch("touchEnd", finger(2, 290, 400))
	touch("touchMove", finger(1, 65, 400))
	touch("touchEnd")
	viewerWait(t, page, `colors.selectedKey==="amber" && colors.viewport.scale===1`)
	swipe(-120, 0, "touchEnd")
	viewerWait(t, page, `colors.selectedKey==="orchid" && colors.viewport.ready`)
	require.InDelta(t, 390, geometry().Width, 1)
	swipe(120, 0, "touchEnd")
	viewerWait(t, page, `colors.selectedKey==="amber" && colors.viewport.ready`)
	swipe(0, 240, "touchEnd")
	viewerWait(t, page, `!colors.expanded && visualViewport.scale===1`)
}

func TestMediaViewerZoomTargets(t *testing.T) {
	page := viewerPage(t)
	_, err := page.Evaluate(`()=>document.getElementById("coast").open()`)
	require.NoError(t, err)
	viewerWait(t, page, `coast.expanded && coast.viewport.ready`)
	for _, test := range []struct {
		width, height int
		mode          string
	}{
		{900, 6000, "width"}, {6000, 900, "height"}, {80, 64, "zoom"},
	} {
		_, err := page.Evaluate(`async ([w,h])=>{
     const image = new Image();
     image.alt = "Test";
     image.src = "data:image/svg+xml," + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" width="'+w+'" height="'+h+'"/>');
     if(!await coast.viewport.replaceSource(image)) throw Error("source");
     if(image.width>w || image.height>h) throw Error("enlarged on entry");
  }`, []int{test.width, test.height})
		require.NoError(t, err)
		img := page.Locator("#coast-viewport img")
		before, err := img.BoundingBox()
		require.NoError(t, err)
		x, y := before.X+before.Width*.6, before.Y+before.Height*.6
		require.NoError(t, page.Mouse().Dblclick(x, y))
		viewerWait(t, page, `coast.viewport.mode==="`+test.mode+`" && coast.viewport.scale>1`)
		after, err := img.BoundingBox()
		require.NoError(t, err)
		if test.mode == "width" {
			require.InDelta(t, .6, (y-after.Y)/after.Height, .01)
		}
		if test.mode == "height" {
			require.InDelta(t, .6, (x-after.X)/after.Width, .01)
		}
		require.NoError(t, page.Mouse().Dblclick(x, y))
		viewerWait(t, page, `coast.viewport.mode==="fit" && coast.viewport.scale===1`)
	}
}

func TestMediaViewerFullscreenAndResize(t *testing.T) {
	page := viewerPage(t)
	gallery := page.Locator("#colors")
	require.NoError(t, page.SetViewportSize(320, 568))
	viewerWait(t, page, `Array.from(colors.querySelectorAll("[data-viewer-toolbar] button")).every(b=>{
    const rect=b.getBoundingClientRect(), parent=colors.getBoundingClientRect();
    return rect.width>=44 && rect.height>=44 && rect.left>=parent.left && rect.right<=parent.right;
 })`)
	require.NoError(t, gallery.Locator("[data-viewer-action=expand]").Click())
	viewerWait(t, page, `getComputedStyle(document.body).overflow==="hidden" && colors.viewport.ready`)
	require.NoError(t, page.SetViewportSize(844, 390))
	viewerWait(t, page, `colors.viewport.clientHeight === 390 && colors.viewport.clientWidth === 844`)
	require.NoError(t, gallery.Locator("[data-viewer-action=fullscreen]").Click())
	viewerWait(t, page, `document.fullscreenElement === colors.querySelector("[data-viewer-stage]")`)
	require.NoError(t, gallery.Locator("[data-viewer-action=close]").Click())
	viewerWait(t, page, `!document.fullscreenElement && colors.expanded`)
	require.NoError(t, gallery.Locator("[data-viewer-action=close]").Click())
	viewerWait(t, page, `!colors.expanded && !document.querySelector("dialog[open]")`)
}

func TestMediaGallerySelectionRace(t *testing.T) {
	page := viewerPage(t)
	_, err := page.Evaluate(`async()=>{
    const gallery = document.querySelector("#colors");
    const first = gallery.selectedItem;
    const other = {...first, key:"second", alt:"Other", caption:"Other image"};
    const events = [];
    gallery.addEventListener("gs-media-select", e => events.push(e.detail.key));
    gallery.open();
    const decode = HTMLImageElement.prototype.decode;
    let complete;
    try {
      HTMLImageElement.prototype.decode = function() {
        return new Promise(resolve => complete = resolve);
      };
      gallery.setItems([{...first,src:first.src+"?late"},other]);
      gallery.select(other.key);
      complete();
      await Promise.resolve();
      await Promise.resolve();
      if(gallery.selectedKey!=="second" || events.join()!=="second" ||
          gallery.viewport.firstElementChild.alt!=="Other" ||
          gallery.querySelector("[data-viewer-caption]").textContent!=="Other image") throw Error("selection race");
      if(gallery.select("unknown")) throw Error("unknown key");
      if (!gallery.querySelector('[data-viewer-key="second"]').matches('[aria-current="true"]')) throw Error("active thumbnail");
    } finally {
      HTMLImageElement.prototype.decode = decode;
    }
 }`)
	require.NoError(t, err)
}
