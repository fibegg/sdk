# Architecture

The repository has three supported entry points:

- `fibe/` is the public Go SDK. A client owns transport, authentication,
  retries, idempotency, rate limiting, circuit breaking, and service instances.
- `cmd/fibe/` is the CLI. It preserves command, flag, and output contracts while
  delegating remote operations to the SDK and local operations to focused
  internal packages.
- `internal/mcpserver/` exposes the same capabilities over MCP. A central
  dispatcher applies authentication, tenant isolation, safety metadata,
  local-capability policy, audit redaction, and pipeline limits.

`internal/resourceschema/` is shared by CLI and MCP validation.
`internal/localconversations/` and `internal/localplaygrounds/` isolate local
filesystem behavior. `fibetest/` supplies a hermetic mock server.

Compatibility artifacts in [`contracts/`](contracts/README.md) form the
language-neutral boundary for other SDK implementations (see
[`COMPATIBILITY.md`](COMPATIBILITY.md)). Generated MCP docs are derived from
the runtime registry; the Docker Compose schema remains a separate product
contract.
