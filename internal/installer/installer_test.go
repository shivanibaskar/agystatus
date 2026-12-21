package installer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallPreservesExistingSettingsAndUninstallsCleanly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	initial := `{"usageIndicators": ["context"], "customKey": 42}`
	if err := os.WriteFile(path, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}

	backup, err := Install(path, "/usr/local/bin/agystatus", true)
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	if backup == "" {
		t.Fatalf("expected backup file to be created")
	}
	if _, err := os.Stat(backup); err != nil {
		t.Fatalf("backup file missing: %v", err)
	}

	ok, cmd, err := Status(path)
	if err != nil || !ok || cmd != "/usr/local/bin/agystatus" {
		t.Fatalf("Status = (%v, %q, %v), want (true, /usr/local/bin/agystatus, nil)", ok, cmd, err)
	}

	// Verify existing keys survived untouched.
	raw, _ := os.ReadFile(path)
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if m["customKey"] != float64(42) {
		t.Fatalf("existing setting was lost: %v", m)
	}

	removed, err := Uninstall(path)
	if err != nil || !removed {
		t.Fatalf("Uninstall = (%v, %v), want (true, nil)", removed, err)
	}
	ok, _, _ = Status(path)
	if ok {
		t.Fatalf("expected statusLine to be removed after Uninstall")
	}
}
