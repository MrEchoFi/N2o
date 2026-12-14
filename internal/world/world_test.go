package world

import (
	"path/filepath"
	"testing"
)

func TestGenerateCreatesExpectedBuildingCount(t *testing.T) {
	w := Generate(GenerateOptions{
		Name: "Test City", Rows: 3, Cols: 4,
		Spacing: 30, RoadWidth: 9, Seed: 7,
	})
	if got, want := len(w.Buildings), 12; got != want {
		t.Fatalf("got %d buildings, want %d", got, want)
	}
	if err := Validate(w); err != nil {
		t.Fatalf("generated world is invalid: %v", err)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.json")
	want := Generate(GenerateOptions{
		Name: "Round Trip", Rows: 2, Cols: 2,
		Spacing: 28, RoadWidth: 8, Seed: 99,
	})
	if err := Save(path, want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(got.Buildings) != len(want.Buildings) {
		t.Fatalf("loaded %d buildings, want %d", len(got.Buildings), len(want.Buildings))
	}
	if got.Buildings[0].ID != want.Buildings[0].ID {
		t.Fatalf("loaded ID %q, want %q", got.Buildings[0].ID, want.Buildings[0].ID)
	}
}

func TestSupportedModelExtension(t *testing.T) {
	for _, ext := range []string{".glb", ".gltf", ".obj", ".iqm", ".vox", ".m3d"} {
		if !SupportedModelExtension(ext) {
			t.Errorf("extension %s should be supported", ext)
		}
	}
	if SupportedModelExtension(".fbx") {
		t.Error(".fbx should not be accepted by raylib LoadModel")
	}
}