// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

package dockercfg

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreKeepsOtherRegistriesAndSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	seed := `{"credsStore":"osxkeychain","auths":{"other.example.com":{"auth":"a2VlcDptZQ=="}}}`
	if err := os.WriteFile(path, []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Store(path, "registry.example.com", "bytebunker-oidc", "secret"); err != nil {
		t.Fatalf("Store: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		CredsStore string `json:"credsStore"`
		Auths      map[string]struct {
			Auth string `json:"auth"`
		} `json:"auths"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatalf("result is not JSON: %v", err)
	}

	if config.CredsStore != "osxkeychain" {
		t.Errorf("credsStore = %q, want it preserved", config.CredsStore)
	}
	if _, ok := config.Auths["other.example.com"]; !ok {
		t.Error("the unrelated registry entry was dropped")
	}

	decoded, err := base64.StdEncoding.DecodeString(config.Auths["registry.example.com"].Auth)
	if err != nil {
		t.Fatal(err)
	}
	if string(decoded) != "bytebunker-oidc:secret" {
		t.Errorf("auth = %q, want bytebunker-oidc:secret", decoded)
	}
}

func TestStoreCreatesFileWithRestrictivePermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")

	if err := Store(path, "registry.example.com", "u", "p"); err != nil {
		t.Fatalf("Store: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("mode = %o, want 600", mode)
	}
}

func TestPathPrefersOverrideThenEnv(t *testing.T) {
	t.Setenv("DOCKER_CONFIG", "/from/env")

	got, err := Path("/from/flag")
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join("/from/flag", "config.json") {
		t.Errorf("Path(override) = %q", got)
	}

	got, err = Path("")
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join("/from/env", "config.json") {
		t.Errorf("Path(\"\") = %q, want the DOCKER_CONFIG path", got)
	}
}
