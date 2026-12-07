# Team recovery and durable operations

Team management and recovery operations are an Enterprise feature and require
an explicit positive Team ID. SDK methods send
`X-Fibe-Expected-Owner-Type: Team` and `X-Fibe-Expected-Owner-ID`, and reject
any response whose owner headers do not match. Standard profile owner checks
remain active; expected-owner headers never grant permissions or turn a
service-principal key into a human credential.

Use a Team-owned human profile or credential for runtime principal recovery,
Repository reconciliation and adoption, and organization GitHub installation
management. The server verifies current membership, role, API key scopes, and
installation permissions on every request. Read-only access follows server
policy.

## CLI

```sh
fibe team --team-id 9 principals list
fibe team --team-id 9 principals create --name "Automation"
fibe team --team-id 9 principals revoke 12
fibe team --team-id 9 principals recover 12 --agent-ids '[23,24]'
fibe team --team-id 9 principals recover 12 --agent-ids '[]'
fibe team --team-id 9 repository-operations list
fibe team --team-id 9 repository-operations reconcile REQUEST_ID --connection-id 42
fibe team --team-id 9 repository-operations adopt REQUEST_ID --connection-id 42
fibe team --team-id 9 git-installations list
fibe team --team-id 9 git-installations connect --installation-id 123 --verification-connection-id 45
fibe team --team-id 9 git-installations remove 42
```

### Runtime principal recovery

`principals recover` also accepts `--from-file` with
`{"replacement_agent_ids": []}`. Omission and `null` are invalid; an explicit
empty list `[]` creates a replacement runtime principal without rebinding any
Agents. Agent IDs must be distinct positive integers.

Replaying the same completed selection returns the replacement principal and
current Agent adoption states. Sending a different selection returns HTTP 409
(`RECOVERY_CONFLICT`). `recovery_status: completed` means recovery has
committed, not that every replacement Agent is already running; adoption may
still be `pending`, `failed`, `unavailable`, or `unknown`. Replay the identical
selection to check updated adoption states.

### Durable Repository operations

Repository operation IDs identify retained requests in the selected Team. List
the retained records, reconcile the remote Repository state, and then
explicitly adopt the confirmed destination. `outcome_unknown` remains until
readback resolves the remote state—never overwrite or delete a destination to
clear uncertainty. Passing `--connection-id` supplies a current Team
installation connection for reauthorization without changing the recorded
destination.

## SDK and MCP

The Go SDK exposes these operations as additive `Client` methods:
`TeamServicePrincipals`, `CreateTeamServicePrincipal`,
`RevokeTeamServicePrincipal`, `RecoverRuntimePrincipal`,
`TeamRepositoryOperations`, `ReconcileTeamRepositoryOperation`,
`AdoptTeamRepositoryOperation`, `TeamGitInstallations`,
`ConnectTeamGitInstallation`, and `RemoveTeamGitInstallation`.

The MCP `other` tier registers the matching `fibe_team_*` tools. On Enterprise,
select `--tools full` or `--tools other,meta` to advertise them (see
[MCP edition discovery](mcp-editions.md)). Every tool requires `team_id`, and
runtime recovery requires `replacement_agent_ids` (including explicit `[]`).
Revoke, recover, adopt, and installation removal require `confirm: true` under
the destructive-operation gate; confirmation never replaces live server
authorization. Use `fibe_tools_catalog` or `fibe_schema` to inspect exact tool
names and schemas.

Typed responses include owner metadata, principal and replacement identities,
Agent adoption states, Repository destination details, and installation status.
They never expose runtime key IDs, key bytes, recovery credentials, or
installation tokens—token export is intentionally outside this interface.

See [`contracts/`](../contracts/README.md) for the executable Go, REST, CLI,
and MCP contract fixtures covering these operations.

## Repository imports

```sh
fibe repositories mirror --url https://github.com/upstream/source --name copy --github-installation-id 501
```

`fibe repositories mirror` runs under the current credential's owner. Team
imports create a private GitHub repository through a verified organization
installation, while Personal imports use the Gitea workflow. Pass
`--github-installation-id` explicitly when multiple installations are
connected. Team imports require `repositories:read` and `repositories:write`
and accept a Team human key or durable service key.

In the Go SDK, `Repositories.Mirror` and `MirrorWithState` retain their
existing signatures and wait for Team completion. `Repositories.MirrorWithParams`
adds `RepositoryMirrorParams.GitHubInstallationID`. The server returns HTTP 202
with an owner-scoped status URL; the SDK polls for the completed canonical
Repository, preserves Personal mirror state, and applies `WithFields` to the
final Repository. Reconciliation errors remain structured API errors. Do not
retry a remote create blindly after a timeout or lost connection—inspect the
retained Team operation first. Reconciliation and adoption require a live human
credential.

Team Repository search, creation, and attachment also accept an explicit
installation ID:

```sh
fibe installations find-repos --github-installation-id 501 -q project
fibe github-repos create --name project --private --github-installation-id 501
fibe repositories attach --repo team-org/project --github-installation-id 501
```

In the Go SDK, `InstallationReposParams` and `GitHubRepoCreateParams` expose
`GitHubInstallationID`, and `Repositories.AttachWithParams` accepts
`RepositoryAttachParams` (while `Attach` stays compatible). Team search queries
the selected verified organization instead of Personal installations. Creation
and attachment accept a Team human or service key, and creation replays verify
the original installation and remote Repository.

In MCP, `fibe_find_github_repos` accepts `github_installation_id`, and
`fibe_resource_mutate` accepts a positive `github_installation_id` for
Repository `attach` and `mirror` payloads (invalid IDs fail schema validation
before HTTP). GitHub repository creation exposes the same optional field, and
`mirror` waits for the completed Team Repository. Passing
`github_installation_id` never grants installation-management or human recovery
permissions to a service key.
