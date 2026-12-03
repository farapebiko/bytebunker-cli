// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// azureDevOps asks the Azure CLI for an Entra access token.
//
// It must run inside an AzureCLI@2 task, where the task has already signed az
// in as the workload identity service connection.
type azureDevOps struct{}

func (azureDevOps) Name() string { return "azure-devops" }

// NeedsAudience is true: the audience is the resource application's client ID,
// which forms the token scope.
func (azureDevOps) NeedsAudience() bool { return true }

func (azureDevOps) IDToken(ctx context.Context, audience string) (string, error) {
	scope := fmt.Sprintf("api://%s/.default", audience)

	var stdout, stderr bytes.Buffer
	command := exec.CommandContext(ctx, "az", "account", "get-access-token",
		"--scope", scope, "--query", "accessToken", "-o", "tsv")
	command.Stdout = &stdout
	command.Stderr = &stderr

	if err := command.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}
		return "", fmt.Errorf("az could not issue an Entra token for %s (run this inside an AzureCLI@2 task): %s", scope, detail)
	}

	token := strings.TrimSpace(stdout.String())
	if token == "" {
		return "", fmt.Errorf("az returned an empty Entra token for %s", scope)
	}
	return token, nil
}
