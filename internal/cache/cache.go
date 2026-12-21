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

func entryPath(key string) string {
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(Dir(), hex.EncodeToString(sum[:8])+".json")
}
