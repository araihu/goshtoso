// Package mediaviewerpage owns the Media Viewer documentation page.
package mediaviewerpage

import "github.com/araihu/goshtoso/site/internal/pages/demo"

// Definition registers the viewer and gallery examples.
var Definition = demo.PageDefinition{
	Key: "components/media-viewer", Title: "Media Viewer", Active: "media-viewer",
	Type: "TechArticle", Content: mediaViewerDemoContent,
}
