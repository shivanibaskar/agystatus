package installer

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// DetectNerdFont checks common OS font directories for installed Nerd Font files.
// Runs in <1ms with zero subprocesses. Returns (found, exampleFontName).
func DetectNerdFont() (bool, string) {
	home, _ := os.UserHomeDir()
	var dirs []string
	switch runtime.GOOS {
	case "darwin":
		if home != "" {
			dirs = append(dirs, filepath.Join(home, "Library", "Fonts"))
		}
		dirs = append(dirs, "/Library/Fonts")
	case "linux":
		if home != "" {
			dirs = append(dirs, filepath.Join(home, ".local", "share", "fonts"), filepath.Join(home, ".fonts"))
		}
		dirs = append(dirs, "/usr/local/share/fonts", "/usr/share/fonts")
	case "windows":
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			dirs = append(dirs, filepath.Join(local, "Microsoft", "Windows", "Fonts"))
		}
		dirs = append(dirs, `C:\Windows\Fonts`)
	}

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if isNerdFontName(name) {
				return true, name
			}
			// Check one level deep on Linux font subdirectories.
			if e.IsDir() {
				subEntries, err := os.ReadDir(filepath.Join(dir, name))
				if err != nil {
					continue
				}
				for _, se := range subEntries {
					if isNerdFontName(se.Name()) {
						return true, se.Name()
					}
				}
			}
		}
	}
	return false, ""
}

func isNerdFontName(name string) bool {
	lower := strings.ToLower(name)
	if !strings.HasSuffix(lower, ".ttf") && !strings.HasSuffix(lower, ".otf") && !strings.HasSuffix(lower, ".ttc") {
		return false
	}
	return strings.Contains(lower, "nerd") || strings.Contains(lower, "nf-") || strings.Contains(lower, "nf.") || strings.Contains(lower, "nfmono")
}
