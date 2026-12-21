# Contributing to the eCourier Go SDK

Install Go 1.26 or later and Git, then run `./check.sh` from the repository root. This checks formatting, public documentation, line length, complexity, vet and staticcheck, compiles the examples, and tests the installed module against a local HTTP server. The first run downloads Go development tools and test dependencies. The published module uses the standard library.

The public tests run without credentials. A maintainer also runs the private conformance suite before merging changes. Its fixtures are distributed separately. Both suites require loopback access.

```sh
CONFORMANCE_DIR=/path/to/definitions CONFORMANCE_LOCK=/path/to/lock ./check.sh
```

The test output lists each fixture, including cases that must fail at a particular assertion. A skipped conformance suite is reported explicitly.

The SDK reads its version once from the Go module information in the caller's binary. Its User-Agent reports `0.0.0` for local checkouts, replacements with another module or unavailable version information.

The installed-module test uses a local Go proxy. It installs the checked-out tag, or a test version for untagged checkouts and source archives. To verify a release, use a clean Git checkout at the release tag. The checks reject staged changes, unstaged changes and untracked files unless Git ignores them.

## Releases

1. Run the command with the fixtures on each supported Go version available. Confirm that the lock file holds the reviewed commit and the platform release. Both are required for a release.
2. Create the release tag locally on the checked revision and run the fixture command on that exact tag before publishing it. The tag supplies the version. No source edit is needed. The installed-module test compares the SDK's HTTP user agent with the release tag.
3. Publish a GitHub release with a tag of the form `vX.Y.Z` pointing at that revision. After both Go versions pass, the release workflow requests the tagged module through the public Go proxy. [pkg.go.dev](https://pkg.go.dev/github.com/ecourier-io/go-sdk) indexes it asynchronously. This step runs only for published releases of the public upstream repository. A tag push alone runs the regular checks.
4. Include caller-visible changes, the reviewed commit hash, and the platform release in the release notes. The footer of the eCourier portal shows the running platform release. Identify any security fixes in the notes.

Report vulnerabilities through the private reporting channel in [SECURITY.md](SECURITY.md).
