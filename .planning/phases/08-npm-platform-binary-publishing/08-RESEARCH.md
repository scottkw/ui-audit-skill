# Phase 8: npm Platform Binary Publishing - Research

**Researched:** 2026-03-27
**Domain:** GitHub Actions CI / npm platform package publishing / GoReleaser binary distribution
**Confidence:** HIGH

## Summary

Phase 8 closes the one remaining NPM-04 gap identified in the v1.0 milestone audit: the `release.yml` `npm-publish` job never copies GoReleaser-built binaries into `npm/platforms/*/bin/` and never publishes the four platform sub-packages. The JS shim logic is correct, the platform sub-package `package.json` manifests are correct, and the main package's `optionalDependencies` wiring is correct — but all four platform sub-packages are absent from the npm registry, so `require.resolve('@scottkw/ui-audit-darwin-arm64/bin/ui-audit')` throws at runtime for every user.

The fix requires two additions to `release.yml`:

1. **Binary copy step** — after GoReleaser uploads release archives to GitHub Releases, download each archive (via `gh release download`), extract the binary, and place it into `npm/platforms/{platform}/bin/`.
2. **Platform publish step** — publish all four platform sub-packages (`npm publish --access public`) before publishing the main package (ordering matters: the main package's `optionalDependencies` must resolve to packages that already exist on the registry).

The GoReleaser archive name template in `.goreleaser.yaml` uses `title .Os` (capitalized) and `x86_64` for amd64, so the archive filenames are deterministic and can be downloaded by exact name from the same tagged release.

**Primary recommendation:** Extend the existing `npm-publish` CI job to (1) download GoReleaser release archives from the same tag, (2) extract and place binaries into `npm/platforms/*/bin/`, (3) publish all four platform sub-packages, then (4) publish the main package. No new secrets, no new tools — `gh` CLI is available in `ubuntu-latest` runners and `GITHUB_TOKEN` is already in scope.

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| NPM-04 | npm `bin` entry wraps Go binary for standalone CLI usage via npx | The JS shim (`npm/bin/ui-audit`) and PLATFORMS map already exist and are correct. Gap is purely in CI: platform sub-packages are never populated with binaries and never published. Fix is entirely in `release.yml`. |
</phase_requirements>

## Standard Stack

### Core (already in place)

| Library/Tool | Version | Purpose | Why Standard |
|---|---|---|---|
| `goreleaser/goreleaser-action` | `@v7` | GoReleaser CI integration | Already in release.yml; produces release archives |
| `actions/checkout` | `@v4` | Repo checkout | Standard; already in both jobs |
| `actions/setup-node` | `@v4` | Node.js environment for npm publish | Already in npm-publish job |
| `gh` CLI | pre-installed on ubuntu-latest | Download release assets from current tag | Available without install step |

### No New Dependencies

Phase 8 is a pure CI workflow change. All required tools are already present:
- `gh` CLI: pre-installed on all `ubuntu-latest` GitHub Actions runners
- `tar` / `unzip`: pre-installed on `ubuntu-latest`
- `npm`: available after `actions/setup-node`
- `GITHUB_TOKEN`: already in scope from goreleaser job

**Installation:** None required.

## Architecture Patterns

### How the Complete Binary Flow Works

```
git tag v1.x.x
    |
    v
goreleaser job (ubuntu-latest)
    |-- Builds 4 binaries (darwin arm64, darwin amd64, linux amd64, windows amd64)
    |-- Packages as: ui-audit_Darwin_arm64.tar.gz
    |                ui-audit_Darwin_x86_64.tar.gz
    |                ui-audit_Linux_x86_64.tar.gz
    |                ui-audit_Windows_x86_64.zip
    |-- Uploads archives to GitHub Release (same tag)
    |
    v
npm-publish job (needs: goreleaser)
    |-- Checkout repo
    |-- gh release download --tag v1.x.x --pattern "ui-audit_*.{tar.gz,zip}"
    |-- Extract each archive -> place binary in npm/platforms/{platform}/bin/
    |-- npm publish (each platform sub-package) --access public
    |-- Populate npm/assets/ (existing step)
    |-- npm publish (main package) --access public
    |
    v
Users run: npx @scottkw/ui-audit run --help
    |-- npm install resolves @scottkw/ui-audit-darwin-arm64 (optionalDependency)
    |-- JS shim calls require.resolve('@scottkw/ui-audit-darwin-arm64/bin/ui-audit')
    |-- execFileSync(binaryPath, args) -> Go CLI
```

### GoReleaser Archive Naming (this project)

The `.goreleaser.yaml` `name_template` is:
```yaml
name_template: >-
  {{ .ProjectName }}_
  {{- title .Os }}_
  {{- if eq .Arch "amd64" }}x86_64
  {{- else }}{{ .Arch }}{{ end }}
```

This produces (for `ProjectName = ui-audit`):

| Platform | Archive Filename | Format |
|---|---|---|
| darwin arm64 | `ui-audit_Darwin_arm64.tar.gz` | tar.gz |
| darwin amd64 | `ui-audit_Darwin_x86_64.tar.gz` | tar.gz |
| linux amd64 | `ui-audit_Linux_x86_64.tar.gz` | tar.gz |
| windows amd64 | `ui-audit_Windows_x86_64.zip` | zip |

Key: `title .Os` capitalizes first letter (`Darwin`, `Linux`, `Windows`). amd64 becomes `x86_64`. arm64 stays `arm64`. Windows uses `.zip` (format_overrides). **All binaries extract to archive root** (`wrap_in_directory` is not set, defaulting to false).

### Pattern 1: gh release download + extract

The `gh` CLI can download specific release assets by tag and glob pattern. Assets are uploaded to the same tag by the preceding goreleaser job.

```yaml
# In npm-publish job, after checkout
- name: Download GoReleaser binaries
  env:
    GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}
  run: |
    # Download all 4 platform archives matching the current tag
    gh release download "${{ github.ref_name }}" \
      --repo "${{ github.repository }}" \
      --pattern "ui-audit_Darwin_arm64.tar.gz" \
      --pattern "ui-audit_Darwin_x86_64.tar.gz" \
      --pattern "ui-audit_Linux_x86_64.tar.gz" \
      --pattern "ui-audit_Windows_x86_64.zip" \
      --dir /tmp/goreleaser-dist

- name: Extract binaries into platform sub-packages
  run: |
    mkdir -p npm/platforms/darwin-arm64/bin
    mkdir -p npm/platforms/darwin-amd64/bin
    mkdir -p npm/platforms/linux-amd64/bin
    mkdir -p npm/platforms/windows-amd64/bin

    tar -xzf /tmp/goreleaser-dist/ui-audit_Darwin_arm64.tar.gz \
      -C /tmp/goreleaser-dist/darwin-arm64 --strip-components=0 ui-audit
    cp /tmp/goreleaser-dist/darwin-arm64/ui-audit npm/platforms/darwin-arm64/bin/ui-audit

    tar -xzf /tmp/goreleaser-dist/ui-audit_Darwin_x86_64.tar.gz \
      -C /tmp/goreleaser-dist/darwin-amd64 --strip-components=0 ui-audit
    cp /tmp/goreleaser-dist/darwin-amd64/ui-audit npm/platforms/darwin-amd64/bin/ui-audit

    tar -xzf /tmp/goreleaser-dist/ui-audit_Linux_x86_64.tar.gz \
      -C /tmp/goreleaser-dist/linux-amd64 --strip-components=0 ui-audit
    cp /tmp/goreleaser-dist/linux-amd64/ui-audit npm/platforms/linux-amd64/bin/ui-audit

    unzip -j /tmp/goreleaser-dist/ui-audit_Windows_x86_64.zip ui-audit.exe \
      -d npm/platforms/windows-amd64/bin/

    chmod +x npm/platforms/darwin-arm64/bin/ui-audit
    chmod +x npm/platforms/darwin-amd64/bin/ui-audit
    chmod +x npm/platforms/linux-amd64/bin/ui-audit

- name: Publish platform sub-packages
  run: |
    cd npm/platforms/darwin-arm64  && npm publish --access public
    cd ../../darwin-amd64          && npm publish --access public
    cd ../../linux-amd64           && npm publish --access public
    cd ../../windows-amd64         && npm publish --access public
  working-directory: npm/platforms/darwin-arm64
  env:
    NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}
```

**Important:** Use separate `cd` commands or `working-directory` per `npm publish` call. `npm publish` uses the `package.json` in the current directory and the `files` array to determine what to include. Each platform sub-package's `files: ["bin/ui-audit"]` (or `bin/ui-audit.exe`) must match the binary just placed.

### Pattern 2: Correct working-directory for npm publish

Each platform sub-package must be published from its own directory. The `working-directory` key in a GitHub Actions step only applies to that single step, so the cleanest approach is separate steps per platform or a shell loop.

```yaml
- name: Publish darwin-arm64
  run: npm publish --access public
  working-directory: npm/platforms/darwin-arm64
  env:
    NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}

- name: Publish darwin-amd64
  run: npm publish --access public
  working-directory: npm/platforms/darwin-amd64
  env:
    NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}

# ... etc for each platform
```

This is verbose but explicit and resistant to path errors. A shell loop is more concise but obscures errors.

### Pattern 3: Publish order (sub-packages BEFORE main)

The main package's `optionalDependencies` must resolve to packages that already exist on the npm registry at the specified version. If the main package is published first, a user who installs immediately after can get the main package but fail to install the platform sub-packages (they don't exist yet). Publish all four platform packages first, then publish the main package.

```yaml
# Step order in npm-publish job:
# 1. Extract binaries (darwin-arm64, darwin-amd64, linux-amd64, windows-amd64)
# 2. Publish darwin-arm64
# 3. Publish darwin-amd64
# 4. Publish linux-amd64
# 5. Publish windows-amd64
# 6. Populate npm/assets/
# 7. Publish main package
```

### Current release.yml Gap (exact diagnosis)

```yaml
# CURRENT (broken):
npm-publish:
  runs-on: ubuntu-latest
  needs: goreleaser
  steps:
    - uses: actions/checkout@v4
    - uses: actions/setup-node@v4
      with:
        node-version: "20"
        registry-url: "https://registry.npmjs.org"
    - name: Populate npm assets   # <-- only copies skill/rule files
      run: |
        mkdir -p npm/assets/...
        cp skills/ui-audit/SKILL.md ...
        # MISSING: download+extract binaries into npm/platforms/*/bin/
        # MISSING: npm publish for each platform sub-package
    - name: Publish to npm
      run: npm publish --access public  # publishes main package only
      working-directory: npm
      env:
        NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}
```

The fix inserts the binary download/extract and 4 platform publishes between the checkout and the existing `Populate npm assets` + main publish steps.

### Anti-Patterns to Avoid

- **Publishing main package first:** Main package's optionalDependencies must resolve at install time. If sub-packages don't exist yet, npm install silently skips them (as optionalDependencies), but the binary path breaks.
- **Hard-coding `$GITHUB_REF_NAME`:** Use `${{ github.ref_name }}` in workflow expressions or `${GITHUB_REF_NAME}` in shell. Both work in ubuntu-latest runners.
- **Forgetting `chmod +x`:** Linux/macOS binaries in npm packages must be executable. npm preserves file permissions from the tarball, but the binary must have the execute bit set before publishing.
- **Wrong Windows binary name:** The `files` field in `npm/platforms/windows-amd64/package.json` is `["bin/ui-audit.exe"]`. The extracted binary from the zip is `ui-audit.exe`. If the name doesn't match, npm publish will include an empty `bin/` directory.
- **`--strip-components` on flat archives:** GoReleaser archives without `wrap_in_directory` extract files to the root. Do not use `--strip-components=1` (that would strip the binary filename itself). Use `--strip-components=0` or omit it (0 is default).
- **Using `actions/upload-artifact` across jobs instead of `gh release download`:** GoReleaser uploads to GitHub Releases directly. Artifacts from the goreleaser job are not available via `actions/download-artifact` in the npm-publish job unless explicitly uploaded with `actions/upload-artifact`. The cleanest approach is to download from GitHub Releases using `gh release download`.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---|---|---|---|
| Downloading release assets | Custom curl + GitHub API calls | `gh release download` | gh CLI handles auth, pagination, error checking; pre-installed on ubuntu-latest |
| Platform sub-package publish ordering | Complex job graph | Sequential steps within one job | Simple and deterministic; no extra job overhead |
| Binary extraction | Custom tar parsing in Node.js | `tar -xzf` / `unzip -j` in bash | Shell tools are available and reliable; no Node script needed |
| Version sync across packages | Separate version-bump step | Read `${GITHUB_REF_NAME}` from the tag | Tag name IS the version; use `jq` to update package.json version fields if needed |

**Key insight:** The entire fix lives in `.github/workflows/release.yml`. No new source files, no new scripts, no new packages. The JS shim, platform package manifests, and main package manifest are all already correct.

## Common Pitfalls

### Pitfall 1: Version mismatch between main and platform packages

**What goes wrong:** Main package declares `"@scottkw/ui-audit-darwin-arm64": "1.0.0"` in optionalDependencies, but the CI publishes platform packages at version `1.2.3`. npm cannot resolve the dependency.

**Why it happens:** Platform sub-package `package.json` files have a hard-coded `"version": "1.0.0"`. When a new release is cut at v1.2.3, the sub-packages are published with the version from their `package.json` (still `1.0.0`), not the git tag version.

**How to avoid:** The plan must include a version-sync step that updates all `package.json` version fields to match the git tag before publishing. Use `jq` in CI:
```bash
VERSION="${GITHUB_REF_NAME#v}"  # strip leading 'v'
jq --arg v "$VERSION" '.version = $v' npm/platforms/darwin-arm64/package.json > /tmp/pkg.json
mv /tmp/pkg.json npm/platforms/darwin-arm64/package.json
# ... repeat for each platform package and main package
```
Or keep `package.json` files at `"version": "0.0.0"` as a placeholder and always update in CI.

**Warning signs:** `npm ERR! 404 Not Found - GET https://registry.npmjs.org/@scottkw/ui-audit-darwin-arm64/-/@scottkw/ui-audit-darwin-arm64-1.2.3.tgz` after a version bump.

### Pitfall 2: GoReleaser archive contains version-stamped directory

**What goes wrong:** If `wrap_in_directory: true` were set, the archive would contain a subdirectory like `ui-audit_Darwin_arm64/ui-audit`. Extracting with `tar -xzf archive.tar.gz ui-audit` would fail (file path is `ui-audit_Darwin_arm64/ui-audit`).

**Why it happens:** GoReleaser's `wrap_in_directory` defaults to `false`, but some configs set it to `true`.

**How to avoid:** The current `.goreleaser.yaml` does NOT set `wrap_in_directory`, so it defaults to false. Archives extract to root. Binary path is simply `ui-audit` (or `ui-audit.exe`). If the archive structure is ever uncertain, run `tar -tzf archive.tar.gz` to inspect before extracting.

**Warning signs:** `tar: ui-audit: Not found in archive` during extraction step.

### Pitfall 3: npm token deprecation (legacy classic tokens)

**What goes wrong:** The `NPM_TOKEN` secret stored in GitHub Actions was created as a classic npm token. As of November 2025, npm revoked all classic tokens. The publish step fails with `401 Unauthorized`.

**Why it happens:** npm deprecated and revoked classic legacy access tokens in November 2025. Only granular access tokens (with expiry) or npm Trusted Publishing (OIDC) now work.

**How to avoid:** The `NPM_TOKEN` secret must be a **granular access token** (not a classic token). Granular tokens now have a maximum 90-day expiry (as of 2025). The repo owner must rotate this secret periodically. The modern alternative is npm Trusted Publishing (OIDC), which requires no stored secret — npm issues short-lived credentials automatically via GitHub OIDC. Consider adopting Trusted Publishing in the release workflow.

**Warning signs:** `npm ERR! code E401` in the publish step. Check token type on npmjs.com → Access Tokens.

### Pitfall 4: `gh release download` fails if release hasn't propagated

**What goes wrong:** The npm-publish job runs immediately after goreleaser completes. In rare cases, GitHub's release API may show the release before all assets are attached. `gh release download` finds the release but some archive files are missing.

**Why it happens:** GitHub Releases asset uploads are asynchronous from the release creation. GoReleaser uploads them all before exiting, but there can be brief propagation delay.

**How to avoid:** `gh release download` with explicit `--pattern` flags will only succeed when all matching files are available. If a pattern doesn't match, it exits non-zero. Since the npm-publish job `needs: goreleaser`, and goreleaser only exits 0 after all uploads complete, this should be reliable. Add `--clobber` to overwrite if the download step is retried.

**Warning signs:** `gh release download: no assets match the pattern` in CI logs.

### Pitfall 5: Wrong `files` field in platform package.json does not include binary

**What goes wrong:** `npm publish` runs from `npm/platforms/linux-amd64/`. The `package.json` has `"files": ["bin/ui-audit"]`. The binary exists at `bin/ui-audit`. But if the binary is placed at `bin/` instead of `bin/ui-audit`, npm includes an empty directory.

**Why it happens:** Extraction command places file at wrong path, or mkdir creates `bin/ui-audit` as a directory instead of a file path.

**How to avoid:** After extraction and before publish, verify: `test -f npm/platforms/linux-amd64/bin/ui-audit && echo "ok"`. Add this assertion to the CI step.

**Warning signs:** Published package installs but `require.resolve('@scottkw/ui-audit-linux-amd64/bin/ui-audit')` fails because the file doesn't exist inside the tarball.

## Code Examples

### Complete npm-publish job (revised release.yml)

```yaml
# Source: derived from official gh CLI docs + GoReleaser archive naming analysis
npm-publish:
  runs-on: ubuntu-latest
  needs: goreleaser
  steps:
    - uses: actions/checkout@v4

    - uses: actions/setup-node@v4
      with:
        node-version: "20"
        registry-url: "https://registry.npmjs.org"

    # Sync version across all package.json files to match the git tag
    - name: Sync package versions
      run: |
        VERSION="${GITHUB_REF_NAME#v}"
        for dir in npm npm/platforms/darwin-arm64 npm/platforms/darwin-amd64 npm/platforms/linux-amd64 npm/platforms/windows-amd64; do
          jq --arg v "$VERSION" '.version = $v' "$dir/package.json" > /tmp/pkg.json
          mv /tmp/pkg.json "$dir/package.json"
        done
        # Also update optionalDependencies version in main package.json
        jq --arg v "$VERSION" '
          .optionalDependencies = (.optionalDependencies | with_entries(.value = $v))
        ' npm/package.json > /tmp/main.json
        mv /tmp/main.json npm/package.json

    # Download GoReleaser-built archives from the current tag's GitHub Release
    - name: Download GoReleaser binaries
      env:
        GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}
      run: |
        mkdir -p /tmp/goreleaser-dist
        gh release download "${{ github.ref_name }}" \
          --repo "${{ github.repository }}" \
          --pattern "ui-audit_Darwin_arm64.tar.gz" \
          --pattern "ui-audit_Darwin_x86_64.tar.gz" \
          --pattern "ui-audit_Linux_x86_64.tar.gz" \
          --pattern "ui-audit_Windows_x86_64.zip" \
          --dir /tmp/goreleaser-dist

    # Extract binaries and place into platform sub-package bin/ directories
    - name: Extract binaries into platform packages
      run: |
        mkdir -p npm/platforms/darwin-arm64/bin
        mkdir -p npm/platforms/darwin-amd64/bin
        mkdir -p npm/platforms/linux-amd64/bin
        mkdir -p npm/platforms/windows-amd64/bin

        tar -xzf /tmp/goreleaser-dist/ui-audit_Darwin_arm64.tar.gz \
          -C npm/platforms/darwin-arm64/bin ui-audit
        tar -xzf /tmp/goreleaser-dist/ui-audit_Darwin_x86_64.tar.gz \
          -C npm/platforms/darwin-amd64/bin ui-audit
        tar -xzf /tmp/goreleaser-dist/ui-audit_Linux_x86_64.tar.gz \
          -C npm/platforms/linux-amd64/bin ui-audit
        unzip -j /tmp/goreleaser-dist/ui-audit_Windows_x86_64.zip \
          ui-audit.exe -d npm/platforms/windows-amd64/bin/

        chmod +x npm/platforms/darwin-arm64/bin/ui-audit
        chmod +x npm/platforms/darwin-amd64/bin/ui-audit
        chmod +x npm/platforms/linux-amd64/bin/ui-audit
        # Windows binary does not need chmod

        # Verify all binaries present before publishing
        test -f npm/platforms/darwin-arm64/bin/ui-audit   || (echo "MISSING darwin-arm64 binary"  && exit 1)
        test -f npm/platforms/darwin-amd64/bin/ui-audit   || (echo "MISSING darwin-amd64 binary"  && exit 1)
        test -f npm/platforms/linux-amd64/bin/ui-audit    || (echo "MISSING linux-amd64 binary"   && exit 1)
        test -f npm/platforms/windows-amd64/bin/ui-audit.exe || (echo "MISSING windows binary"   && exit 1)

    # Publish platform sub-packages FIRST (main package optionalDeps must already exist)
    - name: Publish darwin-arm64
      run: npm publish --access public
      working-directory: npm/platforms/darwin-arm64
      env:
        NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}

    - name: Publish darwin-amd64
      run: npm publish --access public
      working-directory: npm/platforms/darwin-amd64
      env:
        NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}

    - name: Publish linux-amd64
      run: npm publish --access public
      working-directory: npm/platforms/linux-amd64
      env:
        NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}

    - name: Publish windows-amd64
      run: npm publish --access public
      working-directory: npm/platforms/windows-amd64
      env:
        NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}

    # Populate main package assets (existing step, unchanged)
    - name: Populate npm assets
      run: |
        mkdir -p npm/assets/skills/ui-audit
        mkdir -p npm/assets/.cursor/rules
        mkdir -p npm/assets/.windsurf/rules
        mkdir -p npm/assets/.continue/rules
        cp skills/ui-audit/SKILL.md npm/assets/skills/ui-audit/SKILL.md
        cp .cursor/rules/ui-audit.mdc npm/assets/.cursor/rules/ui-audit.mdc
        cp .windsurf/rules/ui-audit.md npm/assets/.windsurf/rules/ui-audit.md
        cp .continue/rules/ui-audit.md npm/assets/.continue/rules/ui-audit.md
        cp AGENTS.md npm/assets/AGENTS.md

    # Publish main package LAST
    - name: Publish main package
      run: npm publish --access public
      working-directory: npm
      env:
        NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}
```

### Version sync with jq (extracting tag version)

```bash
# Source: standard shell pattern for stripping v-prefix from git tags
# GITHUB_REF_NAME = "v1.0.0" -> VERSION = "1.0.0"
VERSION="${GITHUB_REF_NAME#v}"

# Update a single package.json version field
jq --arg v "$VERSION" '.version = $v' package.json > /tmp/pkg.json && mv /tmp/pkg.json package.json
```

`jq` is pre-installed on `ubuntu-latest` runners. This is the standard approach for syncing versions across multiple `package.json` files in CI without committing back to the repo.

### Binary presence verification before publish

```bash
# Fail-fast assertion — prevents publishing an empty bin/ directory
test -f npm/platforms/linux-amd64/bin/ui-audit \
  || (echo "ERROR: linux-amd64 binary missing from npm/platforms/linux-amd64/bin/" && exit 1)
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|---|---|---|---|
| npm classic/legacy tokens | Granular access tokens (max 90-day expiry) | November 2025 | NPM_TOKEN secret must be a granular token; requires periodic rotation |
| `postinstall` script to download binary | `optionalDependencies` per-platform packages | ~2021 (esbuild), now standard | No download at install time; binary pre-bundled in sub-package |
| Manual artifact download via `curl` + GitHub API | `gh release download --pattern` | 2022+ | Simpler, handles auth automatically |

**Deprecated:**
- npm classic tokens: Revoked November 2025. Any `NPM_TOKEN` secret created before Phase 6 execution must be recreated as a granular token.
- `postinstall` scripts for binary distribution: Blocked by Bun/pnpm by default; explicit out-of-scope in REQUIREMENTS.md.

## Open Questions

1. **npm token status**
   - What we know: Phase 6 listed NPM_TOKEN as a required GitHub Actions secret. npm revoked classic tokens in November 2025.
   - What's unclear: Whether the token stored in the repo was created before or after November 2025 (Phase 6 completed 2026-03-26, so it should be a granular token).
   - Recommendation: Document in plan that the NPM_TOKEN must be a granular access token, and note the 90-day max expiry requires periodic rotation.

2. **Version pinning in optionalDependencies**
   - What we know: All platform sub-packages currently have `"version": "1.0.0"` in their `package.json`. The main `package.json` references `"1.0.0"` for all optionalDependencies.
   - What's unclear: Whether the plan should version-sync all package.json files on every release (recommended) or keep them all at `1.0.0` and treat 1.0.0 as both the code version and the npm tag.
   - Recommendation: Add a version-sync step in CI that sets all package.json versions to the git tag version. This is the standard pattern (esbuild, Biome, etc.) and avoids confusion.

3. **GoReleaser archive binary path (flat vs directory)**
   - What we know: `.goreleaser.yaml` does not set `wrap_in_directory`, which defaults to false. Archives should extract to root.
   - What's unclear: Cannot verify 100% without a live build. The `tar -xzf archive.tar.gz -C dest/ ui-audit` command (extracting a specific file) will fail if the binary is inside a subdirectory.
   - Recommendation: Add `tar -tzf` inspection in the CI step (or verify with a `goreleaser release --snapshot` locally) before finalizing. If `wrap_in_directory` is true, the extraction command needs `--strip-components=1`.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|---|---|---|---|---|
| `gh` CLI | Download release assets | ✓ | pre-installed ubuntu-latest | `curl` + GitHub API (more complex) |
| `tar` | Extract .tar.gz archives | ✓ | pre-installed ubuntu-latest | — |
| `unzip` | Extract .zip (Windows binary) | ✓ | pre-installed ubuntu-latest | — |
| `jq` | Version sync in package.json | ✓ | pre-installed ubuntu-latest | `node -e` inline JS |
| `npm` | Publish packages | ✓ | via actions/setup-node@v4 | — |
| `NPM_TOKEN` (granular) | npm publish | unknown | — | npm Trusted Publishing (OIDC) |
| `GITHUB_TOKEN` | gh release download | ✓ | auto-injected by Actions | — |

**Missing dependencies with no fallback:** None that block execution.

**Missing dependencies with fallback:**
- `NPM_TOKEN` (granular) — If the stored secret is a revoked classic token, publishing will fail with 401. Fallback: npm Trusted Publishing via OIDID (no stored secret). Plan should include a note that the token type must be verified.

## Validation Architecture

### Test Framework

| Property | Value |
|---|---|
| Framework | None (CI-only workflow change; no unit tests for YAML) |
| Config file | N/A |
| Quick run command | N/A |
| Full suite command | N/A |

Phase 8 modifies only `.github/workflows/release.yml`. There is no local test framework that can validate a GitHub Actions workflow. Validation is manual/smoke:

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|---|---|---|---|---|
| NPM-04-a | release.yml npm-publish job copies binaries into npm/platforms/*/bin/ | smoke (CI) | Push a v*-test tag and inspect CI logs | N/A (CI) |
| NPM-04-b | release.yml publishes all 4 platform sub-packages before main package | smoke (CI) | Check npm registry for @scottkw/ui-audit-darwin-arm64 after tag push | N/A (CI) |
| NPM-04-c | `npx @scottkw/ui-audit run --help` resolves platform binary and prints help | smoke (manual) | `npx @scottkw/ui-audit run --help` on macOS, Linux, Windows | N/A (manual) |
| NPM-04-d | release.yml YAML is syntactically valid | structural | `yamllint .github/workflows/release.yml` or `actionlint` | ✅ tool available |

### Sampling Rate

- **Per task commit:** `yamllint .github/workflows/release.yml` (if yamllint installed) or visual review
- **Per wave merge:** Full CI run on a `v*-test` tag (manual trigger)
- **Phase gate:** `npx @scottkw/ui-audit run --help` produces output on the local machine

### Wave 0 Gaps

None — no test files need to be created. Validation is CI-execution-based (push a tag and inspect results). The plan should include a smoke test task that pushes a test tag, waits for CI, and verifies the published platform packages exist on npm.

## Sources

### Primary (HIGH confidence)
- `.goreleaser.yaml` in repo — authoritative source for archive naming template; used to derive exact filenames
- `npm/platforms/*/package.json` — authoritative source for expected binary paths and os/cpu fields
- `npm/bin/ui-audit` — authoritative source for PLATFORMS map and require.resolve logic
- `.github/workflows/release.yml` — authoritative source for current npm-publish job gap
- `.planning/v1.0-MILESTONE-AUDIT.md` — authoritative source for exact gap description

### Secondary (MEDIUM confidence)
- [GoReleaser GitHub Actions docs](https://goreleaser.com/ci/actions/) — confirmed goreleaser-action outputs; action does not share artifacts between jobs automatically
- [gh release download CLI reference](https://cli.github.com/manual/gh_release_download) — confirmed `--pattern` flag and `--dir` option
- [Sentry Engineering: Publishing Binaries on npm](https://sentry.engineering/blog/publishing-binaries-on-npm) — confirmed platform sub-package structure pattern and sub-packages-before-main publish order
- [esbuild optional dependencies PR](https://github.com/evanw/esbuild/pull/1621) — original reference implementation for this pattern

### Tertiary (LOW confidence)
- npm token deprecation timeline (November 2025) — from multiple web sources; mark NPM_TOKEN requirement for human verification

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — only `gh` CLI and npm, both pre-installed in CI; no new tools
- Architecture: HIGH — archive naming derived directly from `.goreleaser.yaml` template in repo; pattern confirmed by esbuild/Sentry references
- Pitfalls: HIGH (archive structure, ordering, chmod) / MEDIUM (npm token deprecation - external service dependency)

**Research date:** 2026-03-27
**Valid until:** 2026-06-27 (90 days — stable tooling, only npm token policy is time-sensitive)
