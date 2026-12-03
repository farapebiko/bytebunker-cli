// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"fmt"
	"os"
	"strings"
)

// defaultGitLabTokenEnv is the variable name the documented id_tokens block uses.
const defaultGitLabTokenEnv = "BYTEBUNKER_ID_TOKEN"

// gitLab reads the token GitLab already placed in the job's environment.
//
// GitLab mints it from the job's "id_tokens:" block before the script runs, so
// there is no request to make here.
type gitLab struct{}

func (gitLab) Name() string { return "gitlab" }

// NeedsAudience is false because the audience was fixed in the job definition,
// not chosen at run time.
func (gitLab) NeedsAudience() bool { return false }

func (gitLab) IDToken(_ context.Context, _ string) (string, error) {
	token := strings.TrimSpace(os.Getenv(defaultGitLabTokenEnv))
	if token == "" {
		return "", fmt.Errorf("%s is empty: add an id_tokens block to the job that defines it with your ByteBunker audience", defaultGitLabTokenEnv)
	}
	return token, nil
}
