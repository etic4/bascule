package frontend

import "embed"

// Dist contains the built SPA files.
// To populate: cd admin && npm run build && cp -r dist/ ../bascule/frontend/dist/
//
//go:embed dist/*
var Dist embed.FS
