package mediaviewer_test

import (
	"bytes"
	"testing"

	"github.com/a-h/templ"
	"github.com/araihu/goshtoso/assets"
	"github.com/araihu/goshtoso/components/mediaviewer"
	"github.com/araihu/goshtoso/expressions"
	"github.com/stretchr/testify/require"
)

func TestViewerOwnership(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		host, inline          bool
		dialog, expand, close int
	}{
		{"native", false, false, 1, 1, 1}, {"host", true, false, 0, 0, 1}, {"inline", false, true, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := mediaviewer.Config{ID: "route", Content: templ.Raw(`<svg viewBox="0 0 1 1"></svg>`), HostDialog: tc.host, InlineOnly: tc.inline, Actions: templ.Raw("<button>Save</button>")}
			var buf bytes.Buffer
			ctx := expressions.With(t.Context(), expressions.Set{MediaViewport: expressions.MediaViewport{FitLabel: "Ajustar"}})
			view := mediaviewer.MediaViewer(cfg).WithExpressions(expressions.MediaViewer{ViewerAriaLabel: "Mapa"})
			require.NoError(t, view.Render(ctx, &buf))
			for part, n := range map[string]int{"<dialog": tc.dialog, `data-viewer-action="expand"`: tc.expand, `data-viewer-action="close"`: tc.close, "<gs-media-viewport": 1, "<svg viewBox": 1, "<button>Save</button>": 1} {
				require.Equal(t, n, bytes.Count(buf.Bytes(), []byte(part)), part)
			}
			require.Contains(t, buf.String(), `aria-label="Mapa"`)
			require.Contains(t, buf.String(), `aria-label="Ajustar"`)
			require.NotContains(t, buf.String(), "<script")
		})
	}
}

func TestGalleryRendersOnlySelection(t *testing.T) {
	cfg := mediaviewer.GalleryConfig{Viewer: mediaviewer.Config{ID: "photos"}, HasPrevious: true, SelectedKey: "b",
		Items: []mediaviewer.Item{{Key: "a", Src: "/a.jpg"}, {Key: "b", Src: "/b.jpg", Caption: `<b>Blue</b>`, Alt: "Sky"}}}
	var buf bytes.Buffer
	err := mediaviewer.MediaGallery(cfg).WithExpressions(expressions.MediaViewer{NextLabel: "Próxima"}).Render(t.Context(), &buf)
	require.NoError(t, err)
	for _, part := range []string{`data-has-previous`, `data-selected="b"`, `aria-label="Próxima"`, `<img src="/b.jpg"`, `&lt;b&gt;Blue&lt;/b&gt;`} {
		require.Contains(t, buf.String(), part)
	}
	require.NotContains(t, buf.String(), `<img src="/a.jpg"`)
	require.NotContains(t, buf.String(), "<b>Blue</b>")
	require.NotContains(t, buf.String(), "data-has-next")
	cfg.SelectedKey = ""
	buf.Reset()
	require.NoError(t, mediaviewer.MediaGallery(cfg).Render(t.Context(), &buf))
	require.Contains(t, buf.String(), `data-selected="a"`)
}

func TestInvalidGalleryFailsBeforeWriting(t *testing.T) {
	a := mediaviewer.Item{Key: "a", Src: "/a"}
	for _, cfg := range []mediaviewer.GalleryConfig{
		{}, {Items: []mediaviewer.Item{a, a}}, {Items: []mediaviewer.Item{{Src: "/b"}}},
		{Items: []mediaviewer.Item{a}, SelectedKey: "b"}, {Items: []mediaviewer.Item{{Key: "a"}}},
	} {
		cfg.Viewer.ID = "example"
		var buf bytes.Buffer
		require.Error(t, mediaviewer.MediaGallery(cfg).Render(t.Context(), &buf))
		require.Zero(t, buf.Len())
	}
	var buf bytes.Buffer
	require.Error(t, mediaviewer.MediaViewer(mediaviewer.Config{}).Render(t.Context(), &buf))
}

func TestViewerOptionalAssets(t *testing.T) {
	for _, url := range []string{mediaviewer.ScriptURL, mediaviewer.StylesURL} {
		data, err := assets.ReadFile(url[len("/assets/"):])
		require.NoError(t, err)
		require.Contains(t, string(data), "gs-media-viewer")
		require.Contains(t, string(data), "gs-media-viewport")
	}
	bundle, err := assets.ReadFile("js/goshtoso.min.js")
	require.NoError(t, err)
	require.NotContains(t, string(bundle), "gs-media-viewer")
}
