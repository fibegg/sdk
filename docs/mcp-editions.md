# MCP edition discovery

`fibe mcp serve` uses `--edition auto` by default. Both stdio and HTTP
transports send an anonymous `GET` request to the API server's
`/route-manifest.json` with a 2-second timeout. Startup starts the probe in the
background, and the first response that depends on edition discovery waits for
any remaining timeout. The server caches HTTP answers per domain and retries
transport failures on later requests at most once every 30 seconds. If a
Community manifest is retrieved after an earlier fallback, the server sends a
tool-list change notification to sessions that saw the fallback surface.
Switching profiles or API domains uses the cached result or probes the new
domain.

When the server reports Community, MCP filters the selected `--tools` tiers
against the manifest's HTTP methods and route templates. `fibe_tools_catalog`,
`fibe_schema`, and `fibe_help` report the Community edition and omit tools and
operations whose routes are absent from the manifest. Generic tools refuse
known unavailable operations before sending an API request. Community auto mode
also hides and refuses Task triggering (`task.trigger`), which shares the
Playground creation route but requires an Enterprise job-mode Spec, while
ordinary Playground creation remains available. Operations whose routes are
shared with Community or cannot be mapped statically stay exposed and are
validated by the server.

Enterprise installations and servers without a readable route manifest expose
the complete configured tiers. To expose the complete configured tiers on
Community as well, set `FIBE_MCP_EDITION=full` or pass `--edition full`:

```sh
fibe mcp serve --tools core --edition full
fibe mcp install --client codex --profile staging --edition full
```

A stdio install writes the selected edition mode into the client's MCP
configuration. For URL-backed installs, set `--edition` when starting the HTTP
MCP server.

## Hosted stateless endpoint (`POST /mcp`)

Fibe Community and Fibe Enterprise images also bundle the pinned `fibe` CLI at
`/usr/local/bin/fibe` and expose a built-in stateless Streamable HTTP MCP
endpoint at `POST https://<your-fibe>/mcp`. Each POST starts a private loopback
SDK worker for that installation with `Authorization: Bearer <key>`, enforces
edition filtering and API-key scopes automatically, disables local tools and
domain/key header overrides (`X-Fibe-Domain`, `X-Fibe-API-Key`), and does not
persist sessions or cached pipeline results across requests.
