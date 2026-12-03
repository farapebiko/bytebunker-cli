// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

package exchange

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExchangeSendsIdentityTokenAsBearer(t *testing.T) {
	var gotPath, gotAuth string
	var gotBody map[string]string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"reg-jwt","username":"bytebunker-oidc","expires_in":240,"repository":"acme/releases/app"}`))
	}))
	defer server.Close()

	credential, err := Client{BaseURL: server.URL}.
		Exchange(context.Background(), "github", "trust-uuid", "id-token")
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}

	if gotPath != "/v1/oidc/github/exchange" {
		t.Errorf("path = %q, want /v1/oidc/github/exchange", gotPath)
	}
	if gotAuth != "Bearer id-token" {
		t.Errorf("Authorization = %q, want Bearer id-token", gotAuth)
	}
	if gotBody["trustPolicyId"] != "trust-uuid" {
		t.Errorf("trustPolicyId = %q, want trust-uuid", gotBody["trustPolicyId"])
	}
	if credential.Token != "reg-jwt" || credential.Username != "bytebunker-oidc" {
		t.Errorf("credential = %+v", credential)
	}
	if got := credential.ImagePath(); got != "acme/releases/app" {
		t.Errorf("ImagePath() = %q, want acme/releases/app", got)
	}
}

func TestExchangeSurfacesAPIMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"OIDC workload is not trusted"}`))
	}))
	defer server.Close()

	_, err := Client{BaseURL: server.URL}.
		Exchange(context.Background(), "github", "trust-uuid", "id-token")
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "OIDC workload is not trusted") {
		t.Errorf("error = %v, want the API message", err)
	}
	if !strings.Contains(err.Error(), "403") {
		t.Errorf("error = %v, want the status code", err)
	}
}

func TestImagePathFallsBackToRegistryScope(t *testing.T) {
	credential := Credential{Registry: "acme/releases"}
	if got := credential.ImagePath(); got != "acme/releases" {
		t.Errorf("ImagePath() = %q, want acme/releases", got)
	}
}

func TestExchangeRejectsCredentiallessResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"repository":"acme/releases/app"}`))
	}))
	defer server.Close()

	if _, err := (Client{BaseURL: server.URL}).
		Exchange(context.Background(), "github", "t", "id"); err == nil {
		t.Fatal("expected an error when the response carries no credential")
	}
}
