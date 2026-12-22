// Package ui holds the server-rendered UI assets: html/template files in
// templates/ and static files (CSS, JS) in static/. The web package parses
// them from FS (or from disk in dev mode).
//
// Vendored from npm, unmodified (0BSD), served by the app, no CDN:
//   - static/htmx.min.js  htmx.org 2.0.11, dist/htmx.min.js
//   - static/sse.js       htmx-ext-sse 2.2.4, sse.js
package ui

import "embed"

// FS contains templates/*.html and static/*.
//
//go:embed templates static
var FS embed.FS
