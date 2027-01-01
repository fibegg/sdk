# Fibe SDK, CLI, and MCP Server

The official Go SDK, command-line interface, and built-in MCP server for [Fibe](https://fibe.gg) — the strictly self-hosted platform where Docker Compose Playgrounds and 24/7 Cloud Agents run on your own Linux hardware and AI subscriptions.

- **Docs & guides:** [fibe.gg](https://fibe.gg) · [SDK, CLI & MCP](https://fibe.gg/sdk/intro/) · [AI assistant setup (`llms.txt`)](https://fibe.gg/llms.txt)
- **Editions:** Free self-hosted [Community](https://fibe.gg/community/) (single container, SQLite) and licensed [Enterprise](https://fibe.gg/enterprise/) for teams — pay only per Host and per Team, with no per-seat or CPU-core fees ([support@fibe.gg](mailto:support@fibe.gg)).
- **Apps & updates:** [Join Early Access](https://fibe.gg/early-access/) for a hosted Fibe Community beta environment and Fibe Agents / Fibe Hosts beta invites on iPhone, iPad, Apple Watch, Mac, Android, Wear OS, Windows, and Linux.

Requires Go 1.27.5 or newer when building from source. See
[`COMPATIBILITY.md`](COMPATIBILITY.md) for the compatibility policy,
[`SUPPORT.md`](SUPPORT.md) for support channels, and
[`SECURITY.md`](SECURITY.md) for private vulnerability reporting.

## Install the CLI

### Homebrew

```bash
brew install --cask fibegg/sdk/fibe
```

Or using the two-step tap flow:

```bash
brew tap fibegg/sdk
brew install --cask fibe
```

The installed executable name is `fibe`.

### Go install

```bash
go install github.com/fibegg/sdk/cmd/fibe@latest
```

Prebuilt binaries are also available from the
[latest GitHub release](https://github.com/fibegg/sdk/releases/latest).

## Setup

Authenticate the CLI with a named local profile pointing at your Fibe
installation:

```bash
fibe auth login --domain https://fibe.example.com --api-key "fibe_live_yourkeyhere"
```

Set the installation domain with `--domain`, a saved profile, or `FIBE_DOMAIN`.
Go clients can also use `fibe.WithDomain` or `fibe.WithBaseURL`. Local Playground
service URLs use `HOST_ROOT_DOMAIN` when set and otherwise use the configured
API hostname.

Use separate profiles for different Fibe installations. For example, with
`STAGING_API_URL` and `STAGING_API_KEY` set for a staging environment:

```bash
fibe auth login --profile staging --domain "$STAGING_API_URL" --api-key "$STAGING_API_KEY"
fibe auth use staging
fibe --profile default doctor
```

For device login, run `fibe auth login --domain https://fibe.example.com` and
approve the code in your browser. If the browser does not open automatically,
use the URL printed in your terminal. The CLI saves a Personal API key to the
selected profile by default.

On Enterprise, the CLI approval page lists your Personal and active Team
workspaces alongside interactive scope selection; add `--team` to pre-select
Team workspace authorization in the browser. Selecting one workspace saves its
key to `--profile`. When selecting multiple workspaces, the CLI saves each Team
to `<profile>-<team-name>` and uses `--profile` for Personal if selected.
```bash
fibe auth login --profile acme --domain https://fibe.example.com --team
```

Credentials are stored in `$XDG_CONFIG_HOME/fibe/credentials.json` (default
`~/.config/fibe/credentials.json`), and non-secret profile metadata is stored in
`$XDG_CONFIG_HOME/fibe/config.json` (default `~/.config/fibe/config.json`).
`FIBE_DOMAIN` supplies the domain when the selected profile lacks one.
`FIBE_API_KEY` is a CI fallback when no profile is configured.
If your credentials predate named profiles, sign in again using
`fibe auth login --profile <name> --domain <url>` for each installation.
Old domain-only entries are ignored. Use `fibe auth status` to verify the selected profile.

## CLI examples

Use the CLI interactively or in automated workflows. Tasks, ENV packs,
Webhooks, Secrets, Library items (Artefacts, Mutters, Feedbacks), and Team
operations require Enterprise.

```bash
fibe doctor
fibe status
fibe auth status
fibe server-info

fibe schema list
fibe schema agent create

fibe agents create --name "My Assistant" --provider "claude-code"

fibe agents chat my-agent "Fix the failing tests"
fibe agents chat my-agent - < prompt.md

fibe agents list --include-runtime-status --per-page 100 -o json

fibe agents upload-attachment my-agent --file ./context.zip
fibe agents download-attachment my-agent runtime-context.zip --to ./context.zip

fibe agents watch --max-events 5 --duration 1m

fibe playgrounds create --name demo --spec starter --host my-host --service web.subdomain=demo
cat payload.yml | fibe playgrounds create -f -
fibe playgrounds create < payload.yml

fibe playgrounds get demo
fibe playgrounds get demo -o json --only service_urls

fibe wait playground demo --status running --timeout 5m
```

### Waiting and debugging

To stop a Playground once and keep its volumes for a later Start, run
`fibe pg update demo --stops-at 2027-01-15T18:00:00Z`. The same flag works on
`pg create` and `launch --spec`. Use a server with scheduled Stop support.
In Go use `StopsAt`. In MCP use `stops_at` on `fibe_launch` with
`spec_id_or_name` or in the Playground create or update payload of
`fibe_resource_mutate`. Use `expires_at` for Destroy, or `never_expire: true`
to clear a schedule. Choose one of these fields per request.

Waiting for a running Playground checks service readiness by default: the
requested configuration must be applied, builds must have no warnings,
long-running services must be ready, and one-shot dependencies must have exited
cleanly. Pass `--readiness lifecycle` to wait only for lifecycle status, and
increase `--timeout` for services with longer Compose healthcheck budgets.

Inspect deployment failures, live health probes, timestamped service logs, or
cancel an in-flight deployment operation with:

```bash
fibe playgrounds debug <id-or-name> --build-logs --output json
fibe playgrounds logs <id-or-name> --timestamps
fibe playgrounds cancel <id-or-name>
```

New builds retain their complete logs and encrypted failure evidence (recent
health probes and up to 100 timestamped log lines per failed or blocking
service); older truncated logs cannot be reconstructed. `fibe server-info` uses
a credential-free public request without expected-owner headers so it works
across personal, Team, and unauthenticated profiles. On Enterprise,
`fibe playgrounds switch-template --preview` accepts unsaved draft YAML without
writing to the Template catalog, and `--wait` exits nonzero on rollout timeout
or failure while preserving the switch receipt.

`wait --timeout` bounds the entire wait—including HTTP requests, final reads,
and polling intervals—and both `--timeout` and `--interval` must be positive.
Canceling the command cancels in-flight requests and local polling with a typed
context error; it does not cancel work already running on the server.

Repository mirroring is asynchronous. Run `fibe wait repository <id-or-name>`
to wait for `mirror_status: completed` and report any failure reason.

### Launch sources

`fibe launch` rejects flags that do not apply to the selected source:

| Source | Additional supported flags |
| --- | --- |
| Existing Spec | `--service` runtime overrides (use these instead of `--var`, `--env`, `--subdomain`, or `--persist-volumes`) |
| Template | `--version`, `--var`, `--env`, `--subdomain`, `--persist-volumes`, `--service` |
| Exact Template version | Same overrides as Template, without `--version` |
| Compose | Template-style overrides plus `--repository`, `--job-mode` (Enterprise), and `--create-playground` or `--no-create-playground` |
| Repository | Compose options plus `--file`, `--ref`, `--github-account`, `--github-installation-id` |

Common flags (`--name`, `--host`, `--env-pack-attachments` on Enterprise, and
`--wait`) apply across sources. `--wait` requires Playground creation, and
`--create-playground` cannot be combined with `--no-create-playground`.
Explicit `false` values on supported boolean flags are preserved.

### Input files and validation

- Text options that accept `@path` read the referenced file and return an error
  before sending a request if the file cannot be read.
- On `fibe launch`, `--from-file` (or redirected regular-file stdin) supplies
  the Compose YAML body rather than generic launch options. Piped stdin requires
  explicit `--from-file -`.
- `--repository KEY=ID` requires non-empty, unique keys and positive numeric
  Repository IDs.
- Commands that take numeric IDs (job ENV, installations, Template versions,
  Webhooks, Feedbacks, and API-key deletion) reject invalid, zero, negative,
  and overflowing IDs before sending a request. Resource names work wherever a
  command accepts `<id-or-name>`.

### Agent private networks

Private network access is off by default. Choose one connection per Agent on a trusted
Linux Host. Run one of these examples, then restart a running Agent to apply the change.

```bash
fibe ag update builder --vpn tailscale --vpn-token-stdin < auth-key.txt
fibe ag update builder --vpn netbird --vpn-secret 7
fibe ag update builder --vpn zerotier --vpn-option network_id=0123456789abcdef
fibe ag update builder --vpn wireguard --vpn-config wg0.conf
fibe ag update builder --no-vpn
```

The same connection options work on creation. Use `fibe ag runtime-status builder` to
check the VPN and find the device ID for ZeroTier authorization. A WireGuard interface
can be up before its first handshake. Use a dedicated client configuration with private
routes and no executable hooks. Managed clients require `/dev/net/tun` and all
providers need `NET_ADMIN` in the VPN container.

In an Agent create or update request, put `vpn` under `agent`. For MCP, place it
directly in the `fibe_resource_mutate` payload with `resource` set to `agent`.
For example, this Enterprise update uses a saved Secret.

```json
{
  "resource": "agent",
  "operation": "update",
  "payload": {
    "id_or_name": "builder",
    "vpn": {"provider": "netbird", "credentials": {"setup_key": {"secret_id": "7"}}}
  }
}
```

Enterprise copies the selected Secret when saving. Replace the connection to rotate it.
Both editions accept `{"value": "..."}` inside each credential field. Use `auth_key`
for Tailscale, `setup_key` for NetBird, or `config` for WireGuard. NetBird accepts
`options.management_url` for a self-hosted HTTPS origin. ZeroTier only needs
`options.network_id`. Omitting `vpn` preserves the connection. Send `vpn: null` to
remove it and revoke the device in the provider if it should no longer have access.

## Output formatting

Use `-o` (`--output`) to select JSON or YAML output:

```bash
fibe status -o json
fibe status -o yaml
```

Use `--only` to project specific fields in JSON or YAML output (and local
conversation tables):

```bash
fibe agents list --output yaml --only "id,name"
```

## Go SDK

Create a client pointing at your Fibe installation and call the API:

```go
package main

import (
	"context"
	"fmt"

	"github.com/fibegg/sdk/fibe"
)

func main() {
	client := fibe.NewClient(
		fibe.WithDomain("https://fibe.example.com"),
		fibe.WithAPIKey("fibe_live_yourkeyhere"),
		fibe.WithRateLimitAutoWait(),
	)

	status, err := client.Status.Get(context.Background())
	if err != nil {
		panic(err)
	}

	fmt.Printf("Active Playgrounds: %d\n", status.Playgrounds.Active)
}
```

Diagnostic helpers for Playgrounds and Repository mirrors are available through
`Playgrounds.RuntimeStatusByIdentifier`,
`Playgrounds.DebugWithBuildLogsByIdentifier`, and
`Repositories.GetMirrorStateByIdentifier`.

### Reliability

1. **Bounded retries and rate-limit waits.** Retryable responses use bounded
   `Retry-After` delays or exponential backoff. `fibe.WithRateLimitAutoWait()`
   waits before sending a request when the prior response exhausted the known
   quota.
2. **Circuit breaking.** `fibe.WithCircuitBreaker(...)` pauses requests after
   repeated transient failures and probes again after the reset interval.
3. **Idempotency.** Mutations share one generated `Idempotency-Key` across
   retries. `fibe.WithIdempotencyKey(ctx, key)` supplies a key that can span
   calls.
4. **Progress hooks.** `fibe.WithProgress(...)` receives `fibe.ProgressEvent`
   values. The CLI renders a spinner in interactive terminals and line-based
   status in scripts.

Retryable reads and idempotency-protected mutations recover from transient
transport failures and retryable server responses. Cancellation, expired
deadlines, validation errors, and non-replayable request bodies are not retried
after transmission begins. Created-Playground waits and SDK async polling apply
the polling deadline to their HTTP requests. Rate-limit and circuit-breaker
state belong to one logical client or session.

## MCP Server

The `fibe` binary can run as a local
[Model Context Protocol](https://modelcontextprotocol.io) server so Agents do
not spawn a new CLI process for every call.

```bash
fibe mcp install --client claude-code
fibe mcp install --client claude-code --user
fibe mcp install --client codex --profile staging

fibe mcp serve --profile staging

fibe mcp serve --http :8080 --require-auth

fibe mcp install --client antigravity --transport streamable-http --url https://fibe.example.com/mcp
```

HTTP MCP requires `--require-auth` on non-loopback addresses. Alternate API
origins must be allowlisted with repeatable `--allowed-domain` flags and paired
with request or session credentials. Browser origins must match the request
host or an exact `--allowed-domain` origin.

Local filesystem, profile, conversation, Playground, and process capabilities
are disabled over HTTP by default: `fibe_run`, `fibe_auth_list`,
`fibe_auth_use`, `fibe_memorize`, every `fibe_local_*` tool, and local path
arguments (`file_path`, `content_path`, `workspace`, and `workspace_dir`). A
loopback-only listener can opt in with `--allow-local-access`; stdio enables
local tools by default.

`fibe_run` invokes the CLI using the session's credentials. When the session
uses a profile (from `--profile` or `fibe_auth_use`), the child process
receives `--profile <name>`. Any other credential (`--api-key`, `FIBE_API_KEY`,
`fibe_auth_set`, or an HTTP bearer token) is passed through the
`FIBE_MCP_RUN_API_KEY` environment variable—never in command-line arguments or
tool output. Explicit `--profile`, `--api-key`, or `--domain` flags passed in
`fibe_run` arguments take precedence.

### Tool surface

The server provides generic resource tools (`fibe_resource_list`,
`fibe_resource_get`, `fibe_resource_delete`, `fibe_resource_mutate`, and
`fibe_resource_watch`) alongside workflow tools such as
`fibe_greenfield_create` and `fibe_launch`.

Agent status, attachments, and scheduled pokes use the resource tools: set
`params.include_runtime_status` when listing Agents, and use
`agent.upload_attachment`, `agent_attachment`, and `agent_poke` for files and
pokes. To inspect a Playground, call `fibe_resource_get` with
`resource: "playground"` and `id_or_name`; use `fibe_playgrounds_debug` for raw
Compose, route, and log details. Spec jobs use `spec.create` or `spec.update`.
`fibe_schema` documents and locally validates mutation payloads.

Use `--tools core` or `FIBE_MCP_TOOLS=core` to expose the `meta`, `base`,
`greenfield`, and `brownfield` tiers. Platform-managed Agents use `--tools agent`
(`FIBE_MCP_TOOL_PROFILE=agent`) for the curated Agent runtime profile with
compact output modes and ActionCable wait wakeups. The default `--tools full` exposes every
tier. A comma-separated list such as `--tools other,meta` selects named tiers.
Enterprise Team operations live in the `other` tier; see
[Team operations](docs/team-operations.md) and
[ENV packs](docs/env-packs.md).

By default, `--edition auto` reads the API server's public
`/route-manifest.json`. On Community, MCP filters the advertised surface by
available routes and reports the edition in `fibe_tools_catalog`,
`fibe_schema`, and `fibe_help`. On Enterprise or servers without a readable
manifest, MCP exposes the full configured tiers. Set `--edition full` or
`FIBE_MCP_EDITION=full` on `fibe mcp serve` or `fibe mcp install` to expose the
complete configured tiers on Community as well. See
[MCP edition discovery](docs/mcp-editions.md).

Use `fibe_tools_catalog` to inspect `advertised` and `hidden` flags on a
running server. Available tools outside the advertised tiers can still be
called through `fibe_call` and `fibe_pipeline`. Regenerate the offline catalogs
(which cover the full SDK surface) with:

```bash
go run ./scripts/docs
go run ./scripts/docs --check
```

MCP annotations mark read-only operations with `readOnlyHint` and delete,
rollout, and hard-restart operations with `destructiveHint`. Destructive tools
require `confirm: true` unless the server runs with `--yolo` or
`FIBE_MCP_YOLO=1`.

### Pipeline composition

`fibe_pipeline` executes multiple tool calls in one round trip and passes
values between steps with JSONPath bindings:

```json
{
  "steps": [
    {"id": "pg",   "tool": "fibe_resource_mutate", "args": {"resource": "playground", "operation": "create", "payload": {"name": "ci", "spec_id": 5}}},
    {"id": "wait", "tool": "fibe_playgrounds_wait",   "args": {"id_or_name": "$.pg.id", "status": "running"}},
    {"id": "logs", "tool": "fibe_playgrounds_logs",   "args": {"id_or_name": "$.pg.id", "service": "web", "tail": 100}}
  ],
  "return": "$.logs.lines"
}
```

Use `parallel` for independent steps and `for_each` to iterate over arrays.
Results stay in the session cache for five minutes and can be queried through
`fibe_pipeline_result` without rerunning the pipeline.

### Streaming

`fibe_playgrounds_wait` and `fibe_logs_follow` emit MCP progress notifications.
Long SDK operations do the same when the client supplies a progress token. Use
`fibe playgrounds logs <id-or-name> --follow` or (on Enterprise)
`fibe tasks logs <id-or-name> --follow` for continuous logs from the CLI.

SDK WebSocket streams use the configured HTTP transport, enforce a 10 MiB frame
limit, and close their channels on cancellation or terminal failure. They do
not reconnect automatically because replaying events could duplicate messages;
callers should reconnect explicitly according to their own delivery semantics.

### Resources

The server exposes read-only MCP resources that Agents can read at session
start or on demand:

| URI | Contents |
| --- | --- |
| `fibe://me` | Live profile for the active API key |
| `fibe://status` | Account status dashboard |
| `fibe://schema` | All resource schemas |
| `fibe://schema/{resource}` | Schema for a specific resource (for example, `fibe://schema/playground`) |
| `fibe://schema/{resource}/{op}` | Schema for one operation on a resource |
| `fibe://help/{path}` | Full CLI help for a command path |
| `fibe://pipeline/schema` | `fibe_pipeline` DSL reference |
| `fibe://pipelines/{id}` | Cached pipeline result (5-minute TTL) |

### Auth and profiles

Stdio transport is single-tenant (one process per client). It starts with the
selected CLI profile, and Agents can inspect or switch the MCP session at
runtime with:

- `fibe_auth_list`: list local profiles without exposing API keys
- `fibe_auth_use`: switch this MCP session to another profile
- `fibe_auth_status`: show the current MCP auth target
- `fibe_auth_set`: set an explicit API key and domain override

For multi-tenant HTTP/SSE deployments, the server resolves credentials per
request in this order:

1. A prior `fibe_auth_use` or `fibe_auth_set` tool call in the same session
2. `Authorization: Bearer <fibe-api-key>` header, falling back to
   `X-Fibe-API-Key`
3. The server-wide profile or API key fallback, only when `--require-auth` is
   not set

`X-Fibe-Domain` can supply an allowlisted per-request origin only alongside
request or session credentials. Each session gets an isolated client, and
credentials are pinned to the session so conflicting later headers fail
authentication. Start a new session or use `fibe_auth_use` / `fibe_auth_set` to
switch intentionally.

### Hosted stateless MCP (`POST /mcp`)

Both Fibe Community and Fibe Enterprise also serve a built-in stateless
Streamable HTTP MCP endpoint at `https://<your-fibe>/mcp` (for example
`https://app.fibe.gg/mcp`) backed by the checksum-pinned `fibe` CLI bundled in
the server image, requiring no local CLI installation. Connect with
`Authorization: Bearer <fibe-api-key>` over `POST` only: the hosted endpoint
assigns no persistent MCP session, offers no standalone `GET` SSE stream,
rejects `X-Fibe-Domain`, `X-Fibe-API-Key`, and local filesystem/profile/shell
tools, and enforces a 4 MiB JSON body limit and 120-second execution limit
(returning HTTP `429` with `Retry-After` under load). Keep dependent
`fibe_pipeline` steps in a single request.

### Audit log

`FIBE_MCP_AUDIT_LOG` is experimental. It writes one JSON line per tool call;
its schema and redaction behavior may change.

## Shell completions

Generate shell completions with the CLI.

**Zsh:**
```bash
fibe completion zsh > "${fpath[1]}/_fibe"
```

**Bash:**
```bash
source <(fibe completion bash)
```

## Webhook filters

Webhook endpoints are an Enterprise feature. `EventFilters` and `ToolFilters`
are keyed by the event names returned by `WebhookEndpoints.EventTypes`
(`fibe webhooks event-types`). For example,
`ToolFilters: map[string][]string{"playground.created": {"deploy"}}` requires
that event's `payload.tool_name` to equal `deploy`. There is no
`mcp.tool.executed` event. Built-in lifecycle publishers omit tool names, so
tool filters on those events block delivery unless a publisher supplies one.

Omitting an event key leaves that filter dimension unrestricted; passing an
explicit empty array matches nothing. Both entity and tool filters must match.
Unknown event keys and blank tool names are rejected with HTTP 422. Use
`--from-file` JSON to pass empty arrays from the CLI.

## API-key resource restrictions

API-key resource restrictions distinguish omission from an empty list. Omit a
`GranularScopes` map entry to keep normal ownership access for that scope;
pass `[]int64{}` to allow no resources. A `nil` slice encodes as `null` and is
invalid.

In the CLI, `--granular-scope monitor:read=` allows no monitored Agents, while
`--granular-scope agents:read=12,15` restricts access to those Agent IDs.
Repeat `--granular-scope` for additional scopes.

### Include future resources created by this key

Use `--include-created` once per granted resource permission. This example
lets the key read Playground 42 and read and write Playgrounds it creates
later. It grants no write access to Playground 42 or delete access to any
Playground. Creating a Playground also requires access to its Host and inputs.

```sh
fibe keys create --label Preview \
  --scope playgrounds:read --scope playgrounds:write \
  --granular-scope playgrounds:read=42 \
  --include-created playgrounds:read --include-created playgrounds:write
```

The same options work with the Go SDK.

```go
key, err := client.APIKeys.Create(ctx, &fibe.APIKeyCreateParams{
    Label:          "Preview",
    Scopes:         []string{"playgrounds:read", "playgrounds:write"},
    GranularScopes: map[string][]int64{"playgrounds:read": {42}},
    IncludeCreated: []string{"playgrounds:read", "playgrounds:write"},
})
```

For MCP, call `fibe_resource_mutate` with these arguments. Remove `dry_run`
to send the request after validation.

```json
{
  "resource": "api_key",
  "operation": "create",
  "dry_run": true,
  "payload": {
    "label": "Preview",
    "scopes": ["playgrounds:read", "playgrounds:write"],
    "granular_scopes": {"playgrounds:read": [42]},
    "include_created": ["playgrounds:read", "playgrounds:write"]
  }
}
```

All three clients encode each opt-in as an empty `created:<permission>` array
in `granular_scopes`. A server that supports these markers is required.
For a permission with the marker, omitting the ID list starts with zero
existing resources. Omitting both retains normal ownership access.
A `manage` opt-in includes every action it covers, including delete.
Another key under the same owner earns no access through this opt-in.
`APIKey.GranularScopes` reports the configured restrictions returned by the
server, excluding dynamically earned IDs.

GitHub App permissions remain separate. Use `github:repositories` with
`github:contents:read|write`, `github:pull_requests:read|write`,
`github:issues:read|write` or `github:actions:read|write` in
`granular_scopes`. Keys carrying `github:*` or `created:*` grants cannot
create or rotate API keys via `/api/api_keys`.

## Local Playground link directory

The CLI and MCP local Playground tools use `PLAYGROUNDS_DIR` for links, the
current selection, Repository paths, and screenshot artifacts. Agent startup
exports an absolute path under its persistent data directory so provider tools
and the file explorer share one location regardless of working directory. An
explicit `--link-dir` flag (or MCP `link_dir` parameter) takes precedence.
Without either, the standalone CLI defaults to `/app/playground`.

The parent of the link directory must be writable by the Agent user, because
linking stages and atomically replaces the whole directory. A writable
`/app/playground` under a root-owned `/app` is not sufficient; use a directory
under writable persistent data instead of changing `/app` ownership or
permissions.

## SDK integration and E2E tests

Set `FIBE_DOMAIN` to the API URL of a disposable test environment and
`FIBE_API_KEY` to an explicitly scoped key for that environment.

| Target edition | Command | Live coverage |
| --- | --- | --- |
| Community | `mage testCommunity` | Shared cases |
| Enterprise | `mage testEnterprise` | Shared and Enterprise-only cases |

Enterprise-only tests declare their prerequisite in Go. See
[SDK integration test editions](TEST_EDITIONS.md) for offline test listing,
Compose E2E runs, and fixture requirements.
