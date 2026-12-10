# bytebunker CLI

Publish container images to a [ByteBunker](https://github.com/farapebiko) registry from CI **without storing a secret anywhere**.

```yaml
- uses: farapebiko/bytebunker-login-action@v1
  with:
    registry: registry.example.com
    trust-id: ${{ vars.BYTEBUNKER_TRUST_ID }}
```

## How it works

Your pipeline never holds a registry password. Instead:

1. The CI platform mints a short-lived **identity token** describing the job — which repository, which branch, which workflow. It is signed with the platform's key, so nothing inside the job can alter it.
2. `bytebunker login` posts that token to the ByteBunker API. The token is single-use: the exchange consumes it, so one captured from a log cannot be redeemed again.
3. The API verifies the signature against the platform's published keys, then matches the token's claims against a **trust policy** an organization owner created. Wrong repository or wrong branch, and the request is refused.
4. On a match the API returns a login credential, which the CLI writes to your Docker config. That credential grants nothing by itself: Docker exchanges it for a five-minute token per repository and action, and the API re-checks the trust policy every time.

**This CLI holds no secret and makes no security decision.** It asks its own platform for a token and forwards it. Every check happens server-side, and the API re-reads the trust policy on every registry token request, so revoking a policy takes effect immediately. That is why it is safe for this code to be public: replacing it with something malicious gains nothing, because it cannot forge a token the platform signed.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/farapebiko/bytebunker-cli/main/install.sh | sh
```

Or take the binary from the image, which needs no shell in the target:

```dockerfile
COPY --from=bytebunker/cli:1 /bytebunker /usr/local/bin/bytebunker
```

Or build from source with Go 1.23 or newer:

```sh
go install github.com/farapebiko/bytebunker-cli/cmd/bytebunker@latest
```

Every release carries `checksums.txt` signed with keyless [cosign](https://docs.sigstore.dev/). `install.sh` always verifies the checksum and refuses to install without a SHA-256 tool present.

## Configure

Two values, **neither of them secret**. Put them in ordinary CI variables, not secrets.

| Value | Flag | Environment |
| --- | --- | --- |
| Registry hostname | `--registry` | `BYTEBUNKER_REGISTRY` |
| Trust policy ID | `--trust-id` | `BYTEBUNKER_TRUST_ID` |

The trust policy ID names which rule the server evaluates. On its own it authorizes nothing.

The OIDC audience is read from the deployment itself, at
`https://<registry>/.well-known/bytebunker-ci`. Pass `--audience` to override it, or
`--no-discovery` to skip the lookup. Overriding never widens anything: the audience
only shapes the token the CLI requests, and the API checks what it receives against
its own configuration. A discovered exchange path must be origin-relative, so a
tampered document cannot redirect your identity token to another host.

## GitHub Actions

`permissions: id-token: write` is required — without it GitHub will not mint a token.

Use the action, which installs the CLI and runs `login` for you:

```yaml
permissions:
  contents: read
  id-token: write

steps:
  - uses: actions/checkout@v5
  - uses: farapebiko/bytebunker-login-action@v1
    with:
      registry: ${{ vars.BYTEBUNKER_REGISTRY }}
      trust-id: ${{ vars.BYTEBUNKER_TRUST_ID }}
  - uses: docker/build-push-action@v6
    with:
      push: true
      tags: ${{ env.BYTEBUNKER_IMAGE }}:${{ github.sha }}
```

Or call the CLI yourself, if it is already on the runner:

```yaml
  - run: bytebunker login
    env:
      BYTEBUNKER_REGISTRY: ${{ vars.BYTEBUNKER_REGISTRY }}
      BYTEBUNKER_TRUST_ID: ${{ vars.BYTEBUNKER_TRUST_ID }}
```

Either way `BYTEBUNKER_IMAGE` is exported to later steps through `GITHUB_ENV`, and the credential is masked from the log.

## GitLab CI

GitLab hands the token to the job through `id_tokens:`, so no request is made and the CLI cannot influence the audience. GitLab is therefore the one platform where the audience still has to be written into the job, as a plain CI variable; discovery cannot help, because GitLab mints the token before the CLI runs.

```yaml
publish:
  image: bytebunker/docker:28
  services: [docker:28-dind]
  id_tokens:
    BYTEBUNKER_ID_TOKEN:
      aud: $BYTEBUNKER_AUDIENCE
  script:
    - eval "$(bytebunker login --export)"
    - docker build -t "$BYTEBUNKER_IMAGE:$CI_COMMIT_SHA" .
    - docker push "$BYTEBUNKER_IMAGE:$CI_COMMIT_SHA"
```

GitLab has no runtime log masking, so the CLI never prints the credential.

## Azure DevOps

Run inside `AzureCLI@2`, where `az` is already signed in as the workload identity service connection. The audience is the resource application's client ID, which the CLI reads from the deployment unless you pass `--audience`.

```yaml
- task: AzureCLI@2
  inputs:
    azureSubscription: ByteBunker-Publish-WIF
    scriptType: bash
    scriptLocation: inlineScript
    inlineScript: |
      eval "$(bytebunker login --export)"
      docker build -t "$BYTEBUNKER_IMAGE:$BUILD_SOURCEVERSION" .
      docker push "$BYTEBUNKER_IMAGE:$BUILD_SOURCEVERSION"
```

## Any other platform

If your CI can produce an OIDC token for a configured audience, pass it in and name the provider whose rules the server should apply:

```sh
bytebunker login --provider github --id-token-file /tmp/token
bytebunker login --provider gitlab --id-token-env MY_OIDC_TOKEN
```

This covers Jenkins, Tekton, Buildkite, CircleCI and anything else with OIDC support.

## Reference

```
bytebunker login [flags]

  --registry HOST       ByteBunker registry hostname
  --trust-id UUID       trust policy to evaluate
  --audience VALUE      OIDC audience, when not read from the deployment
  --no-discovery        do not read /.well-known/bytebunker-ci
  --api URL             API origin, when it is not the registry host
  --provider NAME       github | gitlab | azure-devops (default: detected)
  --id-token-env NAME   read the identity token from this variable
  --id-token-file PATH  read the identity token from this file
  --docker-config DIR   write into DIR/config.json instead of the default
  --export              print "export BYTEBUNKER_IMAGE=…" for eval
  --timeout DURATION    overall deadline (default 1m)
```

## Status

Early. `login` works on the three detected platforms and on any platform through `--id-token-file`.

Planned:

- **`docker-credential-bytebunker` mode.** The same binary as a Docker credential helper, so credentials are minted per request, and it works with BuildKit, kaniko, buildah, podman, skopeo and crane without a per-platform wrapper.

## Development

```sh
make check     # vet, tests, formatting
make build
```

No third-party dependencies, by design: a credential helper is invoked on every registry request, so startup cost and supply-chain surface both matter.

## License

[Apache License 2.0](LICENSE). See [NOTICE](NOTICE).
