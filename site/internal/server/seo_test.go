package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	startpages "github.com/araihu/goshtoso/site/internal/pages/demo/contentpages/start"
	"github.com/stretchr/testify/require"
)

func TestComponentPageRendersSEOMetadata(t *testing.T) {
	s := &Server{}
	req := httptest.NewRequest(http.MethodGet, "/components/accordion", nil)
	rec := httptest.NewRecorder()

	s.renderDemo(rec, req, "components/accordion")

	require.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	require.Contains(t, body, "<title>Accordion Component - Goshtoso UI Library for Go</title>")
	require.Contains(t, body, `<meta name="description" content="Build accessible accordion interfaces in Go`)
	require.Contains(t, body, `<link rel="canonical" href="https://goshtoso.araihu.com/components/accordion">`)
	require.Contains(t, body, `<meta property="og:title" content="Accordion Component - Goshtoso UI Library for Go">`)
	require.Contains(t, body, `<meta name="twitter:card" content="summary_large_image">`)
	require.Contains(t, body, `<meta property="og:image:type" content="image/png">`)
	require.Contains(t, body, `<meta property="og:image:width" content="1200">`)
	require.Contains(t, body, `<meta property="og:image:height" content="630">`)
	require.Contains(t, body, `<meta property="og:image:alt" content="Accordion Component - Goshtoso UI Library for Go — Goshtoso Go UI component library preview">`)
	require.Contains(t, body, `<meta name="twitter:image:alt" content="Accordion Component - Goshtoso UI Library for Go — Goshtoso Go UI component library preview">`)
	require.Contains(t, body, `"@type":"TechArticle"`)
}

func TestLandingPageRendersSEOMetadata(t *testing.T) {
	rec := httptest.NewRecorder()

	err := startpages.LandingPage().Render(context.Background(), rec)

	require.NoError(t, err)
	body := rec.Body.String()
	require.Contains(t, body, "<title>Go UI components for server-rendered apps | Goshtoso</title>")
	require.Contains(t, body, `<meta name="description" content="Build server-rendered Go interfaces with pre-generated templ components`)
	require.Contains(t, body, `<link rel="canonical" href="https://goshtoso.araihu.com/">`)
	require.Contains(t, body, `"@type":"SoftwareApplication"`)
}

func TestThemePlaygroundRedirectsToStandalonePreview(t *testing.T) {
	s := &Server{}
	req := httptest.NewRequest(http.MethodGet, "/components/theme-playground", nil)
	rec := httptest.NewRecorder()

	s.handleComponent(rec, req)

	require.Equal(t, http.StatusMovedPermanently, rec.Code)
	require.Equal(t, "/components/theme-editor#standalone-preview", rec.Header().Get("Location"))
}

func TestLandingThemePlaygroundRouteRendersIsolatedDocument(t *testing.T) {
	s := &Server{}
	req := httptest.NewRequest(http.MethodGet, "/playground/theme", nil)
	rec := httptest.NewRecorder()

	s.handleLandingThemePlayground(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"))
	require.Contains(t, rec.Body.String(), `<html lang="en" data-theme="goshtoso" data-theme-frame=`)
	require.Contains(t, rec.Body.String(), `data-theme-frame=`)
}

func TestAgentsPageRendersSkillInstallGuidance(t *testing.T) {
	s := &Server{}
	req := httptest.NewRequest(http.MethodGet, "/docs/agents", nil)
	rec := httptest.NewRecorder()

	s.renderDemo(rec, req, "docs/agents")

	require.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	require.Contains(t, body, "<title>Using Goshtoso With AI Agents</title>")
	require.Contains(t, body, "Install the Skill")
	require.Contains(t, body, `npx skills add araihu/goshtoso --skill using-goshtoso`)
	require.Contains(t, body, `npx skills use araihu/goshtoso --skill using-goshtoso`)
	require.NotContains(t, body, "This skill is for consumer agents.")
	require.NotContains(t, body, "Runtime Contracts the Browser Must Prove")
	require.Contains(t, body, `<link rel="canonical" href="https://goshtoso.araihu.com/docs/agents">`)
}

func TestRobotsAndSitemapExposePublicPages(t *testing.T) {
	s := &Server{}

	robotsReq := httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
	robotsRec := httptest.NewRecorder()
	s.handleRobots(robotsRec, robotsReq)

	require.Equal(t, http.StatusOK, robotsRec.Code)
	require.Equal(t, "text/plain; charset=utf-8", robotsRec.Header().Get("Content-Type"))
	require.Equal(t, "User-agent: *\nAllow: /\nSitemap: https://goshtoso.araihu.com/sitemap.xml\n", robotsRec.Body.String())

	sitemapReq := httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil)
	sitemapRec := httptest.NewRecorder()
	s.handleSitemap(sitemapRec, sitemapReq)

	require.Equal(t, http.StatusOK, sitemapRec.Code)
	require.Equal(t, "application/xml; charset=utf-8", sitemapRec.Header().Get("Content-Type"))
	body := sitemapRec.Body.String()
	require.True(t, strings.HasPrefix(body, `<?xml version="1.0" encoding="UTF-8"?>`))
	require.Contains(t, body, `<loc>https://goshtoso.araihu.com/</loc>`)
	require.Contains(t, body, `<loc>https://goshtoso.araihu.com/components/accordion</loc>`)
	require.Contains(t, body, `<loc>https://goshtoso.araihu.com/components/theme-editor</loc>`)
	require.NotContains(t, body, `<loc>https://goshtoso.araihu.com/components/theme-playground</loc>`)
	require.Contains(t, body, `<loc>https://goshtoso.araihu.com/docs/agents</loc>`)
	require.NotContains(t, body, `/docs/application-patterns`)
	require.Contains(t, body, `<loc>https://goshtoso.araihu.com/examples/chat</loc>`)
	require.Contains(t, body, `<loc>https://goshtoso.araihu.com/examples/ticker</loc>`)
	require.Contains(t, body, `<loc>https://goshtoso.araihu.com/examples</loc>`)
	require.NotContains(t, body, `/api/`)
}

func TestLLMsTxtIsGeneratedFromPublicPages(t *testing.T) {
	s := &Server{}
	req := httptest.NewRequest(http.MethodGet, "/llms.txt", nil)
	rec := httptest.NewRecorder()

	s.handleLLMs(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "text/plain; charset=utf-8", rec.Header().Get("Content-Type"))
	body := rec.Body.String()
	require.True(t, strings.HasPrefix(body, "# Goshtoso\n\n> "))
	require.Contains(t, body, "## Public pages\n")
	require.Contains(t, body, "[Getting Started with Goshtoso Go UI Components](https://goshtoso.araihu.com/getting-started):")
	require.Contains(t, body, "[Live Ticker Example - Goshtoso Go UI Components](https://goshtoso.araihu.com/examples/ticker):")
	require.Contains(t, body, "[Sitemap XML](https://goshtoso.araihu.com/sitemap.xml):")
	require.Contains(t, body, "[Robots.txt](https://goshtoso.araihu.com/robots.txt):")
	require.NotContains(t, body, "/api/")
}
