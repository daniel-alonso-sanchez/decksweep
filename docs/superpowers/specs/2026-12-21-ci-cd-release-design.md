# Design Document: DeckSweep CI/CD Pipeline & Automated SemVer Release

## 1. Intent & Why
DeckSweep currently builds locally via `scripts/build.sh`. To ensure high code quality and streamline delivery to Steam Deck and Windows users, we need automated CI/CD using GitHub Actions. Pull requests must be verified (tests and build validation), and merges into `main` must automatically calculate semantic versions, tag the repository, compile native packages, and publish GitHub Releases with downloadable portable binaries.

## 2. Goals, Non-Goals & Anti-Goals

### Goals
- **Automated CI (`.github/workflows/ci.yml`)**:
  - Triggers on pull requests targeting `develop` and `main`, as well as direct pushes to `develop`.
  - Runs Go tests (`go test -v ./...`).
  - Verifies compilation on both target platforms (Linux and Windows).
- **Automated SemVer Release (`.github/workflows/release.yml`)**:
  - Triggers only on push / merge to `main`.
  - Calculates the next Semantic Version (`vX.Y.Z`) based on Conventional Commits (`fix:` -> patch, `feat:` -> minor, `BREAKING CHANGE:` / `feat!:` -> major).
  - **Skip on non-bumping commits**: If commits do not contain bumping prefixes (e.g. `chore:`, `docs:`, `ci:` or non-conventional commits), the workflow exits gracefully without publishing or tagging.
  - Automatically creates and pushes the Git tag when a bump is detected.
  - Compiles native binaries for:
    - **Linux 64-bit (Steam Deck / SteamOS / desktop)**: compiled with CGO on `ubuntu-latest` with OpenGL/X11 dependencies, packaged as `.tar.gz` with executable, `assets/decksweep.desktop`, and assets.
    - **Windows 64-bit**: compiled on `windows-latest` with `-ldflags="-H=windowsgui"`, packaged as `.zip` containing `decksweep.exe`.
  - Injects version metadata (`version`, `commit`, `date`) at compile time via `-ldflags`.
  - Generates a GitHub Release with changelog and attaches both `.tar.gz` and `.zip` release assets with SHA256 checksums.

### Non-Goals
- macOS (Darwin) builds.
- System installers / package manager repositories (e.g., Flatpak, Arch PKGBUILD, Windows MSI/InnoSetup).
- Deploying directly to a physical Steam Deck over SSH/local network.

### Anti-Goals
- Never publish a release or bump versions from branches other than `main`.
- Never publish empty or spurious releases on non-bumping commits.
- Do not store hardcoded version strings inside code files or `go.mod`.
- Do not commit binaries or release artifacts to git.

## 3. Constraints
- **Fyne GUI & CGO**: DeckSweep is built with Fyne (`fyne.io/fyne/v2`). Fyne requires CGO enabled for graphic hardware bindings (OpenGL/X11/Wayland on Linux, DirectX/OpenGL on Windows). GitHub Actions matrix runners (`ubuntu-latest` and `windows-latest`) must be used for native compilation.
- **Git Flow / Branching**: Per repository structure, active development occurs on `develop` and feature branches (`feature/DSW-NNN-*`). Production releases occur strictly upon merging to `main`.

## 4. User Decisions (Playback)
- **Target Release Branch**: `main`.
- **Target OS / Architectures**: Linux 64-bit (Steam Deck native) and Windows 64-bit.
- **Packaging Format**: Portable compressed archives (`.tar.gz` for Linux, `.zip` for Windows) containing the binaries ready to unpack and run.
- **Versioning**: Automated semantic versioning via Conventional Commits upon merge to `main`.
- **Non-bumping Commits**: If a merge contains no `fix:`, `feat:`, or breaking change, the release workflow skips tagging and publishing.

## 5. Implementation Calls (Decided by Builder)
- **CI / Action Tools**:
  - `actions/checkout@v4`, `actions/setup-go@v5`.
  - SemVer tag calculation using `mathieudutour/github-tag-action` or `paulhatch/semantic-version` configured to skip if no bump is detected.
  - Release publication using `softprops/action-gh-release@v2`.
- **Runner Dependencies**:
  - `ubuntu-latest`: `sudo apt-get install -y libgl1-mesa-dev xorg-dev` before building with Go.
  - `windows-latest`: uses native Go + CGO.
- **Artifact Naming**:
  - `decksweep-${VERSION}-linux-amd64.tar.gz`
  - `decksweep-${VERSION}-windows-amd64.zip`
- **Spec / Ticket Mapping**:
  - Tracked as `DSW-010-ci-cd-release` in `specs/DSW-010-ci-cd-release/` following project rules in `AGENTS.md`.
