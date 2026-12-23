package compat

import "sort"

// TokenCategory groups compatibility tokens for documentation and auditability.
type TokenCategory string

// Token categories present in the Phase 1 registry.
const (
	CategoryCapability   TokenCategory = "capability"
	CategoryDesktop      TokenCategory = "desktop"
	CategoryCompositor   TokenCategory = "compositor"
	CategoryNotification TokenCategory = "notification"
	CategoryLauncher     TokenCategory = "launcher"
)

// Phase 1 rebuild-defined compatibility tokens.
//
// REBUILD DECISION: This is the curated token vocabulary for Phase 1. It is a
// Phase 1 rebuild design, NOT a recovered historical token list. The historical
// implementation's exact token set is UNKNOWN; what follows is the minimal set
// required to give meaning to the provides/requires/conflicts/slots
// declarations already present in the committed catalog.
const (
	TokenTerminal           = "terminal"
	TokenEditor             = "editor"
	TokenGit                = "git"
	TokenContainer          = "container"
	TokenCloud              = "cloud"
	TokenKubernetes         = "kubernetes"
	TokenIaC                = "iac"
	TokenObservability      = "observability"
	TokenNetworking         = "networking"
	TokenSecurity           = "security"
	TokenRuntimes           = "runtimes"
	TokenAI                 = "ai"
	TokenDesktopEnvironment = "desktop-environment"
	TokenCompositorWayland  = "compositor-wayland"
	TokenTilingCompositor   = "tiling-compositor"
	TokenStackingCompositor = "stacking-compositor"
	TokenNotificationDaemon = "notification-daemon"
	TokenLauncher           = "launcher"
)

// registry maps each known token to its category. Token and slot namespaces are
// distinct (a token named "launcher" and a slot named "launcher" do not
// interact), so slots are intentionally excluded from this table.
var registry = map[string]TokenCategory{
	TokenTerminal:           CategoryCapability,
	TokenEditor:             CategoryCapability,
	TokenGit:                CategoryCapability,
	TokenContainer:          CategoryCapability,
	TokenCloud:              CategoryCapability,
	TokenKubernetes:         CategoryCapability,
	TokenIaC:                CategoryCapability,
	TokenObservability:      CategoryCapability,
	TokenNetworking:         CategoryCapability,
	TokenSecurity:           CategoryCapability,
	TokenRuntimes:           CategoryCapability,
	TokenAI:                 CategoryCapability,
	TokenDesktopEnvironment: CategoryDesktop,
	TokenCompositorWayland:  CategoryCompositor,
	TokenTilingCompositor:   CategoryCompositor,
	TokenStackingCompositor: CategoryCompositor,
	TokenNotificationDaemon: CategoryNotification,
	TokenLauncher:           CategoryLauncher,
}

// KnownToken reports whether name is a registered compatibility token.
func KnownToken(name string) bool {
	_, ok := registry[name]
	return ok
}

// TokenCategoryOf returns the category for a registered token. It returns false
// if the token is unknown.
func TokenCategoryOf(name string) (TokenCategory, bool) {
	c, ok := registry[name]
	return c, ok
}

// Tokens returns all registered tokens in stable sorted order.
func Tokens() []string {
	out := make([]string, 0, len(registry))
	for t := range registry {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// TokensByCategory returns the registered tokens grouped by category. Group
// keys are sorted and tokens within a group are sorted, so the result is
// deterministic.
func TokensByCategory() map[TokenCategory][]string {
	byCat := make(map[TokenCategory][]string)
	for t, c := range registry {
		byCat[c] = append(byCat[c], t)
	}
	for c := range byCat {
		sort.Strings(byCat[c])
	}
	return byCat
}
