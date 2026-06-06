# Security policy

## Supported versions

| Version | Supported |
|---------|-----------|
| `main`  | Yes       |
| Tags    | Latest release only |

## Reporting a vulnerability

**Do not** open public GitHub issues for security-sensitive reports.

Use one of:

1. **[GitHub Security Advisories](https://github.com/taito-project/taito/security/advisories/new)** (preferred)
2. Email **hello@zimmermann-lars.de** with description, impact, reproduction steps, and affected versions

You should receive an acknowledgment within a few business days. We will coordinate disclosure
and a fix release when appropriate.

## Threat model (summary)

taito is a CLI that:

- **Downloads** skill/agent bundles from GitHub and OCI registries configured by the user
- **Writes** extracted files into tool-specific directories (Cursor, Claude, etc.)
- **Stores** registry credentials locally after `taito login`

Risks to consider:

- Only install skills from trusted sources and registries
- Registry tokens and GitHub credentials live on disk — protect the config/cache directory
- Corporate users should review `KNOWN_LIMITS.md` for GitHub API rate limits and update-check behavior

## Supply chain (releases)

Tagged releases (`.github/workflows/release.yaml`) produce:

- **Platform binaries** — `taito-{linux,darwin}-{amd64,arm64}`
- **Linux packages** — `.deb`, `.rpm`, `.apk` when built in CI
- **Checksums** — `checksums.txt` (`sha256sum` manifest)
- **cosign** keyless signatures — `*.sigstore.json` bundles alongside release assets

Verify a release artifact before installing:

```bash
cosign verify-blob --certificate-identity-regexp='.*' \
  --certificate-oidc-issuer='https://token.actions.githubusercontent.com' \
  --bundle taito-linux-amd64.sigstore.json \
  --sha256 "$(sha256sum taito-linux-amd64 | awk '{print $1}')" \
  taito-linux-amd64
```

Prefer tagged GitHub Release assets over unverified copies.

## Static analysis and scanning

- **golangci-lint** — every push/PR (`.github/workflows/go-test.yml`)
- **govulncheck** — known Go CVEs in imported packages, every push/PR (`.github/workflows/go-test.yml` job **vulncheck**)
- **CodeQL** — Go SAST on push/PR and weekly (`.github/workflows/codeql.yaml`)
- **OpenSSF Scorecard** — weekly analysis (`.github/workflows/scorecard.yaml`)
- **Dependabot** — dependency and GitHub Actions updates (`.github/dependabot.yml`)
- **Native Go fuzz** — `ParseSemver`, `TagFromReference` in CI (`.github/workflows/fuzz.yaml`)

Run locally:

```bash
go test ./...
golangci-lint run ./...
just vulncheck
go test -run=^$ -fuzz=FuzzParseSemver -fuzztime=10s ./internal/update/...
```

## OpenSSF Scorecard

Supply-chain posture is tracked via the [OpenSSF Scorecard](https://securityscorecards.dev/viewer/?uri=github.com/taito-project/taito)
badge in `README.md`.
