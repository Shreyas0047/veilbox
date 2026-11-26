package domain

import "testing"

func TestProfileValidateValid(t *testing.T) {
	p := &Profile{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindProfile},
		Metadata: ProfileMetadata{Name: "developer", DisplayName: "Developer"},
		Spec:     ProfileSpec{},
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("expected valid profile, got error: %v", err)
	}
}

func TestProfileValidateMissingName(t *testing.T) {
	p := &Profile{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindProfile},
		Metadata: ProfileMetadata{DisplayName: "Developer"},
	}
	if err := p.Validate(); err == nil {
		t.Fatal("expected error for missing name")
	}
}

func TestProfileValidateMissingDisplayName(t *testing.T) {
	p := &Profile{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindProfile},
		Metadata: ProfileMetadata{Name: "developer"},
	}
	if err := p.Validate(); err == nil {
		t.Fatal("expected error for missing display_name")
	}
}

func TestProfileValidateUnsupportedSchema(t *testing.T) {
	p := &Profile{
		Envelope: Envelope{SchemaVersion: 99, Kind: KindProfile},
		Metadata: ProfileMetadata{Name: "developer", DisplayName: "Developer"},
	}
	if err := p.Validate(); err == nil {
		t.Fatal("expected error for unsupported schema version")
	}
}

func TestProfileValidateInvalidKind(t *testing.T) {
	p := &Profile{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: "capability"},
		Metadata: ProfileMetadata{Name: "developer", DisplayName: "Developer"},
	}
	if err := p.Validate(); err == nil {
		t.Fatal("expected error for invalid kind")
	}
}

func TestProfileValidateUnsupportedShell(t *testing.T) {
	p := &Profile{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindProfile},
		Metadata: ProfileMetadata{Name: "developer", DisplayName: "Developer"},
		Spec:     ProfileSpec{WorkspacePreferences: WorkspacePreferences{Shell: "zsh"}},
	}
	if err := p.Validate(); err == nil {
		t.Fatal("expected error for unsupported shell")
	}
}

func TestCapabilityValidateValid(t *testing.T) {
	c := &Capability{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindCapability},
		Metadata: CapabilityMetadata{Name: "git", DisplayName: "Git", Tier: TierImplemented},
		Spec:     CapabilitySpec{RpmPayload: true, Packages: []string{"git"}},
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("expected valid capability, got error: %v", err)
	}
}

func TestCapabilityValidatePlannedHasNoPackages(t *testing.T) {
	c := &Capability{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindCapability},
		Metadata: CapabilityMetadata{Name: "cloud", DisplayName: "Cloud", Tier: TierPlanned},
		Spec:     CapabilitySpec{RpmPayload: false, Packages: []string{"cloud-cli"}},
	}
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for planned capability with packages")
	}
}

func TestCapabilityValidateImplementedMissingPackages(t *testing.T) {
	c := &Capability{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindCapability},
		Metadata: CapabilityMetadata{Name: "git", DisplayName: "Git", Tier: TierImplemented},
		Spec:     CapabilitySpec{RpmPayload: true},
	}
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for implemented capability without packages")
	}
}

func TestCapabilityValidateInvalidTier(t *testing.T) {
	c := &Capability{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindCapability},
		Metadata: CapabilityMetadata{Name: "git", DisplayName: "Git", Tier: "bogus"},
	}
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for invalid tier")
	}
}

func TestCapabilityIsPlanned(t *testing.T) {
	c := &Capability{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindCapability},
		Metadata: CapabilityMetadata{Name: "cloud", DisplayName: "Cloud", Tier: TierPlanned},
	}
	if !c.IsPlanned() {
		t.Fatal("expected cloud to be planned")
	}
}

func TestEnvironmentValidateValid(t *testing.T) {
	e := &Environment{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindEnvironment},
		Metadata: EnvironmentMetadata{Name: "niri-desktop", DisplayName: "Niri"},
		Spec:     EnvironmentSpec{Compositor: "niri", Shell: "noctalia", Packages: []string{"veilbox-experience-niri-desktop"}},
	}
	if err := e.Validate(); err != nil {
		t.Fatalf("expected valid environment, got error: %v", err)
	}
}

func TestEnvironmentValidateMissingCompositor(t *testing.T) {
	e := &Environment{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindEnvironment},
		Metadata: EnvironmentMetadata{Name: "niri-desktop", DisplayName: "Niri"},
		Spec:     EnvironmentSpec{Shell: "noctalia"},
	}
	if err := e.Validate(); err == nil {
		t.Fatal("expected error for missing compositor")
	}
}

func TestEnvironmentValidateMissingShell(t *testing.T) {
	e := &Environment{
		Envelope: Envelope{SchemaVersion: CurrentSchemaVersion, Kind: KindEnvironment},
		Metadata: EnvironmentMetadata{Name: "niri-desktop", DisplayName: "Niri"},
		Spec:     EnvironmentSpec{Compositor: "niri"},
	}
	if err := e.Validate(); err == nil {
		t.Fatal("expected error for missing shell")
	}
}
