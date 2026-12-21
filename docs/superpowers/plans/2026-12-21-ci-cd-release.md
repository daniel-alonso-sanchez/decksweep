# DeckSweep CI/CD Pipeline & Automated SemVer Release Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement automated CI testing and cross-platform build validation for Pull Requests, and automated semantic versioning, multi-OS matrix binary compilation, and GitHub Release publishing upon merge to `main`.

**Architecture:** 
- A version metadata package/module in `cmd/decksweep` exposes `version`, `commit`, and `date` variables injectable via Go `-ldflags`, with a `--version` CLI flag and structured log emission.
- A GitHub Actions CI workflow (`.github/workflows/ci.yml`) triggers on PRs to `main` and `develop` to run test suites with race detection and test compilation across Linux (`ubuntu-latest`) and Windows (`windows-latest`).
- A GitHub Actions Release workflow (`.github/workflows/release.yml`) triggers on push to `main`, evaluates Conventional Commits to calculate the next SemVer tag, exits cleanly without release if no bumping commit is present, and otherwise builds native binaries on a matrix, packages `.tar.gz` and `.zip` archives with checksums, and publishes a GitHub Release.

**Tech Stack:** GitHub Actions, Go 1.24+, Fyne v2, Conventional Commits, `actions/setup-go@v5`, `softprops/action-gh-release@v2`, `paulhatch/semantic-version@v5.4.3`.

**Spec:** `docs/superpowers/specs/2026-12-21-ci-cd-release-design.md`

## Global Constraints
- Target release branch is `main` (never release from `develop` or feature branches).
- Target OS platforms are Linux 64-bit (`linux/amd64`) and Windows 64-bit (`windows/amd64`).
- Non-bumping commits (missing `feat:`, `fix:`, or breaking change) must skip release and tagging without failing the workflow.
- Fyne requires CGO enabled; Linux runner requires `libgl1-mesa-dev` and `xorg-dev`; Windows builds require `-H=windowsgui` flag.
- Version strings must not be hardcoded in code files or `go.mod`; must be injected via `-ldflags`.

## Review Focus
1. **Commit lacking conventional prefix merged to `main`**: Must result in zero git tags created, zero GitHub releases published, and job status green/skipped (no build errors).
2. **First release in repo without existing git tags**: Must cleanly seed initial version at `v0.1.0` if a bumping commit (`feat:`/`fix:`) is detected.
3. **Fyne CGO missing dependencies on Linux runner**: Workflow must ensure `libgl1-mesa-dev` and `xorg-dev` are installed before `go test` and `go build`.
4. **Windows console window flashing on launch**: Windows binary must be compiled with `-ldflags="-H=windowsgui -s -w"` so running the GUI executable does not pop up a command prompt.
5. **CLI `--version` argument handling**: Running `decksweep --version` must print version, commit, and date to stdout and exit 0 without attempting to initialize the GUI or display server.

---

### Task 1: Version Metadata and CLI Version Flag in `cmd/decksweep`

**Files:**
- Create: `cmd/decksweep/version.go`
- Create: `cmd/decksweep/version_test.go`
- Modify: `cmd/decksweep/main.go:1-66`

**Interfaces:**
- Produces:
  - `Version`: string (default "dev")
  - `Commit`: string (default "none")
  - `Date`: string (default "unknown")
  - `FormatVersionInfo() string`
  - `HandleVersionFlag(args []string) bool`

- [ ] **Step 1: Write the failing test for version formatting and flag handling**

Create `cmd/decksweep/version_test.go`:
```go
package main

import (
	"bytes"
	"strings"
	"testing"
)

func testVersionFormatting(t *testing.T) {
	Version = "v1.2.3"
	Commit = "abcdef"
	Date = "2026-12-21T10:00:00Z"

	info := FormatVersionInfo()
	if !strings.Contains(info, "v1.2.3") || !strings.Contains(info, "abcdef") || !strings.Contains(info, "2026-12-21T10:00:00Z") {
		t.Errorf("FormatVersionInfo() missing expected metadata: %s", info)
	}
}

func testHandleVersionFlag(t *testing.T) {
	buf := new(bytes.Buffer)
	handled := HandleVersionFlagWithWriter([]string{"--version"}, buf)
	if !handled {
		t.Fatalf("expected HandleVersionFlagWithWriter to return true for --version")
	}
	if !strings.Contains(buf.String(), Version) {
		t.Errorf("expected version output to contain %s, got %s", Version, buf.String())
	}

	handledNoFlag := HandleVersionFlagWithWriter([]string{}, buf)
	if handledNoFlag {
		t.Fatalf("expected HandleVersionFlagWithWriter to return false when no flag provided")
	}
}

func TestVersion(t *testing.T) {
	t.Run("FormatVersionInfo", testVersionFormatting)
	t.Run("HandleVersionFlag", testHandleVersionFlag)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test -v ./cmd/decksweep`
Expected: FAIL with undefined `FormatVersionInfo`, `HandleVersionFlagWithWriter`, etc.

- [ ] **Step 3: Implement `cmd/decksweep/version.go` and update `main.go`**

Create `cmd/decksweep/version.go`:
```go
package main

import (
	"fmt"
	"io"
	"os"
)

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func FormatVersionInfo() string {
	return fmt.Sprintf("DeckSweep %s (commit: %s, built: %s)", Version, Commit, Date)
}

func HandleVersionFlagWithWriter(args []string, w io.Writer) bool {
	for _, arg := range args {
		if arg == "-v" || arg == "--version" || arg == "-version" {
			fmt.Fprintln(w, FormatVersionInfo())
			return true
		}
	}
	return false
}

func HandleVersionFlag() bool {
	return HandleVersionFlagWithWriter(os.Args[1:], os.Stdout)
}
```

In `cmd/decksweep/main.go`, add at the beginning of `main()`:
```go
if HandleVersionFlag() {
    return
}
```
And log version info:
```go
slog.Info("Starting DeckSweep application", "version", Version, "commit", Commit, "date", Date)
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test -v ./cmd/decksweep`
Expected: PASS

- [ ] **Step 5: Verify build with `-ldflags`**

Run: `go build -ldflags="-X main.Version=v1.0.0 -X main.Commit=1234567 -X main.Date=2026-12-21" -o /tmp/decksweep-test ./cmd/decksweep && /tmp/decksweep-test --version`
Expected: Output `DeckSweep v1.0.0 (commit: 1234567, built: 2026-12-21)` and exit 0.

- [ ] **Step 6: Commit**

```bash
git add cmd/decksweep/version.go cmd/decksweep/version_test.go cmd/decksweep/main.go
git commit -m "feat: add version metadata and CLI flag handling with ldflags support"
```

---

### Task 2: GitHub Actions CI Workflow (`.github/workflows/ci.yml`)

**Files:**
- Create: `.github/workflows/ci.yml`

**Interfaces:**
- Consumes: Go codebase, `go.mod`, `cmd/decksweep`
- Produces: GitHub Actions check suite for all PRs to `main` and `develop` and pushes to `develop`.

- [ ] **Step 1: Create `.github/workflows/ci.yml`**

Create `.github/workflows/ci.yml` with:
- Triggers on `pull_request` to `[main, develop]` and `push` to `[develop]`.
- Job `test`:
  - Runs on `ubuntu-latest`.
  - Installs `libgl1-mesa-dev` and `xorg-dev`.
  - Uses `actions/setup-go@v5` with `go-version-file: 'go.mod'` and caching enabled.
  - Runs `go test -v -race ./...`.
- Job `build-check`:
  - Matrix across `os: [ubuntu-latest, windows-latest]`.
  - On Ubuntu: installs `libgl1-mesa-dev` and `xorg-dev`, compiles `go build -ldflags="-s -w" ./cmd/decksweep`.
  - On Windows: compiles `go build -ldflags="-s -w -H=windowsgui" ./cmd/decksweep`.

- [ ] **Step 2: Validate workflow syntax locally**

Check YAML syntax:
Run: `python3 -c "import yaml; yaml.safe_load(open('.github/workflows/ci.yml'))"` or using a shell linter if available.
Expected: Valid YAML without syntax errors.

- [ ] **Step 3: Commit**

```bash
git add .github/workflows/ci.yml
git commit -m "ci: add PR and branch CI workflow with cross-platform build matrix"
```

---

### Task 3: GitHub Actions Release Workflow (`.github/workflows/release.yml`)

**Files:**
- Create: `.github/workflows/release.yml`

**Interfaces:**
- Consumes: Git commits on `main`, Conventional Commits syntax
- Produces: Git tag, GitHub Release, portable `.tar.gz` and `.zip` build artifacts, `checksums.txt`.

- [ ] **Step 1: Create `.github/workflows/release.yml`**

Create `.github/workflows/release.yml` with:
- Trigger: `push` on branches `[main]`.
- Job 1: `evaluate-version`:
  - Runs on `ubuntu-latest`.
  - Checks out repository with full depth (`fetch-depth: 0`).
  - Uses `paulhatch/semantic-version@v5.4.3` (or equivalent robust action) configured with:
    - `change_path: .`
    - `search_commit_body: true`
    - `tag_prefix: "v"`
    - `bump_each_commit: false`
  - Determines if a bump occurred (`is_bump: ${{ steps.version.outputs.is_bump }}` or comparison against latest tag).
  - Emits job outputs: `should_release`, `version` (`vX.Y.Z`).
- Job 2: `build-artifacts`:
  - Needs: `evaluate-version`.
  - `if: needs.evaluate-version.outputs.should_release == 'true'`
  - Matrix:
    - `target: linux-amd64`, `runner: ubuntu-latest`, `artifact: decksweep-${{ needs.evaluate-version.outputs.version }}-linux-amd64.tar.gz`
      - Installs `libgl1-mesa-dev xorg-dev`
      - Builds: `go build -ldflags="-s -w -X main.Version=${{ needs.evaluate-version.outputs.version }} -X main.Commit=${{ github.sha }} -X main.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o bin/decksweep ./cmd/decksweep`
      - Packages: `tar -czvf decksweep-${{ needs.evaluate-version.outputs.version }}-linux-amd64.tar.gz -C bin decksweep -C ../assets decksweep.desktop`
    - `target: windows-amd64`, `runner: windows-latest`, `artifact: decksweep-${{ needs.evaluate-version.outputs.version }}-windows-amd64.zip`
      - Builds: `go build -ldflags="-s -w -H=windowsgui -X main.Version=${{ needs.evaluate-version.outputs.version }} -X main.Commit=${{ github.sha }} -X main.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o bin/decksweep.exe ./cmd/decksweep`
      - Packages: `Compress-Archive -Path bin/decksweep.exe -DestinationPath decksweep-${{ needs.evaluate-version.outputs.version }}-windows-amd64.zip`
  - Generates SHA256 for each artifact.
  - Uploads archives and checksums via `actions/upload-artifact@v4`.
- Job 3: `publish-release`:
  - Needs: `[evaluate-version, build-artifacts]`.
  - `if: needs.evaluate-version.outputs.should_release == 'true'`
  - Downloads all artifacts.
  - Combines individual checksum files into a single `checksums.txt`.
  - Creates Git tag and pushes it (if not created by version action).
  - Calls `softprops/action-gh-release@v2`:
    - `tag_name: ${{ needs.evaluate-version.outputs.version }}`
    - `name: DeckSweep ${{ needs.evaluate-version.outputs.version }}`
    - `generate_release_notes: true`
    - `files: |
        *.tar.gz
        *.zip
        checksums.txt`

- [ ] **Step 2: Validate workflow syntax locally**

Check YAML syntax:
Run: `python3 -c "import yaml; yaml.safe_load(open('.github/workflows/release.yml'))"`
Expected: Valid YAML.

- [ ] **Step 3: Commit**

```bash
git add .github/workflows/release.yml
git commit -m "ci: add automated semantic release workflow for main branch"
```

---

### Task 4: Project Spec, Tasks & Documentation (`specs/DSW-010-ci-cd-release/`)

**Files:**
- Create: `specs/DSW-010-ci-cd-release/spec.md`
- Create: `specs/DSW-010-ci-cd-release/plan.md`
- Create: `specs/DSW-010-ci-cd-release/tareas.md`
- Modify: `README.md` (add CI/CD and release information)

**Interfaces:**
- Aligns DSW-010 with the project conventions in `AGENTS.md`.

- [ ] **Step 1: Create `specs/DSW-010-ci-cd-release/spec.md`**

Copy and tailor template to document functional requirements RF-1 (CI PR check), RF-2 (SemVer gating on Conventional Commits), RF-3 (Linux Steam Deck & Windows 64-bit packaging), and acceptance criteria CA-1, CA-2, CA-3.

- [ ] **Step 2: Create `specs/DSW-010-ci-cd-release/plan.md` and `tareas.md`**

Register the tasks, files affected, and tracking states.

- [ ] **Step 3: Update `README.md`**

Add a section detailing the release process, conventional commits convention, and how binaries are distributed.

- [ ] **Step 4: Commit**

```bash
git add specs/DSW-010-ci-cd-release/ README.md
git commit -m "docs: add DSW-010 specification, task tracking, and CI/CD documentation"
```
