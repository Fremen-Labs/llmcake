# Release Pipeline (ReleaseFlow)

`llmcake` uses **ReleaseFlow (`rflow`)** and GitHub Actions (`.github/workflows/release.yml`) for deterministic, signed, auditable releases, mirroring the Fremen Labs standard established in `Fremen-Labs/elastro`.

## Pipeline Architecture

Every release runs through five strictly ordered stages. **No version bump, GPG signature, tag, or release publication can execute unless all security, test, and container gates pass.**

1. **Security Harness (`security-harness`) — Hard Fail on CRITICAL & HIGH**
   - `scripts/check-deps.sh`: enforces zero third-party Go modules and exact pinned Vue allowlist.
   - `make no-marshal`: enforces zero `json.Marshal` outside tests.
   - `gosec`: Go SAST (0 issues).
   - `govulncheck -mode=binary`: Go binary vulnerability scan.
   - `npm audit --audit-level=high` across both `web/` and `site/`.
   - `gitleaks detect`: repository secret scanning.
   - `trivy fs --severity CRITICAL,HIGH --scanners vuln,secret,misconfig --exit-code 1`.
2. **Comprehensive Test Suite (`test-suite`) — Hard Fail on Any Failure**
   - `make fmt-check vet no-marshal check-deps`.
   - `go test -race -count=1 -timeout 120s ./...`.
   - Vue (`web/`) and React/TypeScript (`site/`) linting, bundle assembly (`scripts/assemble-web.sh`), and Go build.
   - Playwright Chromium E2E test suite (`cd web && npm exec -- playwright test --project=chromium`).
3. **Container Gate (`container-gate`) — Hard Fail on Build, Health, or Image Vulns**
   - Builds the multi-stage scratch `Dockerfile`.
   - Runs a hardened container (`--cap-drop=ALL`, `--read-only`, `no-new-privileges`) and verifies `/llmcake health` (`/v1/health` HTTP 200 `{"ok":true}`).
   - Runs `trivy image --severity CRITICAL,HIGH --scanners vuln,secret,misconfig --exit-code 1`.
4. **ReleaseFlow Bump, Sign & Tag (`releaseflow-bump-sign-tag`)**
   - Builds `rflow` from `mentat-automation/vorsam/ReleaseFlow` via `scripts/install-rflow.sh`.
   - Imports the release GPG key and runs `rflow version bump <patch|minor|major|prerelease> --config release.yaml --branch main`, producing a GPG-signed version commit and GPG-signed annotated tag `vX.Y.Z`, verified with `git tag -v`.
   - Generates the ReleaseFlow manifest (`manifests/releases/release-X.Y.Z.yaml`), compressed CycloneDX SBOM (`security/sbom/*.cdx.json.zst`), and Trivy scan evidence (`security/scans/*.trivy.json.zst`) with `--fail-on CRITICAL,HIGH`.
   - Cross-compiles static binaries (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`) with `-X main.version=vX.Y.Z`, generates `SHA256SUMS.txt`, and GPG-signs `SHA256SUMS.txt.asc`.
5. **Internal & External Release Notes + Publish (`release-notes-and-publish`)**
   - Runs `rflow notes generate` (both `--out-external` and `--out-internal`, with `--ai` when `GEMINI_API_KEY` is configured) and `rflow report --format md`.
   - Renders:
     - **External Release Notes** (`dist/RELEASE_NOTES.md`): user-friendly highlights, quick-install guide, SHA-256 checksums, and supply-chain assurance — published as the GitHub Release body.
     - **Internal Release & Audit Report** (`dist/RELEASE_REPORT.md`): full security gate matrix, test matrix, ReleaseFlow compliance report, commit ledger, and artifact inventory — published to the workflow Job Summary and uploaded as a private workflow artifact.

## Running a Release

1. Go to **Actions → Release via ReleaseFlow → Run workflow**.
2. Choose `bump`: `patch`, `minor`, `major`, or `prerelease`.
3. Optionally check `dry_run: true` to execute every security/test gate and preview both internal and external release notes as workflow artifacts without tagging or publishing.

## Required GitHub Repository Secrets & Variables

| Type | Name | Required | Purpose |
| :--- | :--- | :--- | :--- |
| Secret | `RFLOW_ADO_PAT` | **Yes** | Azure DevOps PAT (Code Read) for `mentat-automation/vorsam/ReleaseFlow` |
| Secret | `GPG_PRIVATE_KEY` | **Yes** | ASCII-armored GPG private key for signed commits, tags, and `SHA256SUMS.txt.asc` |
| Secret | `GPG_KEY_ID` | **Yes** | GPG key ID / fingerprint matching `GPG_PRIVATE_KEY` |
| Secret | `GPG_PASSPHRASE` | If key has passphrase | Passphrase for `GPG_PRIVATE_KEY` |
| Secret | `RELEASE_GITHUB_TOKEN` | Optional | PAT / GitHub App token if `main` branch protection blocks `GITHUB_TOKEN` pushes |
| Secret | `GEMINI_API_KEY` | Optional | Enables `rflow notes generate --ai` for AI-assisted release notes |
| Variable | `RFLOW_AI_PROVIDER` | Optional | Defaults to `gemini` when `GEMINI_API_KEY` is set |
| Variable | `AZURE_KEYVAULT_NAME` | Optional | Pass `--kv` to `rflow version bump` if sourcing GPG keys from Azure Key Vault |

## Local Verification

```bash
# Run the full local security harness
make security-audit

# Preview both external and internal release notes without mutating git
make release-notes-preview
```
