package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"
)

const configDirectoryMode = 0o700

type Config struct {
	Server   string        `json:"server"`
	Issuer   string        `json:"issuer"`
	ClientID string        `json:"clientId"`
	Audience string        `json:"audience"`
	TokenURL string        `json:"tokenUrl"`
	Token    *oauth2.Token `json:"token,omitempty"`
}

func ConfigPath() (string, error) {
	userConfigDirectory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find config directory: %w", err)
	}

	return filepath.Join(userConfigDirectory, "purelymask", "config.json"), nil
}

func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}

	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var config Config

	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}

	return config, nil
}

func SaveConfig(path string, config Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}

	directory := filepath.Dir(path)

	err = os.MkdirAll(directory, configDirectoryMode)
	if err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	// Write a private temporary file, then rename it into place
	temporaryFile, err := os.CreateTemp(directory, "config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary config: %w", err)
	}

	_, writeErr := temporaryFile.Write(data)

	err = errors.Join(writeErr, temporaryFile.Close())
	if err == nil {
		err = os.Rename(temporaryFile.Name(), path)
	}

	if err != nil {
		_ = os.Remove(temporaryFile.Name())

		return fmt.Errorf("write config: %w", err)
	}

	return nil
}
