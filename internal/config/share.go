package config

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"io"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/shivanibaskar/agystatus/internal/theme"
)

const sharePrefix = "agystatus://v1/"

// ExportString encodes cfg as a compact, shareable single-line URI (`agystatus://v1/...`).
func ExportString(cfg Config) (string, error) {
	var raw bytes.Buffer
	if err := toml.NewEncoder(&raw).Encode(cfg); err != nil {
		return "", err
	}
	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	if _, err := zw.Write(raw.Bytes()); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	return sharePrefix + base64.RawURLEncoding.EncodeToString(compressed.Bytes()), nil
}

// ImportString decodes either a shareable `agystatus://v1/...` URI or raw TOML text.
func ImportString(input string) (Config, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return Config{}, fmt.Errorf("empty preset input")
	}

	var tomlText string
	if strings.HasPrefix(trimmed, sharePrefix) {
		encoded := strings.TrimPrefix(trimmed, sharePrefix)
		data, err := base64.RawURLEncoding.DecodeString(encoded)
		if err != nil {
			return Config{}, fmt.Errorf("invalid share string encoding: %w", err)
		}
		zr, err := zlib.NewReader(bytes.NewReader(data))
		if err != nil {
			return Config{}, fmt.Errorf("invalid compressed preset: %w", err)
		}
		defer zr.Close()
		plain, err := io.ReadAll(io.LimitReader(zr, 64*1024))
		if err != nil {
			return Config{}, fmt.Errorf("failed reading preset: %w", err)
		}
		tomlText = string(plain)
	} else {
		tomlText = trimmed
	}

	cfg := Default()
	if _, err := toml.Decode(tomlText, &cfg); err != nil {
		return Config{}, fmt.Errorf("invalid preset TOML: %w", err)
	}
	if len(cfg.Lines) == 0 {
		cfg.Lines = Default().Lines
	}
	if cfg.Style == "" {
		cfg.Style = theme.StylePowerline
	}
	return cfg, nil
}
