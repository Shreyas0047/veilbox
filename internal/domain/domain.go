package domain

// CurrentSchemaVersion is the catalog schema version supported by Phase 0.
const CurrentSchemaVersion = 1

// Catalog kinds.
const (
	KindProfile     = "profile"
	KindCapability  = "capability"
	KindEnvironment = "environment"
)

// Envelope is the common YAML wrapper for all catalog objects. Each concrete
// domain type embeds Envelope inline and supplies its own named Metadata type
// (which binds the "metadata" key) alongside its Spec.
type Envelope struct {
	SchemaVersion int    `yaml:"schema_version"`
	Kind          string `yaml:"kind"`
}
