// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

// Package provider obtains an OIDC identity token from the CI platform the
// process is running on. This is the only platform-specific code in the CLI.
//
// Every provider asks its own platform for the token. None of them contacts
// ByteBunker, and none of them inspects or validates the token: it is an opaque
// string that only the ByteBunker API verifies.
package provider

import (
	"context"
	"fmt"
	"os"
)

// Provider knows how to obtain an identity token on one CI platform.
type Provider interface {
	// Name is the ByteBunker provider slug, used in the exchange URL path.
	Name() string
	// NeedsAudience reports whether IDToken requires a non-empty audience.
	NeedsAudience() bool
	// IDToken returns the platform-signed identity token for this job.
	IDToken(ctx context.Context, audience string) (string, error)
}

// Options configures detection and the explicit escape hatches that let the
// CLI work on platforms it does not recognize.
type Options struct {
	// Force selects a provider slug explicitly instead of detecting one.
	Force string
	// TokenEnv names an environment variable already holding the token.
	TokenEnv string
	// TokenFile names a file already holding the token.
	TokenFile string
}

// Detect returns the provider for the current environment.
//
// An explicit token source wins over detection, so a platform this CLI has
// never heard of still works as long as it can produce an OIDC token.
func Detect(opts Options) (Provider, error) {
	if opts.TokenFile != "" || opts.TokenEnv != "" {
		if opts.Force == "" {
			return nil, fmt.Errorf("--provider is required with --id-token-env or --id-token-file")
		}
		return static{slug: opts.Force, env: opts.TokenEnv, file: opts.TokenFile}, nil
	}

	switch opts.Force {
	case "":
	case "github":
		return gitHub{}, nil
	case "gitlab":
		return gitLab{}, nil
	case "azure-devops":
		return azureDevOps{}, nil
	default:
		return nil, fmt.Errorf("unknown provider %q (github, gitlab, azure-devops)", opts.Force)
	}

	switch {
	case os.Getenv("ACTIONS_ID_TOKEN_REQUEST_URL") != "":
		return gitHub{}, nil
	case os.Getenv("GITLAB_CI") == "true":
		return gitLab{}, nil
	case os.Getenv("TF_BUILD") == "True" || os.Getenv("TF_BUILD") == "true":
		return azureDevOps{}, nil
	}

	return nil, fmt.Errorf("no supported CI platform detected: pass --provider with --id-token-env or --id-token-file")
}
