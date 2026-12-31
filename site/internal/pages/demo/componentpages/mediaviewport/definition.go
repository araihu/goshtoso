// Package mediaviewportpage owns the Media Viewport documentation page.
package mediaviewportpage

import "github.com/araihu/goshtoso/site/internal/pages/demo"

// Definition registers the viewport and controls examples.
var Definition = demo.PageDefinition{
	Key: "components/media-viewport", Title: "Media Viewport", Active: "media-viewport",
	Type: "TechArticle", Content: mediaViewportDemoContent,
}
