# Fibe MCP Tools Table

Generated from the MCP registry.

- Registered tools: 72
- Advertised with `FIBE_MCP_TOOLS=full`: 71
- Advertised with `FIBE_MCP_TOOLS=core`: 40
- Hidden dispatcher-only tools: 1

`full` advertises every non-hidden registered tool. Hidden tools remain callable through `fibe_call` and `fibe_pipeline`, and `fibe_tools_catalog` reports them with `hidden: true`.

| Tool Name | Tier | Advertised in `full` | Description |
|-----------|------|----------------------|-------------|
| `fibe_agent_defaults_get` | base | yes | Read the authenticated account's Agent default overrides. |
| `fibe_agent_defaults_reset` | base | yes | Clear all account Agent default overrides so installation admin defaults apply. |
| `fibe_agent_defaults_update` | base | yes | Replace the authenticated account's Agent default overrides using the same agent_defaults JSON shape as the profile UI. |
| `fibe_agents_activity` | overseer | yes | Read Agent activity, optionally scoped to a conversation. |
| `fibe_agents_create_conversation` | overseer | yes | Create or update an Agent conversation. |
| `fibe_agents_delete_conversation` | overseer | yes | Delete an Agent conversation. |
| `fibe_agents_duplicate` | overseer | yes | Duplicate an Agent configuration, including inherited authentication. |
| `fibe_agents_interrupt` | overseer | yes | Interrupt a running Agent turn. |
| `fibe_agents_live_state` | overseer | yes | Check conversation-scoped Agent live stream state. |
| `fibe_agents_messages` | overseer | yes | Read Agent messages, optionally scoped to a conversation. |
| `fibe_agents_runtime_status` | overseer | yes | Check Agent reachability, authentication, queue, and processing state. |
| `fibe_agents_send_message` | overseer | yes | Send one text message to an Agent chat, optionally uploading local attachments first. |
| `fibe_agents_start_chat` | overseer | yes | Start or reconnect an Agent chat on host_id_or_name, or on the Host from FIBE_HOST_ID when omitted. |
| `fibe_agents_wait` | overseer | yes | Wait until an Agent turn settles (idle) or its chat runtime becomes reachable, emitting MCP progress notifications. |
| `fibe_artefact_upload` | base | yes | Upload and save a Library artefact (file or inline body) for an Agent or the authenticated account. |
| `fibe_auth_list` | meta | yes | List local Fibe auth profiles available to this MCP server without revealing API keys. |
| `fibe_auth_set` | other | yes | Set a session-scoped API key and/or domain override for this MCP session. |
| `fibe_auth_status` | meta | yes | Show the current MCP session auth target and selected profile, if any. |
| `fibe_auth_use` | meta | yes | Switch this MCP session to a local Fibe auth profile by name, rebuilding the session client immediately. |
| `fibe_call` | meta | yes | Invoke any registered Fibe MCP tool by name, including tools hidden by the current tool tier. Prefer direct tool calls when the concrete tool is advertised. |
| `fibe_doctor` | meta | yes | Run self-diagnostic checks: verify API key validity, server connectivity, SDK version, and user profile. |
| `fibe_env_pack_attachments_get` | base | yes | Read ordered ENV pack attachments, grant status, and desired/applied provenance for a Playground or job-mode Spec (service Specs carry no ENV packs). |
| `fibe_feedbacks_get` | brownfield | yes | Get one feedback entry for the current Agent (identified by FIBE_AGENT_ID), including user comments on artefacts or mutters. |
| `fibe_feedbacks_list` | brownfield | yes | List feedback entries for the current Agent (identified by FIBE_AGENT_ID). |
| `fibe_find_github_repos` | other | yes | Search Personal GitHub installations or a selected verified Team installation. Select an installation when the Team has multiple. |
| `fibe_get_github_token` | other | yes | Request a GitHub credential for the named repository. The server selects the credential. |
| `fibe_gitea_repos_create` | greenfield | yes | Create a managed Gitea repository and matching Fibe Repository. For multi-service switches, batch independent creations with fibe_pipeline before seeding source and applying fibe_playgrounds_switch_template. |
| `fibe_github_repos_create` | greenfield | yes | Create and connect a new GitHub repository and matching Fibe Repository. |
| `fibe_greenfield_create` | greenfield | yes | Create one or more Git repositories and Fibe Repositories, an app-owned template version, and a deployed Playground, wait until it is running, and link it locally. |
| `fibe_help` | meta | yes | Display full CLI help for a Fibe command path, including usage, flags, and examples. |
| `fibe_launch` | greenfield | yes | Launch from exactly one source: template, template version, Spec, Compose YAML, or GitHub repository config. |
| `fibe_local_conversations_get` | local | yes | View one local Codex, Claude Code, or Claude Desktop conversation by UUID or UUID prefix. |
| `fibe_local_conversations_get_message` | local | yes | View one full local conversation message by conversation UUID and message ID. |
| `fibe_local_conversations_list` | local | yes | List local Codex, Claude Code, and Claude Desktop conversations from this machine. |
| `fibe_local_playgrounds_info` | brownfield | yes | Inspect local Playground names, current link state, Git repository roots, URLs, mounts, or details from /opt/fibe/playgrounds or HOST_ROOT. |
| `fibe_local_playgrounds_link` | brownfield | yes | Link local Playground mounts into a working directory and return structured link state (current, repos, urls, mounts). |
| `fibe_logs_follow` | brownfield | yes | Stream live Playground or Task logs as progress notifications. Omitting service streams all services. |
| `fibe_memorize` | base | yes | Create or update an Agent memory grounded in one local source conversation. |
| `fibe_monitor_follow` | overseer | yes | Stream Agent monitor events (message and activity; Enterprise also includes mutter and artefact) as live MCP progress notifications. |
| `fibe_monitor_list` | overseer | yes | List Agent monitor events (message and activity; Enterprise also includes mutter and artefact) with pagination. |
| `fibe_mutter` | base | yes | Create one short mutter for the current Agent (requires FIBE_AGENT_ID): a visible internal note for proof, problem, or blocker updates. |
| `fibe_mutters_get` | overseer | yes | Retrieve an Agent's mutter stream by id_or_name, with optional Playground, query, status, and severity filters. |
| `fibe_pipeline` | meta | yes | Execute multiple Fibe tool calls in one round trip and pass results between them with JSONPath bindings. |
| `fibe_pipeline_result` | meta | yes | Look up a cached result from an earlier fibe_pipeline execution. |
| `fibe_playgrounds_action` | brownfield | yes | Run one Playground lifecycle action: cancel, rollout, hard_restart, stop, start, retry_compose, enable_maintenance, or disable_maintenance. |
| `fibe_playgrounds_debug` | brownfield | yes | Retrieve Playground service, container, port, path, label, status, URL, and recent-log diagnostics. Defaults to mode=summary and refresh=true. |
| `fibe_playgrounds_logs` | brownfield | yes | Retrieve Playground logs. Omitting service returns all services. |
| `fibe_playgrounds_switch_template` | brownfield | yes | Switch a deployed Playground end-to-end: preserve the Playground ID, move it onto a new template shape, provision missing private Gitea or GitHub Repositories for new repositories, roll it out, wait, and diagnose failures. Requires confirm: true in apply mode unless the MCP server runs with --yolo. |
| `fibe_playgrounds_wait` | brownfield | yes | Block and poll until a Playground reaches a target status and, for running Playgrounds by default, reported services are ready. |
| `fibe_repo_status_check` | other | yes | Verify Repository readiness. Results describe repository access and may include runtime writability or fork and mirror guidance. |
| `fibe_resource_delete` | base | yes | Delete a supported Fibe resource by ID, by name for named resources, or by key for secrets. |
| `fibe_resource_get` | base | yes | Get a supported Fibe resource by ID, by name for named resources, or by key for secrets. Playground reads include service_urls and service runtime status. Secret and job_env reads do not reveal plaintext values; artefact_attachment and agent_attachment return base64-encoded file content. |
| `fibe_resource_list` | base | yes | List a supported Fibe resource. Use fibe_schema with resource=list to discover resource names, aliases, and list parameters. |
| `fibe_resource_mutate` | base | yes | Create, update, or run a supported resource-scoped mutation with a payload validated locally against fibe_schema before any API request. Pass dry_run=true to validate only, and confirm=true for destructive routed operations (playground.action, playground.switch_template in apply mode, and template.change in apply mode) unless the MCP server runs with --yolo. |
| `fibe_resource_watch` | base | yes | Watch supported Fibe resource events (currently supports agent resources). |
| `fibe_run` | meta | yes | Last-resort escape hatch: invoke a Fibe CLI command when no dedicated MCP tool fits. Use sparingly. |
| `fibe_schema` | meta | yes | Return JSON Schema definitions and the schema resource catalog. Pass resource=list to discover resources, aliases, and supported operations. |
| `fibe_status` | meta | yes | Show account resource counts (plus quotas and rate limits on Enterprise Personal accounts; Team keys return Playground and Host counts). |
| `fibe_team_git_installation_connect` | other | yes | Connect and verify a Team GitHub organization installation (requires live human GitHub organization-admin authority; never exports tokens). |
| `fibe_team_git_installation_remove` | other | yes | Remove a Team GitHub installation (requires live human authority; reconcile any held Repository operations first). |
| `fibe_team_git_installations_list` | other | yes | List verified Team GitHub organization installations and their authority status without exporting tokens. |
| `fibe_team_principal_create` | other | yes | Create a Team service principal (requires live human Team admin authority). |
| `fibe_team_principal_revoke` | other | yes | Revoke a Team service principal (requires live human Team admin authority). |
| `fibe_team_principals_list` | other | yes | List Team service principals. |
| `fibe_team_repository_operation_adopt` | other | yes | Adopt a verified remote GitHub destination from a Team Repository operation into a Fibe Team Repository (requires a live human credential and verified Team GitHub installation; never overwrites or deletes an unknown destination). |
| `fibe_team_repository_operation_reconcile` | other | yes | Reconcile a pending or unknown Team Repository operation against its remote GitHub destination (requires a live human credential and verified Team GitHub installation; never overwrites or deletes an unknown destination). |
| `fibe_team_repository_operations_list` | other | yes | List Team Repository operation receipts, including pending and unknown outcomes. |
| `fibe_team_runtime_principal_recover` | other | yes | Recover a revoked Team runtime principal (requires live human Team admin authority). Pass an empty replacement_agent_ids list [] to create a replacement without rebinding Agents; replaying an identical completed selection succeeds, while changing the selection returns a conflict. Returns adoption states without exposing runtime key IDs or tokens. |
| `fibe_templates_change` | brownfield | no | Advanced template change tool: preview or apply template patches or full-body replacements (creating a new template version), switch Specs, Playgrounds, or Tasks to existing template versions, and optionally roll out or trigger a fresh Task run. Requires confirm: true in apply mode unless the MCP server runs with --yolo. |
| `fibe_templates_search` | greenfield | yes | Search the template catalog by text (substring, word-prefix, and fuzzy name matching) or case-insensitive regular expression. Regex mode supports up to 160 characters and requires a 3+ character literal token to prefilter candidates. |
| `fibe_tools_catalog` | meta | yes | List every registered Fibe MCP tool, including hidden tools and tools not advertised in the current tier. |
| `fibe_update_name` | base | yes | Rename the current Agent (identified by FIBE_AGENT_ID), for example when the conversation topic changes. |
