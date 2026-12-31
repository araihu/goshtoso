// Package mediaviewport provides independent image and SVG viewports and controls.
// Load StylesURL and ScriptURL once on pages that use these components.
package mediaviewport

import (
	"context"
	"io"

	"github.com/a-h/templ"
	"github.com/araihu/goshtoso/components"
	"github.com/araihu/goshtoso/expressions"
)

const (
	// StylesURL is the optional standalone stylesheet served by assets.Handler.
	StylesURL = "/assets/media-viewport.css"
	// ScriptURL is the optional standalone runtime served by assets.Handler.
	ScriptURL = "/assets/js/media-viewport.js"
)

// Config describes one viewport. Its height defaults to min(60dvh, 35rem).
type Config struct {
	// ID is the unique DOM id referenced by ControlsConfig.Target.
	ID string
	// Src and Alt describe the image when Content is nil.
	Src string
	Alt string
	// Content takes precedence over Src and renders one img or SVG with a viewBox.
	// The host supplies the accessible description for its content.
	Content templ.Component
	// AriaLabel overrides the default viewport group label.
	AriaLabel string
	// Expanded enables local touch pinch and pan. Inline views leave touch to the browser.
	Expanded bool
	// RootClass and RootAttrs customize the viewport element.
	RootClass string
	RootAttrs templ.Attributes
}

// ControlsConfig connects optional groups of controls to one viewport.
type ControlsConfig struct {
	// Target is the viewport ID without a leading hash.
	Target string
	// HideZoom hides the zoom buttons and current percentage.
	HideZoom bool
	// HideFit hides fit, fit width, fit height and actual size.
	HideFit bool
	// HidePan hides directional buttons. Supply an equivalent when using custom dragging.
	HidePan bool
	// Actions renders host-owned controls after the built-in groups.
	Actions templ.Component
	// RootClass and RootAttrs customize the control group.
	RootClass string
	RootAttrs templ.Attributes
}

// Instance is a renderable viewport.
type Instance struct {
	cfg    Config
	labels expressions.MediaViewport
}

// MediaViewport creates a focusable viewport without a dialog or toolbar.
func MediaViewport(cfg Config) Instance { return Instance{cfg: cfg} }

// Kind identifies a media viewport.
func (Instance) Kind() components.Kind { return components.KindMediaViewport }

// WithExpressions returns a copy with component-specific text overrides.
func (i Instance) WithExpressions(labels expressions.MediaViewport) Instance {
	i.labels = mergeLabels(i.labels, labels)
	return i
}

// Render writes the viewport and its initial content.
func (i Instance) Render(ctx context.Context, w io.Writer) error {
	cfg := i.cfg
	if cfg.AriaLabel == "" {
		cfg.AriaLabel = mergeLabels(expressions.From(ctx).MediaViewport, i.labels).ViewportAriaLabel
	}
	return viewportTemplate(cfg).Render(ctx, w)
}

// ControlsInstance is a renderable set of viewport controls.
type ControlsInstance struct {
	cfg    ControlsConfig
	labels expressions.MediaViewport
}

// MediaControls creates controls for the viewport identified by cfg.Target.
func MediaControls(cfg ControlsConfig) ControlsInstance { return ControlsInstance{cfg: cfg} }

// Kind identifies media controls.
func (ControlsInstance) Kind() components.Kind { return components.KindMediaControls }

// WithExpressions returns a copy with component-specific text overrides.
func (i ControlsInstance) WithExpressions(labels expressions.MediaViewport) ControlsInstance {
	i.labels = mergeLabels(i.labels, labels)
	return i
}

// Render writes the controls and optional host actions.
func (i ControlsInstance) Render(ctx context.Context, w io.Writer) error {
	return controlsTemplate(i.cfg, mergeLabels(expressions.From(ctx).MediaViewport, i.labels)).Render(ctx, w)
}

func mergeLabels(base, overrides expressions.MediaViewport) expressions.MediaViewport {
	return expressions.Merge(expressions.Set{MediaViewport: base}, expressions.Set{MediaViewport: overrides}).MediaViewport
}

var (
	_ components.Component = Instance{}
	_ components.Component = ControlsInstance{}
)
