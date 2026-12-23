package main

import (
	"os"
	"path/filepath"

	"github.com/Shreyas0047/veilbox/v3/internal/state"
)

// Default catalog directory constants and environment override.
const (
	defaultCatalogDir = "catalog"
	envCatalogDir     = "VEILBOX_CATALOG_DIR"
)

// resolveCatalogDir applies precedence:
//
//	--catalog-dir flag > VEILBOX_CATALOG_DIR > ./catalog
func resolveCatalogDir() (string, error) {
	if g.catalogDir != "" {
		return filepath.Abs(g.catalogDir)
	}
	if env := os.Getenv(envCatalogDir); env != "" {
		return filepath.Abs(env)
	}
	return filepath.Abs(defaultCatalogDir)
}

// resolveStateDir applies precedence via the state package:
//
//	--state-dir flag > VEILBOX_STATE_DIR > /var/lib/veilbox
func resolveStateDir() (string, error) {
	return state.ResolveDir(g.stateDir)
}
