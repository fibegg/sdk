# SDK integration test editions

Set `FIBE_DOMAIN` to the API URL of a disposable test environment and
`FIBE_API_KEY` to a normal-user key with explicit scopes. Each Mage edition
command opts in to live tests and passes the target, key, and fixture
environment to the Go suites.

| Target edition | Command | Live coverage |
| --- | --- | --- |
| Community | `mage testCommunity` | Shared cases |
| Enterprise | `mage testEnterprise` | Shared and Enterprise-only cases |

For direct Go runs, set `FIBE_TEST_EDITION=community` or
`FIBE_TEST_EDITION=enterprise`. Leaving `FIBE_TEST_EDITION` unset or setting it
to `full` runs the complete suite.

```sh
# List top-level test names without an installation or credentials.
go test ./integration ./internal/mcpserver -list '^Test'

# Run a focused Community API-key smoke test.
FIBE_TEST_EDITION=community FIBE_INTEGRATION=1 \
  go test ./integration -run '^TestAPIKeys_CRUD$' -count=1 -parallel=1 -timeout=120s
```

Community has a single administrator account. That account can own an
explicitly scoped key and a separate optional wildcard `FIBE_ADMIN_API_KEY` for
admin coverage. Tests that require a second distinct user account run on
Enterprise. Live Community runs verify `/route-manifest.json` on the target
server before using fixtures; listing and Enterprise runs skip this check.

For a focused no-Host smoke test, `TestAPIKeys_CRUD` requires `keys:manage`,
`agents:read`, and `playgrounds:read`. It creates, lists, and deletes API keys
through the SDK. Other tests require their own ordinary API scopes; selecting a
test does not grant scopes. Only explicitly opted-in integration commands may
contact a live API.

Go's standard `-run` flag selects test names and slash-separated subtests. Its
offline `-list` flag (or `mage integrationList`) prints top-level tests,
including MCP tests. Edition checks execute when Go runs the test. The E2E
runner counts a Community skip as an expected edition skip when the test emits
`edition=community: Enterprise prerequisite (<reason>)`. Host, GitHub, and
provider prerequisites retain their existing checks. Provider matrices honor
the existing credential and `CHAT_E2E_CASE` / `CHAT_E2E_CASE_EXCEPT` filters.

## Standard runners and Compose E2E

`mage integrationTest`, `mage chatE2E`, plain `go test ./integration/...`, and
the live GitHub Actions workflow all honor `FIBE_TEST_EDITION`. The workflow
also exposes an `edition` input defaulting to `full`. Normal SDK unit tests
keep all assertions for both editions, including client support for Enterprise
APIs.

From the Fibe workspace root, `./docker-e2e` provisions isolated environments
from `fibe-enterprise/docker-compose.e2e*.yml` and runs the SDK check for one
or both editions:

```sh
E2E_CHECKS=sdk ./docker-e2e --edition both
```

Pass `--edition community` or `--edition enterprise` to run a single edition.
The Compose E2E stack supplies the API target, credentials, and Host fixtures.
Against an existing disposable API target, use the Mage commands above.

## Operator-template launch coverage

`TestOperatorTemplate_LaunchPinnedVersion` launches an existing Admin Template
through the normal SDK endpoint without creating a Library/catalog Template.
Provide `FIBE_TEST_OPERATOR_TEMPLATE_ID`, `FIBE_TEST_OPERATOR_TEMPLATE_VERSION`
(the immutable version number), `FIBE_TEST_OPERATOR_TEMPLATE_VERSION_ID` (the
immutable row ID), and an owned ready `FIBE_TEST_HOST_ID`. The Template must be
self-contained for the fixture Host and require no unprovided variables. The
test requires normal Template launch, Spec read/manage, and Playground
read/manage scopes. Missing fixtures skip; malformed supplied IDs or API and
lineage errors fail. It verifies the returned Spec/Playground pair, selected
Host, and exact source version ID, then cleans up its own resources. Host
runtime deployment is covered by the existing Playground lifecycle tests.

## Writing a test

Write shared tests as ordinary Go tests. An Enterprise-only test starts with
`requireEnterprise(t, "requires a second user account")` or a reason describing
its Enterprise prerequisite. In a mixed test, use `t.Run` and guard the
Enterprise-only subtests before their own fixtures and assertions. Keep
edition-specific parent setup behind an edition check. Live MCP tests call
`requireRealServer(t)` for fixture access after any edition guard.

The Library boundary includes Artefacts, Agent-attached Artefacts, Feedbacks,
and Mutters; their live CLI and MCP checks require Enterprise. Agent chat
messages, activity, and ordinary mounted files remain Community checks. Mixed
Agent flows gate only the Library operations and keep the surrounding core
assertions. The status-summary test remains Community; its sibling that creates
a Secret in the Secret Vault is Enterprise.

The GitHub fixture launch test can bind a designated PAT through Community's
normal browser login, recent-auth, and Git connection flow. Supply the existing
operator's `FIBE_NATIVE_ADMIN_EMAIL` and `FIBE_NATIVE_ADMIN_PASSWORD` (or
`FIBE_NATIVE_EMAIL` / `FIBE_NATIVE_PASSWORD`) when running that opted-in
fixture workflow. The browser account must match the SDK key's user. This uses
an in-memory cookie jar and does not create another account or write a CLI
profile. Enterprise uses its existing fixture setup.
