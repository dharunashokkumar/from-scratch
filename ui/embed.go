// Package ui holds the server-rendered UI assets: html/template files in
// templates/ and static files (CSS, JS) in static/. The web package parses
// them from FS (or from disk in dev mode).
package ui

import "embed"

// FS contains templates/*.html and static/*.
//
//go:embed templates static
var FS embed.FS
