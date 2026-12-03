// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// gitHub obtains a token from the Actions runner's local token service.
//
// The workflow must grant "permissions: id-token: write"; without it GitHub
// does not set the request URL and detection fails with a clear message.
type gitHub struct{}

func (gitHub) Name() string { return "github" }

func (gitHub) NeedsAudience() bool { return true }

func (gitHub) IDToken(ctx context.Context, audience string) (string, error) {
	endpoint := os.Getenv("ACTIONS_ID_TOKEN_REQUEST_URL")
	bearer := os.Getenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN")
	if endpoint == "" || bearer == "" {
		return "", fmt.Errorf("GitHub did not provide an identity-token endpoint: add \"permissions: id-token: write\" to the job")
	}

	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("GitHub identity-token endpoint is not a URL: %w", err)
	}
	query := parsed.Query()
	query.Set("audience", audience)
	parsed.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Authorization", "Bearer "+bearer)
	request.Header.Set("Accept", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("requesting a GitHub identity token: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("reading the GitHub identity token: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub refused the identity-token request: HTTP %d", response.StatusCode)
	}

	var payload struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", fmt.Errorf("GitHub returned an unreadable identity token: %w", err)
	}
	token := strings.TrimSpace(payload.Value)
	if token == "" {
		return "", fmt.Errorf("GitHub returned an empty identity token")
	}
	return token, nil
}
