package engine

import _ "embed"

// CatalogJSON holds the embedded canonical themes-catalog.json bytes.
//
//go:embed themes-catalog.json
var CatalogJSON []byte
