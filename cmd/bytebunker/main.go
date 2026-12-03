// Copyright 2026 Farapebiko
// SPDX-License-Identifier: Apache-2.0

// Command bytebunker exchanges a CI platform's OIDC identity token for a
// short-lived ByteBunker registry credential and writes it to a Docker config.
//
// It holds no secret and makes no authorization decision: the ByteBunker API
// verifies the identity token's signature and matches its claims against the
// trust policy an organization owner created.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/farapebiko/bytebunker-cli/internal/cli"
)

// version is overwritten at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, cli.ErrUsage) {
			fmt.Fprint(os.Stderr, cli.Usage)
			os.Exit(2)
		}
		fmt.Fprintf(os.Stderr, "bytebunker: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return cli.ErrUsage
	}

	switch args[0] {
	case "login":
		return cli.Login(args[1:])
	case "version", "--version", "-v":
		fmt.Println(version)
		return nil
	case "help", "--help", "-h":
		fmt.Print(cli.Usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q\n\n%s", args[0], cli.Usage)
	}
}
