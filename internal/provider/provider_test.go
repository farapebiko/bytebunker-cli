// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// clearCI removes every variable detection looks at, so one platform's
// environment cannot leak into another's test.
func clearCI(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"ACTIONS_ID_TOKEN_REQUEST_URL", "ACTIONS_ID_TOKEN_REQUEST_TOKEN",
		"GITLAB_CI", "TF_BUILD",
	} {
		t.Setenv(name, "")
	}
}

func TestDetectPicksPlatformFromEnvironment(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"github", map[string]string{"ACTIONS_ID_TOKEN_REQUEST_URL": "https://example.invalid"}, "github"},
		{"gitlab", map[string]string{"GITLAB_CI": "true"}, "gitlab"},
		{"azure", map[string]string{"TF_BUILD": "True"}, "azure-devops"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			clearCI(t)
			for key, value := range test.env {
				t.Setenv(key, value)
			}

			source, err := Detect(Options{})
			if err != nil {
				t.Fatalf("Detect: %v", err)
			}
			if source.Name() != test.want {
				t.Errorf("Name() = %q, want %q", source.Name(), test.want)
			}
		})
	}
}

func TestDetectFailsOutsideKnownPlatforms(t *testing.T) {
	clearCI(t)

	_, err := Detect(Options{})
	if err == nil {
		t.Fatal("expected an error with no CI platform present")
	}
	if !strings.Contains(err.Error(), "--id-token-env") {
		t.Errorf("error = %v, want it to name the escape hatch", err)
	}
}

func TestStaticTokenSourceRequiresExplicitProvider(t *testing.T) {
	clearCI(t)

	if _, err := Detect(Options{TokenEnv: "MY_TOKEN"}); err == nil {
		t.Fatal("expected an error without --provider")
	}
}

func TestStaticTokenSourceReadsFile(t *testing.T) {
	clearCI(t)
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte("  file-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	source, err := Detect(Options{Force: "gitlab", TokenFile: path})
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}

	token, err := source.IDToken(context.Background(), "")
	if err != nil {
		t.Fatalf("IDToken: %v", err)
	}
	if token != "file-token" {
		t.Errorf("token = %q, want file-token trimmed", token)
	}
	if source.NeedsAudience() {
		t.Error("a caller-supplied token should not require an audience")
	}
}

func TestGitHubReportsMissingPermission(t *testing.T) {
	clearCI(t)

	_, err := gitHub{}.IDToken(context.Background(), "aud")
	if err == nil {
		t.Fatal("expected an error without the runner's token endpoint")
	}
	if !strings.Contains(err.Error(), "id-token: write") {
		t.Errorf("error = %v, want it to name the missing permission", err)
	}
}

func TestGitLabReportsMissingIDTokenBlock(t *testing.T) {
	clearCI(t)
	t.Setenv(defaultGitLabTokenEnv, "")

	_, err := gitLab{}.IDToken(context.Background(), "")
	if err == nil {
		t.Fatal("expected an error with no token in the environment")
	}
	if !strings.Contains(err.Error(), "id_tokens") {
		t.Errorf("error = %v, want it to name the id_tokens block", err)
	}
}
