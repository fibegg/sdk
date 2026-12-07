# ENV packs in the SDK, CLI, and MCP

ENV packs are an Enterprise feature that stores ordinary readable string
environment values. Empty strings, quotes, and newlines are preserved. Owner
context comes from the active authenticated profile; updating a pack cannot
transfer ownership.

## Go SDK

`Client.EnvPacks` provides `List`, `Get`, `Create`, `Update`, and `Delete`.
Target attachment methods (`Attachments`, `ReplaceAttachments`,
`ReorderAttachments`, `DetachAttachment`, `RetargetAttachment`, and
`RenewGrant`) accept `playgrounds` or `specs` and numeric target IDs.

ENV packs are attached per Playground. Spec attachments apply only to job-mode
Specs (for scheduled runs); passing a non-empty attachment list on a service
Spec fails with HTTP 422 (`env_pack_spec_job_mode_required`).
`Playgrounds.Rerun` and `Tasks.RerunWithParamsByIdentifier` preserve source
attachments through the server's rerun endpoint.

`EnvPackAttachmentsParams.Attachments` and creation/update `EnvPackAttachments`
fields are pointers to slices:

- `nil` omits the field: creation inherits job-mode Spec defaults, updates keep
  existing attachments, and reruns keep the source's attachments.
- A pointer to an empty slice sends `[]` and detaches all packs.
- On `EnvPackAttachmentInput`, `ServiceNames: nil` targets all services; a
  present empty list is rejected.

Public types expose no writable grantor or position fields.

```go
empty := []fibe.EnvPackAttachmentInput{}
_, err := client.EnvPacks.ReplaceAttachments(ctx, "playgrounds", id,
    &fibe.EnvPackAttachmentsParams{Attachments: &empty})
```

## CLI

Manage packs with `fibe env-packs list`, `get`, `create`, `update`, and
`delete`. Creation and update read JSON or YAML from `--from-file`; `--name`
overrides the pack name and update `--version` supplies the expected version.
`delete` prompts for confirmation unless `--yes` is passed. Because ENV packs
store readable values rather than Secrets, no reveal flag applies.

```sh
fibe env-packs create --from-file pack.json
fibe env-packs update 42 --from-file updated-pack.json --version 3
fibe env-packs attachments get playgrounds 129
fibe env-packs attachments set playgrounds 129 --from-file attachments.json
fibe env-packs attachments reorder playgrounds 129 --order 71,42
fibe env-packs attachments retarget playgrounds 129 42 --services web,jobs
fibe env-packs attachments retarget playgrounds 129 42 --all-services
fibe env-packs attachments detach playgrounds 129 42
fibe env-packs attachments renew playgrounds 129 42
fibe playgrounds rerun 129
fibe playgrounds rerun my-app --name my-app-copy
fibe playgrounds rerun 129 --from-file attachments.json
fibe tasks rerun 77 --from-file attachments.json
```

In `attachments.json`, `env_pack_attachments: []` detaches all packs, while an
omitted or `null` field keeps existing attachments. Playground and job-mode
Spec creation/update, `fibe playgrounds rerun`, and Task trigger/rerun accept
the same `env_pack_attachments` field via `--from-file`. `attachments renew`
resolves the attached pack ID into its attachment ID without fabricating grant
identity.

`fibe playgrounds rerun <id-or-name>` creates a new Playground from an existing
one, mirroring `fibe tasks rerun` for job-mode Tasks. It resolves the source
and calls `Playgrounds.Rerun`. Omitting `env_pack_attachments` preserves the
source's attachments and original grants; `[]` attaches no packs; a non-empty
list attaches those packs in order. Use `--name` to name the new Playground.
The source Playground is not modified, and the command sends only the fields
you supply.

## MCP

ENV pack routes are available on Enterprise. See
[MCP edition discovery](mcp-editions.md).

- Use `fibe_schema(resource: "env_pack")` to inspect schemas.
- `fibe_resource_list`, `fibe_resource_get`, and `fibe_resource_delete` support
  `env_pack`.
- `fibe_resource_mutate` supports `env_pack` operations (`create`, `update`,
  `attachments_replace`, `attachments_reorder`, `attachment_detach`,
  `attachment_retarget`, and `grant_renew`) as well as `env_pack_attachments`
  on Playground `rerun` and Task `trigger`/`rerun`.
- `fibe_env_pack_attachments_get` reads target attachment provenance.
- Mutation dry-runs validate `nil`/empty semantics, key/value rules, and
  grant-field restrictions locally.

All clients share server precedence, authorization, and snapshot rules. Changes
to a pack or attachment list take effect on the next explicit runtime
operation; automatic repair keeps the last applied values.

## Attaching ENV packs on launch

You can attach ENV packs when launching through the optional
`EnvPackAttachments` pointer on `LaunchParams`, `ImportTemplateLaunchParams`,
and `GreenfieldCreateParams`. `nil` inherits defaults, and a pointer to an
empty slice opts out and attaches no packs. Templates themselves do not store
attached ENV packs.

From the CLI, pass an ordered JSON array or `@file`:

```sh
fibe launch --env-pack-attachments '[{"env_pack_id":7,"service_names":["web"]}]'
```

Pass `[]` to opt out, or omit the flag (or pass `null`) to inherit defaults.
The MCP `fibe_launch` tool accepts the same `env_pack_attachments` field for
Compose, Repository, Template, Template-version, and Spec sources. Unknown
grantor fields, duplicate pack IDs, and empty `service_names` arrays fail
validation before sending a request.
