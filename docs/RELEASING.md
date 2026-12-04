# Releasing

1. Update `CHANGELOG.md` and the default version in `internal/update/update.go` and `build.ps1`.
2. Run `go test ./...`, `go vet ./...`, and the native smoke check on Windows.
3. Build with `.\build.ps1 -Version 0.1.2 -Package` and test the portable ZIP.
4. Commit the source changes and create an annotated semantic tag, for example `v0.1.2`.
5. Push the branch and tag to your own GitHub repository. The release workflow builds amd64 / arm64 ZIPs and checksums, then creates a draft GitHub Release from the tag. Review its notes and publish the draft when ready.

The app queries `/repos/HalKlein/Leafhush/releases/latest`. Keep stable release tags in `vMAJOR.MINOR.PATCH` format. Draft and prerelease versions are not offered by the stable update check. Before the first public release the app reports that no release is available.

CI builds are unsigned. To sign releases, add your organization's own signing step and secrets; no signing credentials are stored in this repository. The app opens the release page for a user-controlled download instead of silently replacing itself.
