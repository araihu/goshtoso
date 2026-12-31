// Package mediaviewer composes an image viewport, optional expansion and keyed galleries.
// Include StylesURL and ScriptURL once on pages that use a viewer.
package mediaviewer

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"
	"github.com/araihu/goshtoso/components"
	"github.com/araihu/goshtoso/expressions"
)

const (
	// StylesURL includes the viewport styles.
	StylesURL = "/assets/media-viewer.css"
	// ScriptURL includes the standalone viewport runtime.
	ScriptURL = "/assets/js/media-viewer.js"
)

// Config describes one viewer. By default it offers a button to open a native dialog.
type Config struct {
	// ID is a unique, nonempty document ID. The viewport uses ID + "-viewport".
	ID string
	// Src and Alt describe a single image.
	Src string
	Alt string
	// Content replaces Src with a host-rendered img or a named SVG with a viewBox.
	Content templ.Component
	// Caption appears alongside the controls.
	Caption string
	// AriaLabel names the viewer and its dialog.
	AriaLabel string
	// HostDialog enables immersive gestures inside an application-owned dialog.
	// The application handles gs-media-dismiss and owns focus and scrolling.
	HostDialog bool
	// InlineOnly omits expansion for an inline figure. HostDialog takes precedence.
	InlineOnly bool
	// Actions supplies application-owned actions, also available while expanded.
	Actions templ.Component
	// RootClass and RootAttrs customize the viewer element.
	RootClass string
	RootAttrs templ.Attributes
}

// Item is a gallery entry. The host supplies ordering and stable keys.
type Item struct {
	// Key must be nonempty and unique in the gallery.
	Key string `json:"key"`
	// Src is the display image, loaded only when selected.
	Src string `json:"src"`
	// Alt describes the image and names its thumbnail.
	Alt string `json:"alt"`
	// Thumbnail is optional. Missing thumbnails get a numbered button.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Caption is plain text for this item.
	Caption string `json:"caption,omitempty"`
}

// GalleryConfig describes a nonempty, ordered window of images.
type GalleryConfig struct {
	// Viewer supplies presentation and actions. The selected item supplies the image and caption.
	Viewer Config
	// Items are ordered from previous to next.
	Items []Item
	// SelectedKey defaults to the first item.
	SelectedKey string
	// HasPrevious and HasNext enable requests for more items at either edge.
	HasPrevious bool
	HasNext     bool
}

// Instance renders a single viewer.
type Instance struct {
	cfg    Config
	labels expressions.MediaViewer
}

// MediaViewer constructs an independent image or SVG viewer.
func MediaViewer(cfg Config) Instance { return Instance{cfg: cfg} }

// GalleryInstance renders a viewer with keyed navigation.
type GalleryInstance struct {
	cfg    GalleryConfig
	labels expressions.MediaViewer
}

// MediaGallery constructs a viewer with a thumbnail strip and previous/next navigation.
func MediaGallery(cfg GalleryConfig) GalleryInstance { return GalleryInstance{cfg: cfg} }

// Kind identifies a single media viewer.
func (Instance) Kind() components.Kind { return components.KindMediaViewer }

// Kind identifies a media gallery.
func (GalleryInstance) Kind() components.Kind { return components.KindMediaGallery }

// WithExpressions overrides gallery and viewer labels for this instance.
func (i GalleryInstance) WithExpressions(labels expressions.MediaViewer) GalleryInstance {
	i.labels = expressions.Merge(expressions.Set{MediaViewer: i.labels}, expressions.Set{MediaViewer: labels}).MediaViewer
	return i
}

// WithExpressions overrides viewer labels for this instance.
func (i Instance) WithExpressions(labels expressions.MediaViewer) Instance {
	i.labels = expressions.Merge(expressions.Set{MediaViewer: i.labels}, expressions.Set{MediaViewer: labels}).MediaViewer
	return i
}

func (g GalleryConfig) selected() (Item, error) {
	seen := make(map[string]bool, len(g.Items))
	var selected Item
	for index, item := range g.Items {
		if item.Key == "" || seen[item.Key] || item.Src == "" {
			return Item{}, fmt.Errorf("mediaviewer: invalid key or source at index %d", index)
		}
		seen[item.Key] = true
		if item.Key == g.SelectedKey || index == 0 && g.SelectedKey == "" {
			selected = item
		}
	}
	if selected.Key == "" {
		return Item{}, fmt.Errorf("mediaviewer: no item for selection %q", g.SelectedKey)
	}
	return selected, nil
}

// Render writes a viewer with its initial media.
func (i Instance) Render(ctx context.Context, w io.Writer) error {
	return render(ctx, w, i.cfg, i.labels, nil, "")
}

// Render validates the selection before writing the initial image.
func (i GalleryInstance) Render(ctx context.Context, w io.Writer) error {
	item, err := i.cfg.selected()
	if err != nil {
		return err
	}
	cfg := i.cfg.Viewer
	cfg.Src, cfg.Alt, cfg.Caption, cfg.Content = item.Src, item.Alt, item.Caption, nil
	return render(ctx, w, cfg, i.labels, &i.cfg, item.Key)
}

func render(ctx context.Context, w io.Writer, cfg Config, labels expressions.MediaViewer, gallery *GalleryConfig, key string) error {
	if cfg.ID == "" {
		return fmt.Errorf("mediaviewer: missing ID")
	}
	labels = expressions.Merge(expressions.From(ctx), expressions.Set{MediaViewer: labels}).MediaViewer
	if cfg.AriaLabel == "" {
		cfg.AriaLabel = labels.ViewerAriaLabel
	}
	return viewerTemplate(cfg, gallery, key, labels).Render(ctx, w)
}

var _ components.Component = Instance{}
var _ components.Component = GalleryInstance{}
