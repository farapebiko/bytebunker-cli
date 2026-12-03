// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DiscoveryPath is the well-known document every deployment serves at its root.
const DiscoveryPath = "/.well-known/bytebunker-ci"

// ProviderConfig is one CI platform's entry in the discovery document.
type ProviderConfig struct {
	// Audience is the value this deployment expects in an identity token. It is
	// a public identifier, not a secret.
	Audience string `json:"audience"`
	// Exchange is the path the identity token is posted to, origin-relative.
	Exchange string `json:"exchange"`
}

// Discovery is what a deployment publishes about its CI exchange.
//
// Nothing here is trusted as an authorization decision. The audience only tells
// the CLI what to ask its platform for; the API still verifies every token
// against its own configuration, so a tampered document can cause a failed
// exchange but never a wider one.
type Discovery struct {
	Version                   int                       `json:"version"`
	Providers                 map[string]ProviderConfig `json:"providers"`
	RegistryUsername          string                    `json:"registry_username"`
	CredentialLifetimeSeconds int                       `json:"credential_lifetime_seconds"`
}

// Discover reads the deployment's well-known CI document.
func (c Client) Discover(ctx context.Context) (Discovery, error) {
	endpoint := strings.TrimRight(c.BaseURL, "/") + DiscoveryPath
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Discovery{}, err
	}
	request.Header.Set("Accept", "application/json")

	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	response, err := client.Do(request)
	if err != nil {
		return Discovery{}, fmt.Errorf("calling %s: %w", endpoint, err)
	}
	defer response.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return Discovery{}, fmt.Errorf("reading %s: %w", endpoint, err)
	}
	if response.StatusCode != http.StatusOK {
		return Discovery{}, fmt.Errorf("%s returned HTTP %d: %s", endpoint, response.StatusCode, apiMessage(payload))
	}

	var discovery Discovery
	if err := json.Unmarshal(payload, &discovery); err != nil {
		return Discovery{}, fmt.Errorf("%s was not readable JSON: %w", endpoint, err)
	}
	if discovery.Version != 1 {
		return Discovery{}, fmt.Errorf("%s advertises version %d, which this release does not understand",
			endpoint, discovery.Version)
	}
	for name, config := range discovery.Providers {
		// A discovered path stays on the API origin. Without this check a tampered
		// document could send the identity token to a host of the attacker's choosing.
		if !strings.HasPrefix(config.Exchange, "/") || strings.HasPrefix(config.Exchange, "//") ||
			strings.Contains(config.Exchange, "://") {
			return Discovery{}, fmt.Errorf("%s offered %s an off-origin exchange path: %s",
				endpoint, name, config.Exchange)
		}
	}
	return discovery, nil
}
