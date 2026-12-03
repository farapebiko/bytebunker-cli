// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

package exchange

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func discoveryServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != DiscoveryPath {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

func TestDiscoverReadsAudiencePerProvider(t *testing.T) {
	server := discoveryServer(t, `{"version":1,"registry_username":"bytebunker-oidc",
		"credential_lifetime_seconds":1800,
		"providers":{"github":{"audience":"https://reg.example.com/oidc/github","exchange":"/v1/oidc/github/exchange"}}}`)

	discovery, err := (Client{BaseURL: server.URL}).Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if got := discovery.Providers["github"].Audience; got != "https://reg.example.com/oidc/github" {
		t.Errorf("github audience = %q", got)
	}
	if discovery.CredentialLifetimeSeconds != 1800 {
		t.Errorf("credential lifetime = %d, want 1800", discovery.CredentialLifetimeSeconds)
	}
	if discovery.RegistryUsername != "bytebunker-oidc" {
		t.Errorf("registry username = %q", discovery.RegistryUsername)
	}
}

// A tampered document must not be able to redirect the identity token elsewhere.
func TestDiscoverRejectsOffOriginExchangePath(t *testing.T) {
	for _, path := range []string{"https://attacker.example/steal", "//attacker.example/steal", "v1/relative"} {
		server := discoveryServer(t, `{"version":1,"providers":{"github":{"audience":"a","exchange":"`+path+`"}}}`)
		_, err := (Client{BaseURL: server.URL}).Discover(context.Background())
		if err == nil {
			t.Fatalf("exchange path %q was accepted", path)
		}
		if !strings.Contains(err.Error(), "off-origin") {
			t.Errorf("path %q: error = %v, want it to name the off-origin path", path, err)
		}
	}
}

func TestDiscoverRejectsUnknownVersion(t *testing.T) {
	server := discoveryServer(t, `{"version":2,"providers":{}}`)
	_, err := (Client{BaseURL: server.URL}).Discover(context.Background())
	if err == nil || !strings.Contains(err.Error(), "version 2") {
		t.Fatalf("err = %v, want it to name version 2", err)
	}
}

func TestExchangeUsesDiscoveredPath(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"token":"t","username":"bytebunker-oidc","expires_in":1800,"repository":"a/b/c"}`))
	}))
	defer server.Close()

	_, err := (Client{BaseURL: server.URL, ExchangePath: "/v2/ci/github/exchange"}).
		Exchange(context.Background(), "github", "trust", "id-token")
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}
	if gotPath != "/v2/ci/github/exchange" {
		t.Errorf("path = %q, want the discovered path", gotPath)
	}
}
