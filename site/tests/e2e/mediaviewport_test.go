//go:build e2e && (full || mediaviewport)

package e2e

import (
	"testing"

	"github.com/araihu/goshtoso/assets"
	"github.com/mxschmitt/playwright-go"
	"github.com/stretchr/testify/require"
)

func openMediaDemo(t *testing.T, page playwright.Page) {
	t.Helper()
	_, err := page.Goto(baseURL + "/components/media-viewport")
	require.NoError(t, err)
	_, err = page.WaitForFunction("() => document.querySelector('#painting')?.ready", nil)
	require.NoError(t, err)
	prompt := page.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Use without storage"})
	if visible, err := prompt.IsVisible(); err == nil && visible {
		require.NoError(t, prompt.Click())
	}
}

func TestMediaViewportIndependentControls(t *testing.T) {
	page := newPage(t, sharedBrowser)
	failures := watchPageFailures(page)
	openMediaDemo(t, page)
	painting := page.Locator("#painting")
	controls := page.Locator("gs-media-controls[for=painting]")
	for _, theme := range []string{"goshtoso", "minimal"} {
		for _, dark := range []bool{false, true} {
			setThemeMode(t, page, theme, dark)
			require.NoError(t, controls.Locator("[data-media-action=in]").Click())
			text, err := controls.Locator("output").TextContent()
			require.NoError(t, err)
			require.Equal(t, "125%", text)
			require.NoError(t, painting.Press("0"))
		}
	}
	require.NoError(t, controls.Locator("[data-media-action=actual]").Click())
	_, err := page.WaitForFunction(`() => {
        const image = document.querySelector("#painting img");
        return image.clientWidth === image.naturalWidth && document.querySelector("#process").scale === 1;
    }`, nil)
	require.NoError(t, err)
	left, err := painting.Evaluate("el => el.scrollLeft", nil)
	require.NoError(t, err)
	require.NoError(t, painting.Press("ArrowLeft"))
	_, err = page.WaitForFunction("x => document.querySelector('#painting').scrollLeft === x - 48", left)
	require.NoError(t, err)
	require.NoError(t, controls.Locator("[data-media-action=right]").Click())
	_, err = page.WaitForFunction("x => document.querySelector('#painting').scrollLeft === x", left)
	require.NoError(t, err)
	require.NoError(t, painting.Press("Home"))
	require.NoError(t, painting.Press("+"))
	require.NoError(t, painting.Press("-"))
	require.NoError(t, painting.Hover())
	require.NoError(t, page.Keyboard().Down("Control"))
	require.NoError(t, page.Mouse().Wheel(0, -200))
	require.NoError(t, page.Keyboard().Up("Control"))
	_, err = page.WaitForFunction("() => document.querySelector('#painting').scale > 1.4", nil)
	require.NoError(t, err)
	box, err := painting.BoundingBox()
	require.NoError(t, err)
	require.NoError(t, page.Mouse().Down())
	require.NoError(t, page.Mouse().Move(box.X+box.Width/2-55, box.Y+box.Height/2))
	require.NoError(t, page.Mouse().Up())
	_, err = page.WaitForFunction(`() => {
        const view = document.querySelector("#painting");
        return view.scrollLeft > (view.scrollWidth - view.clientWidth) / 2 + 45;
    }`, nil)
	require.NoError(t, err)
	failures.RequireEmpty(t)
}

func TestMediaViewportStandalone(t *testing.T) {
	page := newPage(t, sharedBrowser)
	failures := watchPageFailures(page)
	css, err := assets.ReadFile("media-viewport.css")
	require.NoError(t, err)
	script, err := assets.ReadFile("js/media-viewport.js")
	require.NoError(t, err)
	require.NoError(t, page.SetContent(`<style>`+string(css)+`</style>
        <gs-media-controls for="figure"><output data-media-scale></output><button data-media-action="in">+</button><output id="custom">Saved</output></gs-media-controls>
        <gs-media-viewport id="delayed"><img alt="Diagram"></gs-media-viewport>
        <div hidden><gs-media-viewport id="figure" style="width:360px;height:500px">
            <svg viewBox="0 0 1080 5400"></svg>
        </gs-media-viewport></div>`))
	_, err = page.AddScriptTag(playwright.PageAddScriptTagOptions{Content: new(string(script))})
	require.NoError(t, err)
	_, err = page.Evaluate(`() => {
        const view = document.querySelector("#figure");
        if (view.ready || window.Alpine || !document.querySelector("button").disabled) throw Error("hidden viewport");
        view.parentElement.hidden = false;
    }`)
	require.NoError(t, err)
	_, err = page.WaitForFunction("() => document.querySelector('#figure').ready", nil)
	require.NoError(t, err)
	_, err = page.Evaluate(`async () => {
        const view = document.querySelector("#figure");
        const frame = () => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
        const center = () => (view.scrollTop + view.clientHeight / 2) / view.firstElementChild.clientHeight;
        view.actualSize();
        if (view.scale <= 8 || view.firstElementChild.clientWidth !== 1080) throw Error("actual size");
        view.fitHeight();
        if (view.firstElementChild.clientHeight !== 500) throw Error("fit height");
        view.fitWidth();
        view.scrollTop = 950;
        await frame();
        const anchor = center();
        view.style.width = "600px";
        view.style.height = "300px";
        await frame();
        if (Math.abs(center() - anchor) > 0.002 || view.firstElementChild.clientWidth !== 600) throw Error("rotation");
        const svg = view.firstElementChild.cloneNode();
        svg.setAttribute("viewBox","0 0 2160 10800");
        if (!await view.replaceSource(svg, {preserveView:true})) throw Error("replace SVG");
        if (view.mode !== "width" || Math.abs(center() - anchor) > 0.002) throw Error("lost SVG position");
        const url = "data:image/svg+xml," + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="700"/>');
        const delayed = document.querySelector("#delayed");
        if (delayed.ready) throw Error("early ready");
        const late = delayed.firstElementChild;
        late.src = url;
        await late.decode();
        await frame();
        if (!delayed.ready || late.naturalWidth !== 1200) throw Error("delayed image");
        let complete;
        late.decode = () => new Promise(resolve => { complete = resolve; });
        const pending = view.replaceSource(late);
        if (view.firstElementChild !== svg) throw Error("blank frame");
        const fresh = new Image();
        fresh.src = url;
        if (!await view.replaceSource(fresh)) throw Error("new selection");
        complete();
        if (await pending || view.firstElementChild !== fresh || view.scale !== 1) throw Error("stale source");
        view.zoom(3);
        view.scrollTop = 180;
        await frame();
        const imageAnchor = center();
        const full = new Image();
        full.src = url.replace("1200", "2400").replace("700", "1400");
        if (!await view.replaceSource(full, {preserveView:true})) throw Error("full resolution");
        if (view.scale !== 3 || Math.abs(center() - imageAnchor) > 0.002) throw Error("lost image position");
        if (await view.replaceSource(new Image()) || view.firstElementChild !== full) throw Error("failed decode");
        const canceled = view.replaceSource(late);
        view.dispose();
        view.dispose();
        complete();
        if (await canceled || view.ready || view.firstElementChild !== full) throw Error("disposed viewport");
        const parent = view.parentElement;
        const controls = document.querySelector("gs-media-controls");
        for (let i = 0; i < 3; i++) {
            view.remove();
            if (!document.querySelector("button").disabled) throw Error("stale controls");
            controls.remove();
            parent.append(view, controls);
        }
        if (document.querySelector("#custom").value !== "Saved") throw Error("host output");
        view.zoom(99);
        if (view.scale !== view.maxScale) throw Error("zoom maximum");
        view.zoom(0);
        if (view.scale !== 0.25) throw Error("zoom minimum");
        view.fit();
        document.querySelector("button").click();
        if (view.scale !== 1.25 || document.querySelector("output").value !== "125%") throw Error("duplicate mount");
    }`)
	require.NoError(t, err)
	failures.RequireEmpty(t)
}

func TestMediaViewportExpandedTouch(t *testing.T) {
	page := newPage(t, sharedBrowser, playwright.BrowserNewPageOptions{
		Viewport: &playwright.Size{Width: 390, Height: 844}, HasTouch: new(true), IsMobile: new(true),
	})
	failures := watchPageFailures(page)
	openMediaDemo(t, page)
	value, err := page.Evaluate("() => getComputedStyle(document.querySelector('#painting')).touchAction")
	require.NoError(t, err)
	require.Equal(t, "auto", value)
	require.NoError(t, page.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Open poster"}).Tap())
	_, err = page.WaitForFunction("() => document.querySelector('#poster').ready", nil)
	require.NoError(t, err)
	view := page.Locator("#poster")
	box, err := view.BoundingBox()
	require.NoError(t, err)
	x, y := box.X+box.Width/2, box.Y+box.Height/2
	cdp, err := page.Context().NewCDPSession(page)
	require.NoError(t, err)
	point := func(id int, dx, dy float64) map[string]any {
		return map[string]any{"id": id, "x": x + dx, "y": y + dy}
	}
	touch := func(kind string, points ...map[string]any) {
		t.Helper()
		if points == nil {
			points = []map[string]any{}
		}
		_, err := cdp.Send("Input.dispatchTouchEvent", map[string]any{"type": kind, "touchPoints": points})
		require.NoError(t, err)
	}
	x += 30
	before, err := view.Locator("img").BoundingBox()
	require.NoError(t, err)
	touch("touchStart", point(1, -30, 0), point(2, 30, 0))
	for delta := 40.0; delta <= 90; delta += 10 {
		touch("touchMove", point(1, -delta, 0), point(2, delta, 0))
	}
	touch("touchEnd", point(2, 90, 0))
	_, err = page.WaitForFunction(`() => {
        const view = document.querySelector("#poster");
        return Math.abs(view.scale - 3) < 0.02 && visualViewport.scale === 1 &&
            document.querySelector('gs-media-controls[for=poster] output').value === "300%";
    }`, nil)
	require.NoError(t, err)
	after, err := view.Locator("img").BoundingBox()
	require.NoError(t, err)
	require.InDelta(t, (x-before.X)/before.Width, (x-after.X)/after.Width, 0.01)
	offset := func() int {
		t.Helper()
		value, err := view.Evaluate("el => Math.round(el.scrollTop)", nil)
		require.NoError(t, err)
		return value.(int)
	}
	start := offset()
	touch("touchMove", point(1, -90, -40))
	touch("touchCancel")
	require.InDelta(t, 40, offset()-start, 1)
	start = offset()
	touch("touchStart", point(3, 0, 0))
	touch("touchMove", point(3, 0, -25))
	touch("touchEnd")
	require.InDelta(t, 25, offset()-start, 1)
	for _, size := range []playwright.Size{{Width: 320, Height: 568}, {Width: 844, Height: 390}} {
		require.NoError(t, page.SetViewportSize(size.Width, size.Height))
		_, err = page.WaitForFunction(`() => {
            const view = document.querySelector("#poster");
            const buttons = document.querySelector('gs-media-controls[for=poster]').getBoundingClientRect();
            return view.ready && buttons.bottom <= innerHeight && buttons.right <= innerWidth &&
                buttons.top >= view.getBoundingClientRect().bottom;
        }`, nil)
		require.NoError(t, err)
	}
	require.NoError(t, page.SetViewportSize(390, 844))
	require.NoError(t, page.Keyboard().Press("Escape"))
	require.NoError(t, page.Locator("#poster-dialog").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}))

	// The same touch device must still be able to scroll the page over an inline figure.
	inline := page.Locator("#painting")
	_, err = inline.Evaluate("el => el.scrollIntoView({block: 'center', behavior: 'instant'})", nil)
	require.NoError(t, err)
	box, err = inline.BoundingBox()
	require.NoError(t, err)
	x, y = box.X+box.Width/2, box.Y+box.Height/2
	touch("touchStart", point(4, 0, 0))
	touch("touchMove", point(4, 0, -40))
	touch("touchMove", point(4, 0, -90))
	touch("touchEnd")
	_, err = page.WaitForFunction("top => document.querySelector('#painting').getBoundingClientRect().top < top - 30", box.Y)
	require.NoError(t, err)
	failures.RequireEmpty(t)
}

func TestMediaViewportWithoutResizeObserver(t *testing.T) {
	page := newPage(t, sharedBrowser)
	failures := watchPageFailures(page)
	script, err := assets.ReadFile("js/media-viewport.js")
	require.NoError(t, err)
	require.NoError(t, page.SetContent(`<script>window.ResizeObserver = undefined</script>
		<gs-media-viewport style="display:block;width:360px;height:300px"><svg viewBox="0 0 720 300"></svg></gs-media-viewport>`))
	_, err = page.AddScriptTag(playwright.PageAddScriptTagOptions{Content: new(string(script))})
	require.NoError(t, err)
	_, err = page.Evaluate(`() => {
        const view = document.querySelector("gs-media-viewport");
        if (!view.ready || view.style.getPropertyValue("--gs-media-width") !== "360px") throw Error("initial fit");
        view.style.width = "240px";
        window.dispatchEvent(new Event("resize"));
        if (view.style.getPropertyValue("--gs-media-width") !== "240px") throw Error("window resize");
        view.remove();
    }`)
	require.NoError(t, err)
	failures.RequireEmpty(t)
}
