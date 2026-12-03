// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

// Package dockercfg writes registry credentials into a Docker config file.
package dockercfg

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Path returns the config file the Docker CLI will read, honouring
// DOCKER_CONFIG the same way Docker itself does.
func Path(override string) (string, error) {
	if override != "" {
		return filepath.Join(override, "config.json"), nil
	}
	if dir := os.Getenv("DOCKER_CONFIG"); dir != "" {
		return filepath.Join(dir, "config.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locating the home directory for the Docker config: %w", err)
	}
	return filepath.Join(home, ".docker", "config.json"), nil
}

// Store adds one registry's credentials to the config at path, keeping every
// other entry and every unrelated setting in the file.
//
// The file is written 0600 because it holds a usable credential.
func Store(path, registry, username, password string) error {
	config := map[string]any{}

	existing, err := os.ReadFile(path)
	switch {
	case err == nil:
		if len(existing) > 0 {
			if err := json.Unmarshal(existing, &config); err != nil {
				return fmt.Errorf("%s is not readable JSON: %w", path, err)
			}
		}
	case !os.IsNotExist(err):
		return fmt.Errorf("reading %s: %w", path, err)
	}

	auths, ok := config["auths"].(map[string]any)
	if !ok {
		auths = map[string]any{}
	}
	auths[registry] = map[string]any{
		"auth": base64.StdEncoding.EncodeToString([]byte(username + ":" + password)),
	}
	config["auths"] = auths

	encoded, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("creating the Docker config directory: %w", err)
	}
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}
