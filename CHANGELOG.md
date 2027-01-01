# Changelog

All notable changes to the Fibe SDK (`sdk`) and CLI will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.16] - 2027-01-01

### Breaking changes

- Credentials use named profiles only. Replace domain-based store calls with `GetProfile`, `SetProfile`, `ListProfiles` and `DeleteProfile`. Sign in again with `fibe auth login --profile <name> --domain <url>` if you have a domain-only file.
- Launch responses use `spec_id` and `playground_id`. Template admissions use `id`. Removed unused launch name and status fields.
- Async polls require a status envelope. HTTP 422 returns an API error. Webhooks use a flat JSON object, `X-Webhook-Event` and a `sha256=` signature in `X-Webhook-Signature`.

## [0.4.15] - 2027-01-01

### Added

- The Go SDK, CLI and MCP tools support Task revisions and template installation choices.

### Fixed

- Spec updates preserve zero-downtime settings, health checks, build options and branch choices, including explicit clears and false values.
- Compose health check retries can be read as a number or a decimal string.

## [0.4.14] - 2026-12-29

### Changed

- Tightened downloaded file permissions (`0600`) and MCP workspace mirror directory permissions (`0750`).
- Refreshed Community and Enterprise edition route-manifest filtering fixtures (including the Apple association route).
- Updated Go lint and security tool dependencies (`revive` v1.18.0, `gosec` v2.31.0).

## [0.4.13] - 2026-12-25

### Added

- Connect an Agent to a private network through Tailscale, NetBird, ZeroTier,
  or WireGuard from the Go client, CLI, or MCP. Use `--vpn` when creating or
  updating an Agent and `--no-vpn` to disconnect it. Existing Agents keep their
  network settings when you omit these options.
- Check the VPN status and retrieve the ZeroTier device ID with `fibe ag runtime-status`.
  Requires Community 1.0.54 or Enterprise 1.0.72 or later.

## [0.4.12] - 2026-12-24

### Added

- Opt in to access resources created by an API key per permission with Go
  `IncludeCreated`, CLI `--include-created`, or MCP `include_created`.
  Key responses now preserve `granular_scopes` when returned by the server.

### Changed

- Key creation rejects null ID lists and malformed created-resource markers
  locally, including during MCP dry runs.

## [0.4.11] - 2026-12-24

### Changed

- Updated Go module dependencies (`github.com/coder/websocket` v1.8.17, `github.com/spf13/cast` v1.11.0), release/CI GitHub Actions pins, and SDK documentation/route snapshots.

## [0.4.10] - 2026-12-20

### Changed

- Synced the embedded Enterprise route snapshot, guarded against retired Agent visibility, and updated SDK and CLI documentation for current Enterprise and Agent surfaces.

## [0.4.9] - 2026-12-17

### Added

- Schedule one Stop with `stops_at` on Playground creation or update, or use `--stops-at` with `fibe pg create`, `fibe pg update` and `fibe launch --spec`. MCP supports `fibe_resource_mutate` and `fibe_launch` with an existing Spec. Start preserves data volumes and the schedule does not repeat. Requires a server with scheduled Stop support.

## [0.4.8] - 2026-12-17

### Fixed

- The OpenCode integration test for OpenRouter now requests Gemini 3.1 Flash Lite, which is available in the bundled model catalog. SDK and CLI defaults are unchanged.

## [0.4.7] - 2026-12-16

### Changed

- Upgraded Go toolchain requirement to Go `1.27.5` (fixing stdlib CVEs GO-2026-7038, GO-2026-7049, GO-2026-7051, GO-2026-7052) and updated Go dependencies (`mcp-go` v1.10.0, `pflag` v1.1.0, `websocket` v1.8.16, `jsonschema` v6.0.3, `testify` v1.12.1, `golang.org/x/*`, and linter/security tools).

## [0.4.5] - 2026-12-16

### Changed

- Updated documentation links, `WithBaseURL` example, and Homebrew cask homepage from `whats.fibe.gg` to `fibe.gg`, and aligned the source-build Go requirement note with `go.mod` (`1.26.12`).

## [0.4.4] - 2026-12-15

### Fixed

- Compose validation now names the service and offending label for both mapping and list syntax. The SDK, CLI and MCP report field constraints and omit submitted label values from schema errors.

## [0.4.3] - 2026-12-15

### Fixed

- Read Specs and preview Playground template switches when the server suggests an update and returns a quoted template ID.

## [0.4.2] - 2026-12-15

### Fixed

- Preserve shell escapes and line breaks in Compose files and multiline template input.
- Forward embedded query options for fresh Playground diagnostics. Show live probe results alongside retained build logs.

## [0.4.1] - 2026-12-14

### Added

- Inspect Playground deployment progress, observation age and failure evidence. Request cancellation of a specific operation through the SDK, CLI or MCP.
- Preview a Template switch with an inline draft. Request timestamps when reading Playground logs.

### Fixed

- A failed rollout wait now preserves the switch receipt, returns a typed `RolloutWaitError` and exits the CLI with a nonzero status.
- Public server information requests omit credentials.

## [0.4.0] - 2026-12-14

### Added

- `fibe_agents_wait` MCP tool (`target: "idle" | "reachable"`) with live MCP progress notifications.
- `CableService.SubscribePlayground` (`ResourceChannel`, `resource: "Playground"`) and ActionCable push wakeups in `fibe_playgrounds_wait` (falling back automatically to polling when `/cable` is unavailable).
- `Tail`, `Limit`, and `Since` query fields on `fibe.AgentDataParams`, wired into `fibe_agents_messages` and `fibe_agents_activity` for server-side history pagination.
- Scope-based MCP tool advertisement filtering via `/api/me` (`api_key_scopes`) or `FIBE_MCP_SCOPES`, hiding tools and resource enum entries not permitted by the bound API key.
- Loopback `/healthz` endpoint and bound listener URL log line on `fibe mcp serve --http --streamable` for container daemon supervision.

### Changed (Breaking)

- Canonical-only `resource` JSON Schema enums on `fibe_schema`, `fibe_resource_list`, `fibe_resource_get`, `fibe_resource_delete`, `fibe_resource_watch`, and `fibe_resource_mutate` (aliases remain accepted at runtime).
- `fibe_pipeline` now defaults `compact` to `true` (omits `steps` when `return` is set, omits duplicate `result` when `return` is omitted; pass `compact: false` for both). Full outputs remain cached for `fibe_pipeline_result`.
- `fibe_logs_follow` now defaults `format` to `"lines"` instead of `"both"` (pass `format: "both"` or `"events"` for raw events).
- `fibe_local_playgrounds_link` now executes in-process and returns structured `{linked, link_dir, playground, state_file, links, current, repos, urls, mounts}` instead of a CLI `{stdout, stderr, execution_mode}` wrapper.
- `fibe_memorize` no longer duplicates the conversation JSON into `raw_content` on ingest.

## [0.3.28] - 2026-12-14

### Added

- MCP `agent` tool profile (`--tools agent` or `FIBE_MCP_TOOL_PROFILE=agent` with `--tools core`) that omits Agent-irrelevant auth/profile/defaults/watch tools from `tools/list` while keeping them callable via `fibe_call`.
- `FIBE_MCP_EDITION=enterprise` alias for `full` to skip the `/route-manifest.json` startup probe on Enterprise servers.
- Opt-in `compact: true` on `fibe_pipeline` to omit intermediate `steps` when `return` is set (or omit duplicate `result` when `return` is unset) while keeping full step outputs cached for `fibe_pipeline_result`.
- Opt-in `format` (`both` | `lines` | `events`) on `fibe_logs_follow` to avoid duplicating log lines across `events` and `lines`.
- Opt-in `wait`, `wait_timeout`, `wait_interval`, `readiness`, and `diagnose_on_failure` on `fibe_playgrounds_action`.
- Opt-in `save_to_path` on `fibe_resource_get` for `artefact_attachment` and `agent_attachment` (local MCP only) to write attachments to disk instead of returning `content_base64`.
- Opt-in `tail` and `limit` on `fibe_agents_messages` and `fibe_agents_activity` to bound returned history, plus opt-in `wait`/`timeout`/`interval` on `fibe_agents_start_chat` and `fibe_agents_send_message`.
- `view: "summary"` on `fibe_local_playgrounds_info` returning `names`, `current`, `repos`, `urls`, and `mounts` in one call.
- Compact `expected_schema` inside `fibe_resource_mutate` local validation error details so callers can self-correct without a separate `fibe_schema` turn.

### Changed

- Reduced MCP prompt schema footprint by restricting `only`/`output_path` schema advertisement to read-oriented tools (the dispatcher continues accepting them on every tool) and tightening `fibe_pipeline` schema descriptions.

### Fixed

- Propagated MCP `_meta.progressToken` from `CallToolRequest` into the tool execution context so `fibe_playgrounds_wait`, `fibe_logs_follow`, `fibe_monitor_follow`, and `fibe_resource_watch` emit live progress notifications in production.

## [0.3.27] - 2026-12-09

### Added

- Provider subscription remaining-capacity percentages, reset timestamps, and
  API wallet balances or token/cost totals on Agent runtime payloads and CLI/MCP
  Agent views, plus `POST /api/agents/{id}/provider_usage/refresh`.

### Changed

- `fibe auth login --team` now uses first-class `client: "cli"` browser
  workspace authorization (`&team=1`) instead of borrowing the iOS device client
  and performing a secondary `POST /api/api_keys` mint-and-revoke swap. Each
  chosen workspace key is issued directly on approval as `CLI (<hostname>)` with
  the exact scopes approved in the browser.
- Updated SDK, CLI, and MCP contracts for the simplified self-hosted surface and
  explicit domain / Community MCP parity rulings.

## [0.3.26] - 2026-12-07

### Changed

- Rewrote CLI help text, MCP tool descriptions, contract catalogs, and user
  documentation for clearer human readability, aligned them with current
  Community and Enterprise server behavior, and removed pinned release versions
  from prose and install guides.

## [0.3.25] - 2026-12-07

### Fixed

- `fibe playgrounds switch-template --preview` (and the MCP tool) now previews
  the rollout the apply performs. It used to request no rollout, so it showed
  the Playground as unchanged even when the apply redeploys it.

## [0.3.24] - 2026-12-06

### Fixed

- `fibe auth login --team` profiles could not reach Hosts, Playgrounds or most
  other resources (403): the borrowed iPhone approval grants only Agent and
  API-key scopes, whatever the CLI asks for. The CLI now uses each approved key
  to create a full `CLI (<hostname>)` key in the same workspace, saves that
  key and revokes the approved one. If that fails it keeps the approved key and
  says so. Profiles saved by 0.3.23 keep their narrow keys: run
  `fibe auth login --team` again.

## [0.3.23] - 2026-12-06

### Added

- `fibe auth login --team` lets you choose Personal or Team workspaces in the
  browser, so the CLI can use a Team's Hosts, Playgrounds and other
  resources. The plain browser login still creates only a personal key. With
  one workspace chosen, its key is saved to `--profile`; with several,
  Personal keeps `--profile`, each Team gets `<profile>-<team-name>`, and the
  first Team profile becomes active. This is a stopgap: it borrows the
  iPhone app's approval page, so the page, the key labels and Audit Logs say
  "Fibe for iPhone". Installations that do not offer that page get a message
  that says to create a Team API key in the web app instead.

## [0.3.22] - 2026-12-03

### Fixed

- The CLI reads saved profiles inside sandboxes that allow reading
  `~/.config/fibe` but not writing there, such as the default Codex sandbox.
  It used to open the store's lock file for writing even to read, so commands
  an AI assistant ran looked signed out. Writes still take the lock, and the
  store files keep their private modes.

## [0.3.21] - 2026-12-03

### Security

- `--domain` no longer sends a saved key to another installation. The CLI
  sends the selected profile's key, `FIBE_API_KEY` or a `fibe_run` session
  key only when `--domain` names the address that key belongs to; otherwise
  the request goes without a key and the CLI explains why on stderr.
  `fibe auth status` reports the withheld key. Use `--profile` for another
  installation, or pass `--api-key` to pair a key with an address on purpose.
  Commands without `--domain` are unchanged.

## [0.3.20] - 2026-12-03

### Fixed

- The MCP integration test for scoped actions creates its own Host and Agent
  for SSH key generation, connection checks, and chat restart.

## [0.3.19] - 2026-12-01

### Fixed

- Agent validation covers every provider and checks the validation response
  for the disabled Cursor provider.
- The Muti integration test creates a Repository and Spec and verifies that
  the Spec does not retain retired Muti state.

## [0.3.18] - 2026-12-01

### Fixed

- The Task lifecycle integration test now fails if polling ends without a
  terminal Task status.
- The GitHub fixture launch integration tests now log the Playground's failure
  details when it reaches `error` or `failed`.

## [0.3.15] - 2026-11-30

### Added

- Seven live tests cover scoped Spec name lookup, ENV pack and job ENV
  timestamps, Compose parsing and build settings, Spec validation, mounted
  file paths, and template search.

### Changed

- Enterprise-only live tests declare their edition prerequisite in the test.
  `mage integrationList` now lists Go's top-level tests across editions,
  including MCP unit tests. Edition guards apply when tests run.
- The SDK client, CLI, and MCP server retain their existing behavior.

### Removed

- Removed the per-test edition registry, the `go run ./scripts/test-edition`
  selector, and the Docker test runner's `--edition-list` and
  `--edition-evaluate` modes. Test automation that used those commands can use
  `mage integrationList` for top-level names and `mage testCommunity` or
  `mage testEnterprise` for edition-specific execution.

## [0.3.14] - 2026-11-29

### Fixed

- MCP auto mode hides and rejects Task triggering on Community. Ordinary
  Playground creation stays available.

## [0.3.13] - 2026-11-28

### Added

- MCP discovers self-hosted Community route availability and filters tools,
  schemas, and CLI help for that session. Use `--edition full` or
  `FIBE_MCP_EDITION=full` to offer the complete configured tiers.

## [0.3.12] - 2026-11-28

### Fixed

- The GitHub fixture launch test waits up to 105 seconds with its own helper and reports the last observed state on a timeout.

## [0.3.11] - 2026-11-25

### Added

- Run the shared SDK integration and live MCP tests with `mage testCommunity`
  or the complete suite with `mage testEnterprise`. Both editions have an
  offline case listing, and an inventory check requires a declaration for
  every live case.
- Cover launching a pinned operator-template version with an owned Host.
  The Community GitHub fixture uses the existing operator's credentials.

## [0.3.10] - 2026-11-17

### Removed

- Removed Team billing subscriptions from the SDK, CLI, MCP tools and status responses; self-hosted Fibe has no billing.

## [0.3.9] - 2026-11-17

### Removed

- Removed hosted-billing wording and HOST_NOT_FUNDED handling; self-hosted Fibe has no Host funding.

## [0.3.8] - 2026-11-16

### Fixed

- Resolve a bare local Playground name to its `<name>--<id>` folder (after the
  exact folder and exact Spec rules, before the Spec prefix), and point at
  `fibe local playgrounds info --view names` when no Playground matches.

## [0.3.7] - 2026-11-14

### Fixed

- Preserve current SDK response and CLI Agent settings decoder fixtures without
  the obsolete versioned naming-contract wrapper or unused examples.
- Restore the v0.2.45 public API baseline as unmodified generator output from
  that tag; apply the approved v0.3 domain renames only in the historical
  compatibility test and document its provenance accurately.
- Use a nonexistent Playground ID in the MCP action-dispatch test so the case
  does not depend on which Playground holds a small ID.

## [0.3.6] - 2026-11-13

### Removed

- The SDK, CLI and MCP server no longer recognise retired domain names; they
  are handled like any other unknown command, flag, field, tool or key.

### Security

- Require Go 1.26.11 for the net/http MaxBytesReader race fix (GO-2026-6859).

### Fixed

- Use a low-latency OpenAI model for the live OpenCode runtime proof while
  retaining the initial tool probe and all five follow-up turns.
- Bound live integration waits to 90 seconds and wait for owned Agent chat
  purge completion before deleting the Agent (E103).
- Live MCP/CLI GET parity tests create their own resources or use the configured
  suite Host, and fail when those resources cannot be read instead of skipping
  when an unrelated resource disappears.

## [0.3.5] - 2026-11-04

### Fixed

- `fibe local playgrounds link` updates an existing link directory in place
  instead of replacing it with a new directory. Each link is swapped with its own
  rename and `.current_playground.json` is written last. Processes working inside
  the directory (a fibe-agent terminal or agent session) and file watchers keep
  working after a relink, and the command no longer refuses to run from inside
  the directory. Only links are added or removed: regular files and directories
  there are kept, and a link that would replace one is refused instead of
  deleting it.

## [0.3.4] - 2026-11-04

### Added

- `fibe_agents_start_chat` accepts an optional `host_id_or_name`, matching the
  CLI's `--host`. Without it the tool still uses `FIBE_HOST_ID`.

### Changed

- Require Go 1.26.10 for the `crypto/x509` fix (GO-2026-6809). The Homebrew
  cask uses GoReleaser 2.19 `install_steps` (`postflight_steps`) for the same
  macOS quarantine removal, replacing Homebrew's deprecated `postflight`.

### Fixed

- `fibe_run` now runs the CLI with the MCP session's credentials instead of the
  machine's active profile. A selected profile (`--profile` on the server or
  `fibe_auth_use`) is passed by name. Any other key (`--api-key`,
  `FIBE_API_KEY`, `fibe_auth_set` or an HTTP bearer) reaches the child through
  `FIBE_MCP_RUN_API_KEY`, never argv or the tool result.
- HTTP MCP transports without `--allow-local-access` now also deny
  `fibe_memorize` and every `fibe_local_*` tool, as the README already stated.
  stdio is unchanged.
- The README cited a nonexistent `fibe logs follow`; it now points to
  `fibe playgrounds logs --follow` and `fibe tasks logs --follow`.

## [0.3.3] - 2026-10-16

### Fixed

- Local Playground linking, current/repository views, greenfield setup and
  screenshot paths honor `PLAYGROUNDS_DIR`, keeping agent tools and the file
  explorer on the same directory. Explicit link-directory arguments still win;
  standalone callers without the variable retain `/app/playground`.

## [0.3.2] - 2026-10-16

### Fixed

- Local Playground discovery and linking no longer classify a long-running
  environment as a Task because one setup service has `fibe.gg/job_watch=true`.
  Project job mode comes from `x-fibe.gg` runtime metadata; service watch flags
  remain available, and actual Tasks remain hidden from the picker and blocked
  from linking. This fixes mixed environments such as Joan.

## [0.3.0] - 2026-10-15

### Changed

- **Breaking:** coordinated domain rename across the SDK, CLI and MCP server:
  Marquee is now Host, Playspec is now Spec, Prop is now Repository and Trick
  is now Task (Library replaces Scrolls). Commands, flags, fields, SDK services
  and types, MCP tools and environment variables (`HOST_ROOT`,
  `HOST_ROOT_DOMAIN`, `HOST_URL_SCHEME`, `FIBE_HOST_ID`, `FIBE_SPEC_ID`,
  `FIBE_REPOSITORY_ID`) use the new names. Old names fail with replacement
  guidance and no aliases. This release targets installations on the new
  contract; installations still on the previous vocabulary need a 0.2.x CLI.
- **Breaking:** Company is now Team. `fibe company --company-id` is
  `fibe team --team-id`; the twelve `fibe_company_*` MCP tools are
  `fibe_team_*` with a required `team_id`; SDK `Company*` methods and types are
  `Team*`; Repository operations poll `/api/team_repository_operations` and
  decode `team_repository_operation_id`. Old names fail with replacement
  guidance and no aliases.
- ENV pack attachments are per Playground. Spec attachments apply only to
  job-mode Specs (packs for scheduled runs); a non-empty attachment list on a
  service Spec is rejected with 422 `env_pack_spec_job_mode_required`.

### Security

- Require Go 1.26.9 for its standard-library security fixes and pin the E2E
  and candidate CLI build image to that patch release.

### Added

- `fibe playgrounds rerun <id-or-name>` creates a new Playground from an existing
  one through the SDK `Playgrounds.Rerun`, with optional `--name` and
  `--from-file` ENV pack attachment selection (nil preserves the source's
  references, `[]` detaches all). It mirrors `fibe tasks rerun`.
- Live integration coverage for ENV packs across the SDK, CLI binary and MCP
  server (`integration/env_packs_test.go`).
- Team owners, ENV packs and Team repository recovery operations across the
  SDK, CLI and MCP server, including GitHub installation selection.

### Removed

- Product-specific example skill names in CLI help and tests (`fibe-hunks.md`)
  in favour of a neutral `example-skill.md`.

## [0.2.46] - 2026-10-01

- Use Homebrew's default download URL verification, supported by current GoReleaser.

### Added

- Language-neutral public API, CLI, MCP, and reliability contracts for
  additional SDK implementations.
- Security, governance, contribution, support, compatibility, architecture,
  release, SBOM, provenance, and pinned quality-gate infrastructure.

### Changed

- Hardened request execution, retry/idempotency, rate limiting, circuit
  breaking, async polling, multipart upload, downloads, WebSockets, webhooks,
  local stores, MCP authentication, pipelines, audit logging, and filesystem
  operations without changing supported public contracts.
- Updated the minimum toolchain to Go 1.26.8 and upgraded pinned dependencies.

### Fixed

- Repeatable multi-ID granular scopes and explicit empty resource restrictions.
- Current Codex model defaults in credentialed runtime test profiles and help.
- Stable automatic idempotency across retries, negative retry handling,
  bounded body decoding, response draining, same-origin async polling, MCP
  tenant isolation, destructive-command classification, and unsafe local path
  edge cases.

## [0.2.45] - 2026-06-18

### Added

- Local path discovery commands and expanded Git-backed launch integration
  coverage.

### Changed

- Improved local playground linking, repository fixtures, agent defaults, and
  E2E orchestration.

## [0.2.44] - 2026-06-17

### Fixed

- Corrected local playground link discovery and related MCP behavior.

## [0.2.43] - 2026-06-16

### Added

- Progress events and interactive CLI spinners for async operations, waits,
  greenfield creation, launches, and template/playground actions.
- MCP forwarding for SDK progress notifications.

## [0.2.42] - 2026-06-15

### Changed

- Improved `fibe_run` guidance when agents use stale resource syntax.

### Added

- Pipe-hygiene coverage for the MCP stdio transport.

## [0.2.41] - 2026-06-14

### Changed

- Refreshed generated MCP tool documentation and made regeneration
  deterministic.

## [0.2.40] - 2026-06-13

### Added
- **MCP server (`fibe mcp`)**: The `fibe` binary now doubles as a local [Model Context Protocol](https://modelcontextprotocol.io) server so LLM agents can drive Fibe without paying the `fork+exec` cost of invoking the CLI per operation.
  - **`fibe mcp serve`**: stdio transport (default), SSE (`--http :port`), or streamable-HTTP (`--http :port --streamable`).
  - **60 registered dispatcher tools** with a curated agent workflow surface. The default/full tool surface advertises 59 non-hidden tools, while `--tools core` / `FIBE_MCP_TOOLS=core` advertises the 39 meta/base/greenfield/brownfield tools.
  - **`fibe_pipeline`**: compose multiple tool calls in one round-trip with JSONPath bindings, `parallel` blocks, `for_each` fanout, `dry_run` validation. Results cached per session for 5 minutes under a `pipeline_id`; re-query via `fibe_pipeline_result` with a JSONPath projection.
  - **`idempotency_key`** on `fibe_pipeline` is threaded into per-step SDK contexts (sha256 of `key:step_id`) so destructive pipeline retries hit the server-side 24-hour idempotency cache.
  - **Streaming**: `fibe_playgrounds_wait` emits MCP progress notifications per poll tick, and `fibe_logs_follow` streams playground or trick log lines as notifications.
  - **`--yolo` / `FIBE_MCP_YOLO=1`** skips the `confirm:true` gate on destructive tools for non-interactive (CI) use.
  - **Multi-tenant auth** (HTTP transport): resolves API key from a prior session `fibe_auth_use` / `fibe_auth_set`, then `Authorization: Bearer …` or `X-Fibe-API-Key`, then the server-wide default. Each session caches its own `*fibe.Client` with isolated circuit-breaker state.
  - **Structured errors**: `*fibe.APIError` (`code`, `status`, `message`, `request_id`, `details`, `retry_after_seconds`, `idempotent_replayed`) survives intact through MCP tool-error results.
  - **Resources**: `fibe://me`, `fibe://status`, `fibe://schema`, `fibe://schema/{resource}`, `fibe://help/{path}`, `fibe://pipeline/schema`, `fibe://pipelines/{id}`.
  - **Audit log**: set `FIBE_MCP_AUDIT_LOG=/path/to/log.jsonl` (or `stderr`) for one JSON line per tool call with sensitive-arg redaction.
  - **Install helpers**: `fibe mcp install --client {claude-code,claude-desktop,cursor,vscode,antigravity,codex}` merges into existing configs non-destructively; `fibe mcp uninstall` removes cleanly; `fibe mcp config` prints the snippet.
  - Claude Code project installs now target project-root `.mcp.json`, matching Claude Code's project-scoped MCP config.
- **`Client.Playgrounds.LogStream` / `Client.Tricks.LogStream`**: structured ActionCable log streaming backed by the Rails live log channels. The older `LogsStream` line-only wrappers remain for compatibility.
- **`fibe monitor logs <id-or-name>`**: canonical CLI command for continuous playground and trick logs; `playgrounds logs --follow` and `tricks logs --follow` delegate to it.
- **`fibe github-repos create`** CLI command (parity with existing `fibe gitea-repos create`).
- **`fibe playspecs add-mounted-file` / `update-mounted-file` / `remove-mounted-file`** CLI commands.
- **`fibe playspecs add-registry-credential` / `remove-registry-credential`** CLI commands.
- **`fibe schema` command**: LLM agents can now reliably print JSON schemas of what parameters each resource expects.
- **`fibe wait` command**: Block until a playground reaches a specified status without implementing heavy retry loops in agents.
- **`fibe doctor` command**: Easily check SDK configuration, domain, version, and API connectivity.
- **Structured Error Output**: CLI errors are now fully structured JSON or YAML error objects containing an `error` struct with `code`, `message`, `details`, and `request_id`, instead of unstructured text output. Use the `--explain-errors` flag or run with `-o yaml`/`-o json`.
- **System-level properties**: `APIError` now includes `x-request-id` to debug API issues and `x-idempotent-replayed` to verify if a request resulted in cache reuse on the server.
- **Circuit Breaker Protection**: In-memory SDK rate limit tracking and automated circuit breakers are built into the client object for enterprise workloads.
- **Completion command**: Run `fibe completion bash|zsh|fish|powershell` to install shell conveniences.
- **Dashboard Data**: Fetch everything at once using the `/api/status` endpoint and `fibe status`.

### Changed
- **Cross-Service Pagination**: The pagination across all services has been unified to standard offsets via `page` and `per_page` query arguments instead of `limit` and `offset` everywhere.
- **Strong Webhook Security**: `VerifyWebhookSignatureWithMaxAge(r, secret, maxAge)` was added alongside `VerifyWebhookSignature` for replay protection when callers need a payload age limit.
- **HTTP Transport Stability**: Retrying an operation is more resilient now; response bodies are decoded with a 10 MB limit and drained to keep connections reusable.

### Removed
- Removed the experimental `gorilla/websocket` client stream since the standard REST endpoints natively return current playground statuses and history.
- Unnecessary debug flags.
