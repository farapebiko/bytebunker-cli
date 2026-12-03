// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"fmt"
	"os"
	"strings"
)

// static reads a token the caller already obtained, from an environment
// variable or a file.
//
// This is what makes the CLI usable on platforms it does not recognize:
// Jenkins, Tekton, Buildkite, CircleCI and anything else that can produce an
// OIDC token for a configured audience.
type static struct {
	slug string
	env  string
	file string
}

func (s static) Name() string { return s.slug }

// NeedsAudience is false: whoever obtained the token already chose its audience.
func (s static) NeedsAudience() bool { return false }

func (s static) IDToken(_ context.Context, _ string) (string, error) {
	if s.file != "" {
		contents, err := os.ReadFile(s.file)
		if err != nil {
			return "", fmt.Errorf("reading the identity token file: %w", err)
		}
		token := strings.TrimSpace(string(contents))
		if token == "" {
			return "", fmt.Errorf("identity token file %s is empty", s.file)
		}
		return token, nil
	}

	token := strings.TrimSpace(os.Getenv(s.env))
	if token == "" {
		return "", fmt.Errorf("%s is empty", s.env)
	}
	return token, nil
}
