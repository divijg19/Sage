package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type userConfig struct {
	Editor string   `json:"editor,omitempty"`
	Tags   []string `json:"tags,omitempty"`
}

func configPath() string {
	dir := sageDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "config.json")
}

func loadConfig() (userConfig, error) {
	path := configPath()
	if path == "" {
		return userConfig{}, nil
	}

	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return userConfig{}, nil
		}
		return userConfig{}, err
	}

	var cfg userConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return userConfig{}, fmt.Errorf("parse %s: %w", path, err)
	}

	return cfg, nil
}

// saveConfig writes atomically (temp file + rename) so a crash or concurrent
// writer can never leave a half-written config behind.
func saveConfig(cfg userConfig) error {
	path := configPath()
	if path == "" {
		return nil
	}

	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	_ = os.Chmod(dir, 0o700)

	tmp, err := os.CreateTemp(dir, ".config-*.json")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := tmp.Write(b); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := replaceFile(tmpPath, path); err != nil {
		return err
	}
	return nil
}

func getConfiguredEditor() (string, error) {
	cfg, err := loadConfig()
	if err != nil {
		return "", err
	}
	return cfg.Editor, nil
}

func setConfiguredEditor(editor string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	cfg.Editor = editor
	return saveConfig(cfg)
}

func unsetConfiguredEditor() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	cfg.Editor = ""
	return saveConfig(cfg)
}

func getConfiguredTags() ([]string, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	return append([]string(nil), cfg.Tags...), nil
}

func setConfiguredTags(tags []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	cfg.Tags = append([]string(nil), tags...)
	return saveConfig(cfg)
}

func ensureTagsConfigured(tags []string) error {
	tags = parseTags(tags)
	if len(tags) == 0 {
		return nil
	}

	current, err := getConfiguredTags()
	if err != nil {
		return err
	}

	set := make(map[string]struct{}, len(current))
	for _, t := range current {
		set[t] = struct{}{}
	}

	changed := false
	for _, t := range tags {
		if t == "" {
			continue
		}
		if _, ok := set[t]; ok {
			continue
		}
		current = append(current, t)
		set[t] = struct{}{}
		changed = true
	}

	if !changed {
		return nil
	}
	return setConfiguredTags(current)
}
