package installer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Target represents a supported AI coding CLI settings file.
type Target string

const (
	TargetAgy    Target = "agy"
	TargetClaude Target = "claude"
)

// SettingsPath returns the settings.json path for the given target CLI.
func SettingsPath(t Target) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch t {
	case TargetAgy:
		return filepath.Join(home, ".gemini", "antigravity-cli", "settings.json"), nil
	case TargetClaude:
		return filepath.Join(home, ".claude", "settings.json"), nil
	default:
		return "", fmt.Errorf("unknown target: %s", t)
	}
}

// Install safely backs up the target settings.json (if present) and writes the statusLine command block.
func Install(settingsPath string, binaryPath string, stackWithDefault bool) (backupPath string, err error) {
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		return "", err
	}

	root := make(map[string]any)
	raw, err := os.ReadFile(settingsPath)
	if err == nil && len(raw) > 0 {
		backupPath = fmt.Sprintf("%s.bak.%s", settingsPath, time.Now().Format("20060102-150405"))
		if err := os.WriteFile(backupPath, raw, 0o600); err != nil {
			return "", fmt.Errorf("failed to backup settings: %w", err)
		}
		if err := json.Unmarshal(raw, &root); err != nil {
			return backupPath, fmt.Errorf("existing settings.json is not valid JSON (backup saved to %s): %w", backupPath, err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return "", err
	}

	block := map[string]any{
		"type":    "command",
		"command": binaryPath,
	}
	if stackWithDefault {
		block["stack_with_default"] = true
	}
	root["statusLine"] = block

	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return backupPath, err
	}
	out = append(out, '\n')

	tmp := settingsPath + ".tmp"
	if err := os.WriteFile(tmp, out, 0o600); err != nil {
		return backupPath, err
	}
	if err := os.Rename(tmp, settingsPath); err != nil {
		return backupPath, err
	}
	return backupPath, nil
}

// Uninstall removes the statusLine entry from settings.json without touching any other settings.
func Uninstall(settingsPath string) (removed bool, err error) {
	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	root := make(map[string]any)
	if err := json.Unmarshal(raw, &root); err != nil {
		return false, err
	}
	if _, exists := root["statusLine"]; !exists {
		return false, nil
	}
	delete(root, "statusLine")

	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return false, err
	}
	out = append(out, '\n')

	tmp := settingsPath + ".tmp"
	if err := os.WriteFile(tmp, out, 0o600); err != nil {
		return false, err
	}
	if err := os.Rename(tmp, settingsPath); err != nil {
		return false, err
	}
	return true, nil
}

// Status reports whether statusLine is configured in settingsPath and what command it points to.
func Status(settingsPath string) (configured bool, command string, err error) {
	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, "", nil
		}
		return false, "", err
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return false, "", err
	}
	sl, ok := root["statusLine"].(map[string]any)
	if !ok {
		return false, "", nil
	}
	cmd, _ := sl["command"].(string)
	return cmd != "", cmd, nil
}
