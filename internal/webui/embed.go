package webui

import "embed"

// Dist contains the production React bundle. Vite replaces the placeholder
// during a release build so the Go binary remains a single offline artifact.
//
//go:embed dist
var Dist embed.FS
