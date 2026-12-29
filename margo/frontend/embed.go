package frontend

import "embed"

// Dist contains the built SPA files.
// To populate: cd margadmin && npm run build && cp -r dist/ ../margo/frontend/dist/
//
//go:embed dist/*
var Dist embed.FS
