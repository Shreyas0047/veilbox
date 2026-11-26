package catalog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Shreyas0047/veilbox/v3/internal/domain"
	"gopkg.in/yaml.v3"
)

// readYAMLFiles reads every *.yaml and *.yml file in dir, decodes them via
// fn, and collects errors. Each file must contain either a single document or
// leading `---` documents; multi-document files are not supported.
func readYAMLFiles(dir string, fn func(rel string, data []byte) error) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("catalog directory %q does not exist", dir)
		}
		return fmt.Errorf("reading catalog directory %q: %w", dir, err)
	}

	var errs []error
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", path, err))
			continue
		}
		if err := fn(name, data); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// decodeEnvelope decodes just the envelope fields of a YAML document so the
// loader can dispatch on schema_version and kind.
func decodeEnvelope(data []byte) (domain.Envelope, error) {
	var raw struct {
		SchemaVersion int    `yaml:"schema_version"`
		Kind          string `yaml:"kind"`
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return domain.Envelope{}, err
	}
	return domain.Envelope{SchemaVersion: raw.SchemaVersion, Kind: raw.Kind}, nil
}

func checkSchemaVersion(file, kind string, version int) error {
	if version != domain.CurrentSchemaVersion {
		return fmt.Errorf("%s: unsupported schema_version %d (want %d)", file, version, domain.CurrentSchemaVersion)
	}
	return nil
}
