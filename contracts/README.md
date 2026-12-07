# Compatibility contracts

This directory is the language-neutral compatibility boundary for the Go SDK
and any additional SDK implementation.

See [Team operations](../docs/team-operations.md) for explicit Team owner
checks, `nil` versus empty recovery selection, and replay/conflict semantics.
Public response types intentionally omit runtime key identities and token bytes.

- `go-public-api.json` freezes every exported Go type, field order, JSON tag,
  constant, function, method, and public `Unwrap` signature for the current API
  surface.
- `go-public-api-v0.2.45.json` is the historical baseline public API manifest.
  The compatibility test projects the approved domain renames in memory and
  checks for removals or exported signature and struct layout changes outside
  explicitly approved additive fields. New declarations remain additive.
- `decoder-fixtures.json` holds current Playground, source-reference, and Agent
  settings examples consumed by the SDK response and CLI file decoders.
- `reliability.json` records cross-language transport behavior that cannot be
  inferred from endpoint examples alone.
- `rest.json` inventories every exported service method, its HTTP method and
  path expression, codec, request and response types, delegation, shared
  headers, query encoding, limits, and custom JSON types.
- `cli-tree.json` and `mcp-tools.json` freeze the complete CLI and MCP public
  catalogs, including ordering and schemas.

Regenerate the Go and REST manifests with:

```sh
go run ./internal/cmd/apimanifest
go run ./internal/cmd/restcontract
```

Regenerate the CLI and MCP contract snapshots with:

```sh
UPDATE_CONTRACTS=1 go test ./cmd/fibe -run TestCLITreeContract
UPDATE_CONTRACTS=1 go test ./internal/mcpserver -run TestMCPToolContract
```

The REST generator also updates the compact copy embedded by the internal MCP
server. Contract tests fail if regeneration changes tracked output. REST, CLI,
and MCP golden fixtures remain executable tests; generated documentation is not
the Docker Compose schema, which is a separate product contract.
