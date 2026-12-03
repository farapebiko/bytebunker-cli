// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

// Package exchange posts a CI identity token to the ByteBunker API and returns
// the short-lived registry credential it issues.
//
// The credential it returns carries no grants. Docker uses it to request a
// scoped token per repository and action, and the API re-reads the trust policy
// on every one of those requests, so revoking a policy takes effect at once.
package exchange

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// maxResponseBytes bounds what the CLI will read from the API.
const maxResponseBytes = 1 << 20

// Credential is the API's exchange response.
type Credential struct {
	// Token is the Docker password. It is a secret for the few minutes it lives.
	Token string `json:"token"`
	// Username is the fixed workload user the registry token endpoint recognizes.
	Username string `json:"username"`
	// ExpiresIn is the credential's remaining lifetime in seconds.
	ExpiresIn int `json:"expires_in"`
	// Repository is set for a repository-scoped trust: "org/registry/name".
	Repository string `json:"repository"`
	// Registry is set for a registry-scoped trust: "org/registry".
	Registry string `json:"registry"`
}

// ImagePath returns the path the trust policy grants, without the registry host.
//
// A registry-scoped trust names only "org/registry", so the caller appends the
// repository name itself.
func (c Credential) ImagePath() string {
	if c.Repository != "" {
		return c.Repository
	}
	return c.Registry
}

// Client calls one ByteBunker deployment.
type Client struct {
	// BaseURL is the API origin, for example https://registry.example.com.
	BaseURL string
	// ExchangePath overrides the default exchange path. It is origin-relative and
	// normally comes from the deployment's own discovery document, so a newer
	// server can move the endpoint without a CLI release.
	ExchangePath string
	// HTTP is optional; a 30-second client is used when it is nil.
	HTTP *http.Client
}

// Exchange trades an identity token for a registry credential.
//
// The identity token is sent as the bearer: it is the only authentication this
// endpoint accepts, and the trust policy ID alone proves nothing.
func (c Client) Exchange(ctx context.Context, provider, trustPolicyID, identityToken string) (Credential, error) {
	body, err := json.Marshal(map[string]string{"trustPolicyId": trustPolicyID})
	if err != nil {
		return Credential{}, err
	}

	path := c.ExchangePath
	if path == "" {
		path = fmt.Sprintf("/v1/oidc/%s/exchange", provider)
	}
	endpoint := strings.TrimRight(c.BaseURL, "/") + path
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return Credential{}, err
	}
	request.Header.Set("Authorization", "Bearer "+identityToken)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	response, err := client.Do(request)
	if err != nil {
		return Credential{}, fmt.Errorf("calling %s: %w", endpoint, err)
	}
	defer response.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return Credential{}, fmt.Errorf("reading the exchange response: %w", err)
	}

	if response.StatusCode != http.StatusOK {
		return Credential{}, fmt.Errorf("%s refused the exchange: HTTP %d: %s",
			endpoint, response.StatusCode, apiMessage(payload))
	}

	var credential Credential
	if err := json.Unmarshal(payload, &credential); err != nil {
		return Credential{}, fmt.Errorf("the exchange response was not readable JSON: %w", err)
	}
	if credential.Token == "" || credential.Username == "" {
		return Credential{}, fmt.Errorf("the exchange response was missing a credential")
	}
	return credential, nil
}

// apiMessage pulls a human message out of an error body, falling back to a
// truncated copy of the body itself.
func apiMessage(payload []byte) string {
	var parsed struct {
		Message any    `json:"message"`
		Code    string `json:"code"`
	}
	if err := json.Unmarshal(payload, &parsed); err == nil {
		switch message := parsed.Message.(type) {
		case string:
			if message != "" {
				return message
			}
		case []any:
			if len(message) > 0 {
				parts := make([]string, 0, len(message))
				for _, item := range message {
					parts = append(parts, fmt.Sprint(item))
				}
				return strings.Join(parts, "; ")
			}
		}
		if parsed.Code != "" {
			return parsed.Code
		}
	}

	text := strings.TrimSpace(string(payload))
	if len(text) > 240 {
		text = text[:240] + "…"
	}
	if text == "" {
		return "no response body"
	}
	return text
}
