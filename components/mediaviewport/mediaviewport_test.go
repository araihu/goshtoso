package mediaviewport_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/a-h/templ"
	"github.com/araihu/goshtoso/assets"
	"github.com/araihu/goshtoso/components/mediaviewport"
	"github.com/araihu/goshtoso/expressions"
	"github.com/stretchr/testify/require"
)

func TestImageAndIndependentControls(t *testing.T) {
	ctx := expressions.With(context.Background(), expressions.Set{
		MediaViewport: expressions.MediaViewport{FitLabel: "Ajustar", ViewportAriaLabel: "Imagem"},
	})
	view := mediaviewport.MediaViewport(mediaviewport.Config{
		ID: "picture", Src: "/image.png", Alt: `A "blue" house`, Expanded: true,
		RootAttrs: templ.Attributes{"data-test": "picture"},
	})
	var out bytes.Buffer
	require.NoError(t, view.Render(ctx, &out))
	for _, expected := range []string{`id="picture"`, `aria-label="Imagem"`, ` expanded`, `data-test="picture"`, `src="/image.png"`, `alt="A &#34;blue&#34; house"`} {
		require.Contains(t, out.String(), expected)
	}
	require.NotContains(t, out.String(), "<dialog")
	require.NotContains(t, out.String(), "<script")
	out.Reset()
	controls := mediaviewport.MediaControls(mediaviewport.ControlsConfig{
		Target: "picture", HidePan: true, Actions: templ.Raw("<button>Save</button>"),
	}).WithExpressions(expressions.MediaViewport{ZoomInAriaLabel: "Ampliar"})
	require.NoError(t, controls.Render(ctx, &out))
	for _, expected := range []string{`for="picture"`, `aria-controls="picture"`, `aria-label="Ampliar"`, `aria-label="Ajustar"`, `aria-label="Zoom out"`, "<button>Save</button>"} {
		require.Contains(t, out.String(), expected)
	}
	require.NotContains(t, out.String(), `data-media-action="left"`)
}

func TestHostSVGAndLocalOverrides(t *testing.T) {
	var out bytes.Buffer
	view := mediaviewport.MediaViewport(mediaviewport.Config{
		ID: "diagram", Src: "unused", Content: templ.Raw(`<svg viewBox="0 0 40 60"></svg>`),
	}).WithExpressions(expressions.MediaViewport{ViewportAriaLabel: "Diagram"})
	require.NoError(t, view.Render(t.Context(), &out))
	require.Contains(t, out.String(), `aria-label="Diagram"`)
	require.Contains(t, out.String(), `<svg viewBox="0 0 40 60">`)
	require.NotContains(t, out.String(), "expanded")
	require.NotContains(t, out.String(), "<img")
}

func TestOptionalAssets(t *testing.T) {
	for _, path := range []string{mediaviewport.StylesURL, mediaviewport.ScriptURL} {
		require.True(t, len(path) > len("/assets/"))
		data, err := assets.ReadFile(path[len("/assets/"):])
		require.NoError(t, err)
		require.Contains(t, string(data), "gs-media-viewport")
	}
	bundle, err := assets.ReadFile("js/goshtoso.min.js")
	require.NoError(t, err)
	require.NotContains(t, string(bundle), "gs-media-viewport")
}
