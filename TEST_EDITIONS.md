# SDK integration test editions

Set `FIBE_DOMAIN` to the API URL of a disposable test environment and
`FIBE_API_KEY` to a normal-user key with explicit scopes. Each Mage edition command
opts in to live tests and passes the target, key, and fixture environment to
the Go suites.

| Target edition | Command | Live coverage |
| --- | --- | --- |
| Community | `mage testCommunity` | Shared cases |
| Enterprise | `mage testEnterprise` | Shared and Enterprise-only cases |

For direct Go runs, set `FIBE_TEST_EDITION=community` or
`FIBE_TEST_EDITION=enterprise`. Existing invocations with the edition unset
or set to `full` retain the default complete suite.

```sh
# List top-level test names without an installation or credentials.
go test ./integration ./internal/mcpserver -list '^Test'

# Run a focused Community API-key smoke.
FIBE_TEST_EDITION=community FIBE_INTEGRATION=1 \
  go test ./integration -run '^TestAPIKeys_CRUD$' -count=1 -parallel=1 -timeout=120s
```

Community has one administrator Player. The same Player can own an explicitly
scoped key and a separate optional wildcard `FIBE_ADMIN_API_KEY` for admin
coverage. Tests that require a second real Player run in Enterprise. Live
Community setup checks the public `/route-manifest.json` for the target edition
before using its fixtures. Listing and Enterprise runs omit the check.

For a focused no-Host smoke, `TestAPIKeys_CRUD` needs `keys:manage`, `agents:read`
and `playgrounds:read`. It creates, lists and deletes API keys using the real SDK.
Other tests need their own ordinary API scopes; selection does not grant them.
Only explicitly opted-in integration commands may contact a live API.

Go's standard `-run` selects test names and slash-separated subtests. Its
offline `-list` prints top-level tests, including MCP unit tests. Edition
checks execute when Go runs the test. The harness counts a Community skip as
an expected edition skip when the test emits
`edition=community: Enterprise prerequisite (<reason>)`. Host, GitHub and
provider prerequisites retain their existing checks. Provider matrices honor
the existing credential and `CHAT_E2E_CASE` / `CHAT_E2E_CASE_EXCEPT` filters.

## Standard runners and the external harness

`mage integrationTest`, `mage chatE2E`, plain `go test ./integration/...`, and the
live GitHub Actions workflow honor the same environment variable. The workflow
also exposes an edition choice, defaulting to `full`. Normal SDK unit tests keep
all assertions for both editions, including client support for Enterprise APIs.

The external Docker E2E harness can provision isolated environments and run
the SDK stage for both editions:

```sh
FIBE_WORKSPACE_ROOT="$PWD" node docker-e2e-harness/native/run.mjs --edition both --only sdk
```

Use `--edition community` or `--edition enterprise` to select a single
edition. The harness supplies the API target, credentials, and Host fixtures.
For an existing disposable API target, use the Mage commands above.

## Operator-template launch coverage

`TestOperatorTemplate_LaunchPinnedVersion` launches a pre-existing Admin template
through the normal SDK endpoint without creating a Library/catalogue template.
Provide `FIBE_TEST_OPERATOR_TEMPLATE_ID`, `FIBE_TEST_OPERATOR_TEMPLATE_VERSION`
(the immutable version number), `FIBE_TEST_OPERATOR_TEMPLATE_VERSION_ID`
(the immutable row ID), and an owned ready `FIBE_TEST_HOST_ID`. The template must
be self-contained for the fixture Host and require no unprovided variables. The
case requires normal template launch, Spec read/manage and Playground read/manage
scopes. Missing fixtures skip; malformed supplied IDs or API/lineage errors fail.
It checks the returned Spec/Playground pair, selected Host and exact source
version ID, then deletes its own resources. Host runtime deployment is covered
by the existing Playground lifecycle tests.

## Writing a test

Write shared tests as ordinary Go tests. An Enterprise-only test starts with
`requireEnterprise(t, "requires a distinct second Player")` or a reason for
its own prerequisite. In a mixed test, use ordinary `t.Run` and guard the
Enterprise-only children before their own fixtures and assertions. Keep
edition-specific parent setup behind an edition check. Live MCP tests use
`requireRealServer(t)` for fixture access, after any edition guard.

The Library boundary includes Artefacts, Agent-attached Artefacts, Feedbacks and
Mutters. Their live CLI and MCP checks require Enterprise. Agent chat messages,
activity and ordinary mounted files remain Community checks. Mixed Agent flows
gate only the Library operations and retain the surrounding core assertions.
The status-summary case remains Community; its sibling that creates a Vault
secret is Enterprise.

The GitHub fixture launch test can bind the designated PAT through Community's
normal browser login, recent-auth and Git connection endpoint. Supply the
existing operator's `FIBE_NATIVE_ADMIN_EMAIL` and `FIBE_NATIVE_ADMIN_PASSWORD`
(or `FIBE_NATIVE_EMAIL` / `FIBE_NATIVE_PASSWORD`) when running that opted-in
fixture workflow. The browser identity must match the SDK key's Player. This
uses an in-memory cookie jar and does not create another Player or write a CLI
profile. Enterprise uses the existing fixture setup.
