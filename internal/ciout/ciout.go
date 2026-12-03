// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

// Package ciout talks to the CI platform's log and environment: masking a
// secret so it cannot be printed, and exporting a value to later steps.
package ciout

import (
	"fmt"
	"os"
)

// Mask asks the platform to redact a value from its own logs.
//
// GitHub and Azure DevOps accept a log command for this. GitLab has no runtime
// masking, so there the only protection is that the CLI never prints the value.
func Mask(secret string) {
	if secret == "" {
		return
	}
	switch {
	case os.Getenv("GITHUB_ACTIONS") == "true":
		fmt.Printf("::add-mask::%s\n", secret)
	case os.Getenv("TF_BUILD") == "True" || os.Getenv("TF_BUILD") == "true":
		fmt.Printf("##vso[task.setsecret]%s\n", secret)
	}
}

// ExportEnv makes a value visible to later steps of the same job.
//
// On GitHub it appends to the file named by GITHUB_ENV. Elsewhere there is no
// such mechanism, so the caller prints an eval-able line instead; reporting
// false says the export did not happen.
func ExportEnv(key, value string) (bool, error) {
	path := os.Getenv("GITHUB_ENV")
	if path == "" {
		return false, nil
	}

	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return false, fmt.Errorf("opening GITHUB_ENV: %w", err)
	}
	defer file.Close()

	if _, err := fmt.Fprintf(file, "%s=%s\n", key, value); err != nil {
		return false, fmt.Errorf("writing GITHUB_ENV: %w", err)
	}
	return true, nil
}
