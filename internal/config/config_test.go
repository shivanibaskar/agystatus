package config

import (
	"path/filepath"
	"testing"
)

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	orig := ByPreset("developer")
	orig.MaxWidth = 96
	orig.Custom = []CustomWidget{
		{ID: "node", Command: "node -v", Icon: "⬢", CacheTTLMs: 10000, Priority: 30, Color: "good"},
	}

	if err := Save(path, orig); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if loaded.Theme != orig.Theme || loaded.Style != orig.Style || loaded.MaxWidth != 96 {
		t.Fatalf("mismatch after round-trip: got %+v, want %+v", loaded, orig)
	}
	if len(loaded.Lines) != 2 || len(loaded.Custom) != 1 || loaded.Custom[0].ID != "node" {
		t.Fatalf("lines/custom mismatch: %+v", loaded)
	}
}

func TestExportImportRoundTrip(t *testing.T) {
	orig := ByPreset("developer")
	orig.Theme = "nord"
	orig.NerdFont = false

	uri, err := ExportString(orig)
	if err != nil {
		t.Fatalf("ExportString failed: %v", err)
	}
	imported, err := ImportString(uri)
	if err != nil {
		t.Fatalf("ImportString failed: %v", err)
	}
	if imported.Theme != "nord" || imported.NerdFont != false || len(imported.Lines) != 2 {
		t.Fatalf("imported mismatch: %+v", imported)
	}
}
