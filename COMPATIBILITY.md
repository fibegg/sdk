# Compatibility policy

The SDK uses the domain names Host, Spec, Repository, Task, Team, and Library;
Agent and Audit Logs keep their canonical model identities.

The historical baseline manifest in
[`contracts/go-public-api-v0.2.45.json`](contracts/go-public-api-v0.2.45.json)
is checked by the compatibility test, which applies the approved domain renames
in memory and rejects any removal or exported signature or struct layout change
outside explicitly approved changes. Version 0.4.16 removes the domain-keyed
credential methods and obsolete launch decoding and fields. See the
[changelog](CHANGELOG.md) for the corresponding wire format changes.
The generated Go, REST, CLI, and MCP manifests in
[`contracts/`](contracts/README.md) describe the current release surface.

Candidate builds of unreleased source on `main` are built without release tags;
they do not publish a GitHub release or update Homebrew. Tagged releases are
published only by the `v*` tag workflow and appear under
[GitHub Releases](https://github.com/fibegg/sdk/releases/latest).

`Dockerfile.e2e` builds the source-based candidate artifact. Pass the full
`FIBE_SDK_SHA` and matching `FIBE_CLI_VERSION` expected by `Dockerfile.e2e`;
`candidate-cli` retains a runnable Linux build image. The
`candidate-cli-export` target exports only `fibe`, using `FIBE_CLI_GOOS` and
`FIBE_CLI_GOARCH` for `linux/amd64`, `linux/arm64`, or `darwin/arm64`. Build
from a clean tracked-source snapshot, excluding private MCP configuration, with
the pinned Go image. Record each binary's checksum, target, and full source
identity, and keep all three outputs separate. Use an explicitly selected,
bounded builder and serialize these builds. Neither target publishes a release
or installs globally.

Within the current major version, releases preserve exported Go names and
signatures, struct field ordering, JSON tags, public interfaces, HTTP wire
shapes, CLI commands and flags, and MCP tool names and schemas. Additive APIs
are allowed.

MCP defaults to `--edition auto`. With a Community route manifest, the
advertised surface and discovery output omit operations whose routes are absent.
Use `--edition full` (or `FIBE_MCP_EDITION=full`) to expose the complete
configured tiers. Enterprise installations and servers without a readable route
manifest retain the complete configured tiers. Offline contracts always
describe the complete SDK surface.

Security defects, crashes, resource leaks, unsafe filesystem behavior,
credential exposure, malformed-input acceptance, and plainly erroneous retry
behavior may be corrected. Such fixes are documented and covered by contract
tests.

Any additional SDK implementation must pass the same language-neutral fixtures
in [`contracts/`](contracts/README.md). Docker Compose schemas are a separate
product contract.
