# Testing Patterns

**Analysis Date:** 2026-03-26

## Test Framework

**Runner:** None

No test framework is configured. There are no test files, no test configuration, no test dependencies, and no CI pipeline.

**Run Commands:**
```bash
# No test commands exist
```

## Current Test Coverage

**Coverage: 0%** — No automated tests exist anywhere in the project.

## What Should Be Tested

This is a Claude Code skill project with three installer scripts and one skill definition. The following areas are testable:

### Installer Scripts (High Priority)

All three installers (`install.sh`, `install.ps1`, `install.mjs`) perform the same operations and should be tested for:

**File system operations:**
- Creates `~/.claude/skills/` directory if it does not exist
- Copies `skills/ui-audit/SKILL.md` to `~/.claude/skills/ui-audit/SKILL.md`
- Overwrites existing installation when user confirms
- Aborts without changes when user declines overwrite
- Fails with error message when `SKILL.md` is not found in source

**Path resolution:**
- Finds `SKILL.md` at `skills/ui-audit/SKILL.md` (run from repo root)
- Finds `SKILL.md` at `./SKILL.md` (run from skill subdirectory)
- Fails gracefully when neither path contains `SKILL.md`

**Exit codes:**
- Exits 0 on success
- Exits 0 on user-aborted overwrite
- Exits 1 on missing source files
- Exits 1 on failed verification

### SKILL.md Dependency Check (Medium Priority)

The embedded Node.js dependency check script in `skills/ui-audit/SKILL.md` is testable:

```javascript
// Extracted from SKILL.md Step 0
// Checks ~/.claude/settings.json for required plugins
node -e "
const fs = require('fs');
const os = require('os');
const path = require('path');
const settingsPath = path.join(os.homedir(), '.claude', 'settings.json');
// ...
"
```

**Test cases:**
- Outputs `DEPS_OK` when both plugins are enabled
- Outputs `DEPS_MISSING:ui-ux-pro-max` when only that plugin is missing
- Outputs `DEPS_MISSING:frontend-design` when only that plugin is missing
- Outputs `DEPS_MISSING:ui-ux-pro-max,frontend-design` when both are missing
- Outputs both missing when `settings.json` does not exist
- Exits 0 when deps are OK, exits 1 when deps are missing

### SKILL.md Content Validation (Low Priority)

Static checks that the skill definition is well-formed:
- Frontmatter contains `name` and `description`
- All four report file paths are referenced
- Phase numbers are sequential (1, 2, 3)
- Markdown tables parse correctly

## Recommended Test Approach

### For Bash Installer (`install.sh`)

Use [bats-core](https://github.com/bats-core/bats-core) (Bash Automated Testing System):

```bash
# tests/install.bats

setup() {
    export TEST_HOME="$(mktemp -d)"
    export HOME="$TEST_HOME"
    export REPO_DIR="$(mktemp -d)"
    mkdir -p "$REPO_DIR/skills/ui-audit"
    echo "---" > "$REPO_DIR/skills/ui-audit/SKILL.md"
}

teardown() {
    rm -rf "$TEST_HOME" "$REPO_DIR"
}

@test "installs skill to ~/.claude/skills/ui-audit/" {
    cd "$REPO_DIR"
    echo "y" | bash install.sh
    [ -f "$TEST_HOME/.claude/skills/ui-audit/SKILL.md" ]
}

@test "fails when SKILL.md not found" {
    cd "$(mktemp -d)"
    run bash "$REPO_DIR/install.sh"
    [ "$status" -eq 1 ]
}
```

**Location:** `tests/install.bats`
**Run:** `bats tests/`

### For Node.js Installer (`install.mjs`)

Use Node.js built-in test runner (available in Node 18+):

```javascript
// tests/install.test.mjs
import { describe, it, before, after } from "node:test";
import assert from "node:assert";
import { existsSync, mkdtempSync, rmSync, mkdirSync, writeFileSync } from "fs";
import { join } from "path";
import { tmpdir } from "os";
import { execSync } from "child_process";

describe("install.mjs", () => {
  let testHome;
  let repoDir;

  before(() => {
    testHome = mkdtempSync(join(tmpdir(), "ui-audit-test-"));
    repoDir = mkdtempSync(join(tmpdir(), "ui-audit-repo-"));
    mkdirSync(join(repoDir, "skills", "ui-audit"), { recursive: true });
    writeFileSync(join(repoDir, "skills", "ui-audit", "SKILL.md"), "---\nname: ui-audit\n---");
  });

  after(() => {
    rmSync(testHome, { recursive: true, force: true });
    rmSync(repoDir, { recursive: true, force: true });
  });

  it("copies SKILL.md to target directory", () => {
    execSync(`echo "y" | HOME=${testHome} node ${join(repoDir, "install.mjs")}`, {
      cwd: repoDir,
    });
    assert.ok(existsSync(join(testHome, ".claude", "skills", "ui-audit", "SKILL.md")));
  });
});
```

**Location:** `tests/install.test.mjs`
**Run:** `node --test tests/`

### For PowerShell Installer (`install.ps1`)

Use Pester (PowerShell testing framework):

```powershell
# tests/install.Tests.ps1
Describe "install.ps1" {
    BeforeEach {
        $TestHome = Join-Path $env:TEMP "ui-audit-test-$(Get-Random)"
        New-Item -ItemType Directory -Path $TestHome -Force
        $env:USERPROFILE = $TestHome
    }

    AfterEach {
        Remove-Item -Recurse -Force $TestHome
    }

    It "installs SKILL.md to target" {
        # Test implementation
    }
}
```

**Location:** `tests/install.Tests.ps1`
**Run:** `Invoke-Pester tests/`

### For Dependency Check Script

Extract the inline Node.js script from `SKILL.md` into a testable module, or test it by manipulating a mock `settings.json`:

```javascript
// tests/dep-check.test.mjs
import { describe, it, before, after } from "node:test";
import assert from "node:assert";
import { mkdtempSync, rmSync, mkdirSync, writeFileSync } from "fs";
import { join } from "path";
import { tmpdir } from "os";
import { execSync } from "child_process";

describe("dependency check", () => {
  let testHome;

  before(() => {
    testHome = mkdtempSync(join(tmpdir(), "dep-check-test-"));
    mkdirSync(join(testHome, ".claude"), { recursive: true });
  });

  after(() => {
    rmSync(testHome, { recursive: true, force: true });
  });

  it("returns DEPS_OK when both plugins present", () => {
    const settings = {
      enabledPlugins: {
        "ui-ux-pro-max@ui-ux-pro-max-skill": true,
        "frontend-design@claude-plugins-official": true,
      },
    };
    writeFileSync(join(testHome, ".claude", "settings.json"), JSON.stringify(settings));

    const result = execSync(
      `HOME=${testHome} node -e "... /* extracted check script */ ..."`,
      { encoding: "utf8" }
    );
    assert.ok(result.trim() === "DEPS_OK");
  });
});
```

**Location:** `tests/dep-check.test.mjs`

## Test File Organization

**Recommended structure:**
```
tests/
├── install.bats            # Bash installer tests (bats-core)
├── install.test.mjs        # Node.js installer tests (node:test)
├── install.Tests.ps1       # PowerShell installer tests (Pester)
└── dep-check.test.mjs      # Dependency check script tests
```

**Naming:** `{feature}.test.{ext}` for Node.js, `{feature}.bats` for Bash, `{feature}.Tests.ps1` for PowerShell.

**Location:** Co-located in a `tests/` directory at project root.

## CI Integration

No CI pipeline exists. A GitHub Actions workflow would cover the primary test matrix:

```yaml
# .github/workflows/test.yml
name: Test
on: [push, pull_request]
jobs:
  bash:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: npm install -g bats
      - run: bats tests/

  node:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: "20" }
      - run: node --test tests/*.test.mjs

  powershell:
    runs-on: windows-latest
    steps:
      - uses: actions/checkout@v4
      - run: Invoke-Pester tests/ -CI
```

## Mocking

**What to mock:**
- `$HOME` / `$env:USERPROFILE` — redirect to temp directory to avoid touching real `~/.claude/`
- User input (overwrite prompt) — pipe `echo "y"` or `echo "n"`
- `settings.json` contents — write controlled JSON to temp `~/.claude/settings.json`

**What NOT to mock:**
- File system operations — these are the core behavior being tested; use real temp directories
- `SKILL.md` content — use minimal but real YAML frontmatter

## Coverage

**Requirements:** No coverage tooling configured. For this project size (3 scripts, ~250 lines of logic total), line coverage is less important than scenario coverage. Prioritize testing the happy path and the three failure modes (missing source, declined overwrite, failed verification).

**Priority test scenarios (ordered by risk):**
1. Fresh install succeeds and `SKILL.md` is present in target
2. Missing `SKILL.md` in source produces error and exit 1
3. Existing installation + decline overwrite leaves original intact
4. Existing installation + accept overwrite replaces files
5. Dependency check correctly identifies missing plugins

---

*Testing analysis: 2026-03-26*
