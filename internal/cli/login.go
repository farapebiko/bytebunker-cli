// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

// Package cli wires the command-line surface to the login flow.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/farapebiko/bytebunker-cli/internal/ciout"
	"github.com/farapebiko/bytebunker-cli/internal/dockercfg"
	"github.com/farapebiko/bytebunker-cli/internal/exchange"
	"github.com/farapebiko/bytebunker-cli/internal/provider"
)

// ErrUsage asks main to print usage and exit 2.
var ErrUsage = errors.New("usage")

// Usage is the help text for every command.
const Usage = `bytebunker — publish container images from CI without a stored secret

Usage:
  bytebunker login [flags]
  bytebunker version

Flags for login:
  --registry HOST      ByteBunker registry hostname        [BYTEBUNKER_REGISTRY]
  --trust-id UUID      trust policy to evaluate            [BYTEBUNKER_TRUST_ID]
  --audience VALUE     OIDC audience this deployment expects; read from the
                       deployment itself when omitted      [BYTEBUNKER_AUDIENCE]
                       (on Azure this is the Entra application ID)
  --no-discovery       do not read /.well-known/bytebunker-ci
  --api URL            API origin, when it is not the registry host
                                                           [BYTEBUNKER_API]
  --provider NAME      github | gitlab | azure-devops (default: detected)
  --id-token-env NAME  read the identity token from this variable
  --id-token-file PATH read the identity token from this file
  --docker-config DIR  write into DIR/config.json instead of the default
  --export             print "export BYTEBUNKER_IMAGE=…" for eval
  --timeout DURATION   overall deadline (default 1m)

None of these values is a secret. The identity token is minted inside the job
by the CI platform, and the ByteBunker API decides what it may do.
`

// Login obtains an identity token, exchanges it and writes a Docker credential.
func Login(args []string) error {
	flags := flag.NewFlagSet("login", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.Usage = func() { fmt.Fprint(os.Stderr, Usage) }

	registry := flags.String("registry", os.Getenv("BYTEBUNKER_REGISTRY"), "")
	trustID := flags.String("trust-id", os.Getenv("BYTEBUNKER_TRUST_ID"), "")
	audience := flags.String("audience", os.Getenv("BYTEBUNKER_AUDIENCE"), "")
	api := flags.String("api", os.Getenv("BYTEBUNKER_API"), "")
	forced := flags.String("provider", "", "")
	tokenEnv := flags.String("id-token-env", "", "")
	tokenFile := flags.String("id-token-file", "", "")
	dockerConfig := flags.String("docker-config", "", "")
	export := flags.Bool("export", false, "")
	noDiscovery := flags.Bool("no-discovery", false, "")
	timeout := flags.Duration("timeout", time.Minute, "")

	if err := flags.Parse(args); err != nil {
		return ErrUsage
	}

	host := strings.TrimSpace(*registry)
	if host == "" {
		return fmt.Errorf("--registry is required (or set BYTEBUNKER_REGISTRY)")
	}
	if strings.Contains(host, "://") {
		return fmt.Errorf("--registry takes a hostname, not a URL: %s", host)
	}
	if strings.TrimSpace(*trustID) == "" {
		return fmt.Errorf("--trust-id is required (or set BYTEBUNKER_TRUST_ID)")
	}

	source, err := provider.Detect(provider.Options{
		Force:     strings.TrimSpace(*forced),
		TokenEnv:  strings.TrimSpace(*tokenEnv),
		TokenFile: strings.TrimSpace(*tokenFile),
	})
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	baseURL := strings.TrimSpace(*api)
	if baseURL == "" {
		baseURL = "https://" + host
	}
	client := exchange.Client{BaseURL: baseURL}

	// Asking the deployment for its audience keeps one value in one place. It is
	// only a request parameter: the API verifies the token it receives against its
	// own configuration, so a wrong answer here can only fail the exchange.
	wanted := strings.TrimSpace(*audience)
	if !*noDiscovery {
		discovery, err := client.Discover(ctx)
		switch {
		case err != nil && wanted == "" && source.NeedsAudience():
			return fmt.Errorf("%w\nPass --audience, or --no-discovery if this deployment does not publish one", err)
		case err == nil:
			offered, known := discovery.Providers[source.Name()]
			if !known {
				return fmt.Errorf("%s does not have %s enabled; it offers: %s",
					host, source.Name(), offeredNames(discovery))
			}
			client.ExchangePath = offered.Exchange
			if wanted == "" {
				wanted = offered.Audience
			}
		}
	}
	if source.NeedsAudience() && wanted == "" {
		return fmt.Errorf("--audience is required on %s (or set BYTEBUNKER_AUDIENCE)", source.Name())
	}

	identityToken, err := source.IDToken(ctx, wanted)
	if err != nil {
		return err
	}
	ciout.Mask(identityToken)

	credential, err := client.Exchange(ctx, source.Name(), strings.TrimSpace(*trustID), identityToken)
	if err != nil {
		return err
	}
	ciout.Mask(credential.Token)

	configPath, err := dockercfg.Path(strings.TrimSpace(*dockerConfig))
	if err != nil {
		return err
	}
	if err := dockercfg.Store(configPath, host, credential.Username, credential.Token); err != nil {
		return err
	}

	image := host + "/" + credential.ImagePath()
	exported, err := ciout.ExportEnv("BYTEBUNKER_IMAGE", image)
	if err != nil {
		return err
	}
	if *export {
		fmt.Printf("export BYTEBUNKER_IMAGE=%s\n", image)
	}

	fmt.Fprintf(os.Stderr, "Logged in to %s as %s via %s (%s, expires in %ds)\n",
		host, credential.Username, source.Name(), configPath, credential.ExpiresIn)
	fmt.Fprintf(os.Stderr, "Image path: %s\n", image)
	if !exported && !*export {
		fmt.Fprintf(os.Stderr, "Hint: run eval \"$(bytebunker login --export …)\" to set BYTEBUNKER_IMAGE\n")
	}
	return nil
}

// offeredNames lists the providers a deployment advertises, for an error message.
func offeredNames(discovery exchange.Discovery) string {
	if len(discovery.Providers) == 0 {
		return "none"
	}
	names := make([]string, 0, len(discovery.Providers))
	for name := range discovery.Providers {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}
