package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type entry struct {
	UpdatedAt int64  `json:"updated_at"`
	Value     string `json:"value"`
}

// Dir returns ~/.cache/agystatus (respecting XDG_CACHE_HOME).
func Dir() string {
	if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
		return filepath.Join(xdg, "agystatus")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "agystatus-cache")
	}
	return filepath.Join(home, ".cache", "agystatus")
}

// Get returns the cached value and whether it is still fresh within ttl.
// If a stale value exists, it returns (value, false, true) so callers can use stale-while-revalidate.
func Get(key string, ttl time.Duration) (val string, fresh bool, exists bool) {
	path := entryPath(key)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false, false
	}
	var e entry
	if err := json.Unmarshal(data, &e); err != nil {
		return "", false, false
	}
	age := time.Since(time.UnixMilli(e.UpdatedAt))
	return e.Value, age <= ttl, true
}

// GetWithAge returns the cached value, its age, and whether it exists.
func GetWithAge(key string) (val string, age time.Duration, exists bool) {
	path := entryPath(key)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", 0, false
	}
	var e entry
	if err := json.Unmarshal(data, &e); err != nil {
		return "", 0, false
	}
	return e.Value, time.Since(time.UnixMilli(e.UpdatedAt)), true
}

// Set writes a cache entry atomically. Errors are ignored because cache is best-effort.
func Set(key, val string) {
	dir := Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	data, err := json.Marshal(entry{
		UpdatedAt: time.Now().UnixMilli(),
		Value:     val,
	})
	if err != nil {
		return
	}
	path := entryPath(key)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}

// ShouldThrottle returns true if a debounce marker for key was touched within window.
// Otherwise it touches the marker atomically and returns false.
func ShouldThrottle(key string, window time.Duration) bool {
	dir := Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return true
	}
	sum := sha256.Sum256([]byte("lock:" + key))
	p := filepath.Join(dir, hex.EncodeToString(sum[:8])+".lock")
	if info, err := os.Stat(p); err == nil {
		if time.Since(info.ModTime()) < window {
			return true
		}
	}
	_ = os.WriteFile(p, []byte("1"), 0o600)
	return false
}

// LastPayloadPath returns the path where the most recent live agy/Claude payload is stored.
func LastPayloadPath() string {
	return filepath.Join(Dir(), "last-payload.json")
}

// SaveLastPayload saves raw JSON from a live agy/Claude session, throttled to once every 3s.
func SaveLastPayload(raw []byte) {
	if len(raw) == 0 {
		return
	}
	p := LastPayloadPath()
	if info, err := os.Stat(p); err == nil && time.Since(info.ModTime()) < 3*time.Second {
		return
	}
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		return
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, p)
}

// ReadLastPayload reads the most recently captured live session payload JSON, if available.
func ReadLastPayload() ([]byte, bool) {
	data, err := os.ReadFile(LastPayloadPath())
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return data, true
}

func entryPath(key string) string {
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(Dir(), hex.EncodeToString(sum[:8])+".json")
}
