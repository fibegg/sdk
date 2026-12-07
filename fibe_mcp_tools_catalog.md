# Fibe MCP Tools Catalog

Generated from the MCP registry.

- Registered tools: 71
- Advertised with `FIBE_MCP_TOOLS=full`: 70
- Advertised with `FIBE_MCP_TOOLS=core`: 40
- Hidden dispatcher-only tools: 1

`full` advertises every non-hidden registered tool. Hidden tools remain callable through `fibe_call` and `fibe_pipeline`, and `fibe_tools_catalog` reports them with `hidden: true`.

## `fibe_agent_defaults_get`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Read the authenticated account's Agent default overrides.

## `fibe_agent_defaults_reset`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Clear all account Agent default overrides so installation admin defaults apply.

## `fibe_agent_defaults_update`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Replace the authenticated account's Agent default overrides using the same agent_defaults JSON shape as the profile UI.

### Input Schema
```json
{
  "properties": {
    "agent_defaults": {
      "description": "Account Agent defaults object; use provider_overrides.{provider}.cli_version for per-provider CLI pins and default_mounted_files for runtime files.",
      "properties": {},
      "type": "object"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "agent_defaults"
  ],
  "type": "object"
}
```

## `fibe_agents_activity`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:OVERSEER] Read Agent activity, optionally scoped to a conversation.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "conversation_id": {
      "description": "Specific conversation or thread ID.",
      "type": "string"
    },
    "id_or_name": {
      "description": "Agent ID or name.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_agents_create_conversation`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Create or update an Agent conversation.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "conversation_id": {
      "description": "Specific conversation or thread ID.",
      "type": "string"
    },
    "id_or_name": {
      "description": "Agent ID or name.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "title": {
      "description": "Optional human-readable conversation title.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name",
    "conversation_id"
  ],
  "type": "object"
}
```

## `fibe_agents_delete_conversation`
**Tier:** overseer | **Hidden:** false | **Destructive:** true | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Delete an Agent conversation.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "conversation_id": {
      "description": "Specific conversation or thread ID.",
      "type": "string"
    },
    "id_or_name": {
      "description": "Agent ID or name.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name",
    "conversation_id"
  ],
  "type": "object"
}
```

## `fibe_agents_duplicate`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** false

### Description
[MODE:OVERSEER] Duplicate an Agent configuration, including inherited authentication.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "id_or_name": {
      "description": "Agent ID or name.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_agents_interrupt`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Interrupt a running Agent turn.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "conversation_id": {
      "description": "Specific conversation or thread ID.",
      "type": "string"
    },
    "id_or_name": {
      "description": "Agent ID or name.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_agents_live_state`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:OVERSEER] Check conversation-scoped Agent live stream state.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "conversation_id": {
      "description": "Specific conversation or thread ID.",
      "type": "string"
    },
    "id_or_name": {
      "description": "Agent ID or name.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_agents_messages`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:OVERSEER] Read Agent messages, optionally scoped to a conversation.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "conversation_id": {
      "description": "Specific conversation or thread ID.",
      "type": "string"
    },
    "id_or_name": {
      "description": "Agent ID or name.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_agents_runtime_status`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:OVERSEER] Check Agent reachability, authentication, queue, and processing state.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "id_or_name": {
      "description": "Agent ID or name.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_agents_send_message`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:OVERSEER] Send one text message to an Agent chat, optionally uploading local attachments first.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "attachment_filenames": {
      "description": "Optional runtime attachment filenames returned by a previous upload.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "attachment_paths": {
      "description": "Optional local file paths to upload before sending (local MCP only).",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "busy_policy": {
      "description": "Optional runtime busy behavior: queue or reject.",
      "type": "string"
    },
    "conversation_id": {
      "description": "Optional conversation or thread ID.",
      "type": "string"
    },
    "id_or_name": {
      "description": "Agent ID or name.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "images": {
      "description": "Optional image payloads to send to the runtime, such as data URLs.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "text": {
      "description": "Text message to send to the Agent.",
      "minLength": 1,
      "type": "string"
    }
  },
  "required": [
    "id_or_name",
    "text"
  ],
  "type": "object"
}
```

## `fibe_agents_start_chat`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Start or reconnect an Agent chat on host_id_or_name, or on the Host from FIBE_HOST_ID when omitted.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "host_id_or_name": {
      "description": "Optional target Host ID or name. Defaults to the Host from FIBE_HOST_ID.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "id_or_name": {
      "description": "Agent ID or name.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_artefact_upload`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Upload and save a Library artefact (file or inline body) for an Agent or the authenticated account.

### Input Schema
```json
{
  "properties": {
    "agent_id_or_name": {
      "description": "Optional Agent ID or name; defaults to FIBE_AGENT_ID when set, otherwise creates an account-owned artefact.",
      "type": "string"
    },
    "body": {
      "description": "Inline body for body-only artefacts.",
      "type": "string"
    },
    "content_base64": {
      "description": "Base64-encoded file content.",
      "type": "string"
    },
    "content_path": {
      "description": "Absolute local file path to read (local MCP only).",
      "type": "string"
    },
    "content_text": {
      "description": "Alias for body.",
      "type": "string"
    },
    "description": {
      "description": "Optional human-readable description.",
      "type": "string"
    },
    "filename": {
      "description": "Target filename; defaults to name when omitted (or artefact.md).",
      "type": "string"
    },
    "name": {
      "description": "Artefact display name. Also used as the filename fallback.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "playground_id_or_name": {
      "description": "Optional Playground ID or name to associate with the artefact.",
      "type": "string"
    },
    "skill": {
      "description": "Expose this artefact as a skill.",
      "type": "boolean"
    },
    "skill_enabled": {
      "description": "Enable this artefact skill by default.",
      "type": "boolean"
    }
  },
  "required": [
    "name"
  ],
  "type": "object"
}
```

## `fibe_auth_list`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] List local Fibe auth profiles available to this MCP server without revealing API keys.

## `fibe_auth_set`
**Tier:** other | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Set a session-scoped API key and/or domain override for this MCP session.

### Input Schema
```json
{
  "properties": {
    "api_key": {
      "description": "Fibe API key, for example fibe_live_... or fibe_test_....",
      "type": "string"
    },
    "domain": {
      "description": "API domain override. When omitted, keeps the current session or server default domain.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "validate": {
      "description": "Ping /api/me with the new credentials before saving (default: true).",
      "type": "boolean"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_auth_status`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Show the current MCP session auth target and selected profile, if any.

## `fibe_auth_use`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Switch this MCP session to a local Fibe auth profile by name, rebuilding the session client immediately.

### Input Schema
```json
{
  "properties": {
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "profile": {
      "description": "Local Fibe auth profile name, for example default, staging, local, or a feature-env profile.",
      "type": "string"
    },
    "validate": {
      "description": "Ping /api/me with the selected profile before saving (default: true).",
      "type": "boolean"
    }
  },
  "required": [
    "profile"
  ],
  "type": "object"
}
```

## `fibe_call`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Invoke any registered Fibe MCP tool by name, including tools hidden by the current tool tier. Prefer direct tool calls when the concrete tool is advertised.

### Input Schema
```json
{
  "properties": {
    "args": {
      "description": "Target tool's arguments object.",
      "properties": {},
      "type": "object"
    },
    "confirm": {
      "description": "Forwarded as args.confirm for destructive tools.",
      "type": "boolean"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "tool": {
      "description": "Target tool name, for example fibe_playgrounds_debug.",
      "type": "string"
    }
  },
  "required": [
    "tool"
  ],
  "type": "object"
}
```

## `fibe_doctor`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Run self-diagnostic checks: verify API key validity, server connectivity, SDK version, and user profile.

## `fibe_env_pack_attachments_get`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Read ordered ENV pack attachments, grant status, and desired/applied provenance for a Playground or job-mode Spec (service Specs carry no ENV packs).

### Input Schema
```json
{
  "properties": {
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "target": {
      "description": "Target resource type: playgrounds or specs.",
      "enum": [
        "playgrounds",
        "specs"
      ],
      "type": "string"
    },
    "target_id": {
      "description": "Target Playground or Spec ID.",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "target",
    "target_id"
  ],
  "type": "object"
}
```

## `fibe_feedbacks_get`
**Tier:** brownfield | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:OVERSEER] Get one feedback entry for the current Agent (identified by FIBE_AGENT_ID), including user comments on artefacts or mutters.

### Input Schema
```json
{
  "properties": {
    "feedback_id": {
      "description": "Feedback ID",
      "minimum": 1,
      "type": "number"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "feedback_id"
  ],
  "type": "object"
}
```

## `fibe_feedbacks_list`
**Tier:** brownfield | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:OVERSEER] List feedback entries for the current Agent (identified by FIBE_AGENT_ID).

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "created_after": {
      "description": "Filter to feedback created at or after this ISO 8601 timestamp.",
      "type": "string"
    },
    "created_before": {
      "description": "Filter to feedback created at or before this ISO 8601 timestamp.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "page": {
      "description": "Page number.",
      "minimum": 1,
      "type": "integer"
    },
    "per_page": {
      "description": "Number of results per page.",
      "minimum": 1,
      "type": "integer"
    },
    "playground_id_or_name": {
      "description": "Optional Playground ID or slug-safe name filter.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "query": {
      "description": "Search across comment, selected_text, and context.",
      "type": "string"
    },
    "sort": {
      "description": "Sort order, for example created_at_desc.",
      "type": "string"
    },
    "source_id": {
      "description": "Filter by source identifier.",
      "type": "string"
    },
    "source_type": {
      "description": "Filter by feedback source type.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## `fibe_find_github_repos`
**Tier:** other | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Search Personal GitHub installations or a selected verified Team installation. Select an installation when the Team has multiple.

### Input Schema
```json
{
  "properties": {
    "github_installation_id": {
      "description": "Verified Team GitHub installation ID; required when multiple installations are connected.",
      "minimum": 1,
      "type": "number"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "page": {
      "description": "Page number (default: 1).",
      "minimum": 1,
      "type": "number"
    },
    "per_page": {
      "description": "Results per page (default: 30, max: 100).",
      "minimum": 1,
      "type": "number"
    },
    "q": {
      "description": "Search query filtering by repository name. Optional; omit to list all accessible repositories.",
      "type": "string"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_get_github_token`
**Tier:** other | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Request a GitHub credential for the named repository. The server selects the credential.

### Input Schema
```json
{
  "properties": {
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "repo": {
      "description": "Full GitHub repository name, for example owner/repo.",
      "type": "string"
    }
  },
  "required": [
    "repo"
  ],
  "type": "object"
}
```

## `fibe_gitea_repos_create`
**Tier:** greenfield | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:GREENFIELD] Create a managed Gitea repository and matching Fibe Repository. For multi-service switches, batch independent creations with fibe_pipeline before seeding source and applying fibe_playgrounds_switch_template.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "auto_init": {
      "description": "Initialize the Git repository with default files.",
      "type": [
        "null",
        "boolean"
      ]
    },
    "description": {
      "description": "Optional description.",
      "type": [
        "null",
        "string"
      ]
    },
    "name": {
      "description": "Resource name.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "private": {
      "description": "Whether the Git repository is private.",
      "type": [
        "null",
        "boolean"
      ]
    }
  },
  "required": [
    "name"
  ],
  "type": "object"
}
```

## `fibe_github_repos_create`
**Tier:** greenfield | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:GREENFIELD] Create and connect a new GitHub repository and matching Fibe Repository.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "auto_init": {
      "description": "Initialize the Git repository with default files.",
      "type": [
        "null",
        "boolean"
      ]
    },
    "description": {
      "description": "Optional description.",
      "type": [
        "null",
        "string"
      ]
    },
    "github_installation_id": {
      "description": "GitHub Installation ID",
      "minimum": 1,
      "type": "integer"
    },
    "name": {
      "description": "Resource name.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "private": {
      "description": "Whether the Git repository is private.",
      "type": [
        "null",
        "boolean"
      ]
    }
  },
  "required": [
    "name"
  ],
  "type": "object"
}
```

## `fibe_greenfield_create`
**Tier:** greenfield | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:GREENFIELD] Create one or more Git repositories and Fibe Repositories, an app-owned template version, and a deployed Playground, wait until it is running, and link it locally.

### Input Schema
```json
{
  "properties": {
    "config_path": {
      "description": "Config file path inside the GitHub repository. Optional; defaults to fibe.yml, fibe.yaml, docker-compose.yml, or docker-compose.yaml.",
      "type": "string"
    },
    "git_provider": {
      "description": "Destination Git provider: gitea or github. Optional; defaults to gitea here (pass github on Community or Enterprise Teams).",
      "enum": [
        "gitea",
        "github"
      ],
      "type": "string"
    },
    "github_account": {
      "description": "GitHub App installation account owner to use when multiple installations are connected.",
      "type": "string"
    },
    "github_installation_id": {
      "description": "GitHub App installation ID to use when multiple installations are connected.",
      "minimum": 1,
      "type": "number"
    },
    "github_ref": {
      "description": "Git branch, tag, or commit for the config file. Optional.",
      "type": "string"
    },
    "host_id_or_name": {
      "description": "Target Host ID or name. Optional; defaults to FIBE_HOST_ID or the sole launchable Host.",
      "type": "string"
    },
    "name": {
      "description": "Repository/app name; must be unique. Optional when repository_url is provided (inferred from the repository name).",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "private": {
      "description": "Create the destination repository as private. Optional; Fibe defaults Gitea greenfield repositories to private.",
      "type": "boolean"
    },
    "repository_url": {
      "description": "GitHub repository as owner/repo, owner/repo@ref, or https://github.com/owner/repo. Optional alternative to template inputs.",
      "type": "string"
    },
    "service_subdomains": {
      "description": "Exposed service subdomain overrides, for example {\"app\":\"my-app\",\"admin\":\"my-app-admin\"}. Optional.",
      "properties": {},
      "type": "object"
    },
    "template_body": {
      "description": "Template YAML body to use directly. Optional; cannot be combined with template_id_or_name, template_version_id, or version.",
      "type": "string"
    },
    "template_body_path": {
      "description": "Absolute local path to a template YAML file (local MCP only). Optional; cannot be combined with template_body, template_id_or_name, template_version_id, or version.",
      "type": "string"
    },
    "template_id_or_name": {
      "description": "Template ID or name to use. Optional; defaults to the base template.",
      "type": "string"
    },
    "template_version_id": {
      "description": "Exact template version ID to use. Optional; cannot be combined with template_id_or_name or version.",
      "minimum": 1,
      "type": "number"
    },
    "variables": {
      "description": "Template variables map, for example {\"app_name\":\"Tower\"}. Optional.",
      "properties": {},
      "type": "object"
    },
    "version": {
      "description": "Template version tag or number for template_id_or_name, for example v1. Optional; defaults to the latest available version.",
      "type": "string"
    },
    "wait_timeout": {
      "description": "Maximum wait duration such as 10m (default: 10m). Optional.",
      "type": "string"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_help`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Display full CLI help for a Fibe command path, including usage, flags, and examples.

### Input Schema
```json
{
  "properties": {
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "path": {
      "description": "Space-separated command path, for example \"playgrounds create\". Omit or pass an empty string for root help.",
      "type": "string"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_launch`
**Tier:** greenfield | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:GREENFIELD] Launch from exactly one source: template, template version, Spec, Compose YAML, or GitHub repository config.

### Input Schema
```json
{
  "properties": {
    "compose_yaml": {
      "description": "Docker Compose or Fibe YAML content. Optional alternative to repository_url.",
      "type": "string"
    },
    "compose_yaml_path": {
      "description": "Absolute local path to Docker Compose or Fibe YAML (local MCP only). Optional alternative to compose_yaml or repository_url.",
      "type": "string"
    },
    "config_path": {
      "description": "Config file path inside the GitHub repository. Optional; defaults to fibe.yml, fibe.yaml, docker-compose.yml, or docker-compose.yaml.",
      "type": "string"
    },
    "create_playground": {
      "description": "Control Playground creation on Compose or repository launches. When omitted or true, a Host is resolved and a Playground is created; pass false to create only the Spec.",
      "type": "boolean"
    },
    "diagnose_on_failure": {
      "description": "Accepted for compatibility; unused by fibe_launch. Call fibe_playgrounds_debug to inspect failures.",
      "type": "boolean"
    },
    "env_overrides": {
      "description": "Runtime environment overrides for the created Playground (not used with spec_id_or_name).",
      "properties": {},
      "type": "object"
    },
    "env_pack_attachments": {
      "description": "Ordered ENV pack references for a Playground or job-mode Spec (service Specs reject non-empty lists with 422). Omit or pass null to preserve or inherit; pass [] to detach all packs.",
      "items": {
        "additionalProperties": false,
        "properties": {
          "env_pack_id": {
            "description": "ENV pack ID.",
            "minimum": 1,
            "type": "integer"
          },
          "service_names": {
            "description": "Optional Compose service names this ENV pack applies to. Omit or pass null for all services; an empty array is invalid.",
            "items": {
              "minLength": 1,
              "type": "string"
            },
            "minItems": 1,
            "type": [
              "array",
              "null"
            ],
            "uniqueItems": true
          }
        },
        "required": [
          "env_pack_id"
        ],
        "type": "object"
      },
      "type": [
        "array",
        "null"
      ]
    },
    "github_account": {
      "description": "GitHub App installation account owner to use when multiple installations are connected.",
      "type": "string"
    },
    "github_installation_id": {
      "description": "GitHub App installation ID to use when multiple installations are connected.",
      "minimum": 1,
      "type": "number"
    },
    "github_ref": {
      "description": "Git branch, tag, or commit for the config file. Optional.",
      "type": "string"
    },
    "host_id_or_name": {
      "description": "Target Host ID or name. Falls back to FIBE_HOST_ID or the sole launchable Host when omitted. Pass create_playground: false on Compose or repository launches to create only the Spec without a Host.",
      "type": "string"
    },
    "job_mode": {
      "description": "Create as a Task instead of a Playground (Compose or repository launches only; requires a resolvable Host).",
      "type": "boolean"
    },
    "name": {
      "description": "Launch name. Optional when repository_url is provided (inferred from the repository name).",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "persist_volumes": {
      "description": "Persist Docker volumes across Task or Playground recreations (not used with spec_id_or_name). Optional; when omitted, the server infers from named Compose volumes.",
      "type": "boolean"
    },
    "repository_mappings": {
      "description": "Map repository URL to Repository ID or name (Compose or repository launches only). Optional.",
      "properties": {},
      "type": "object"
    },
    "repository_url": {
      "description": "GitHub repository as owner/repo, owner/repo@ref, or https://github.com/owner/repo. Optional alternative to compose_yaml.",
      "type": "string"
    },
    "response_mode": {
      "description": "Accepted for compatibility; unused by fibe_launch.",
      "enum": [
        "summary",
        "full"
      ],
      "type": "string"
    },
    "service_subdomains": {
      "description": "Per-service subdomain overrides (not used with spec_id_or_name).",
      "properties": {},
      "type": "object"
    },
    "services": {
      "description": "Per-service runtime Playground configuration overrides.",
      "properties": {},
      "type": "object"
    },
    "spec_id_or_name": {
      "description": "Existing Spec ID or name. Mutually exclusive with other source fields. Note: env_overrides, service_subdomains, persist_volumes, variables, and job_mode do not apply when launching an existing Spec.",
      "type": "string"
    },
    "template_id_or_name": {
      "description": "Template ID or name. Mutually exclusive with template_version_id, spec_id_or_name, compose_yaml, compose_yaml_path, and repository_url; without version, uses the latest template version.",
      "type": "string"
    },
    "template_version_id": {
      "description": "Exact template version ID. Mutually exclusive with other source fields.",
      "minimum": 1,
      "type": "number"
    },
    "variables": {
      "description": "Template variables map for Fibe template compilation (not used with spec_id_or_name). Optional.",
      "properties": {},
      "type": "object"
    },
    "version": {
      "description": "Template version number for template_id_or_name. Optional; defaults to the latest available version.",
      "type": "number"
    },
    "wait": {
      "description": "Accepted for compatibility; fibe_launch returns immediately after creation. Call fibe_playgrounds_wait to poll readiness.",
      "type": "boolean"
    },
    "wait_timeout_seconds": {
      "description": "Accepted for compatibility; unused by fibe_launch. Use fibe_playgrounds_wait to set a readiness timeout.",
      "minimum": 1,
      "type": "number"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_local_conversations_get`
**Tier:** local | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] View one local Codex, Claude Code, or Claude Desktop conversation by UUID or UUID prefix.

### Input Schema
```json
{
  "properties": {
    "assistant_message_limit": {
      "description": "Maximum characters per assistant message preview. Default 10000; pass 0 for no limit.",
      "type": "number"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "user_message_limit": {
      "description": "Maximum characters per user message preview. Default 5000; pass 0 for no limit.",
      "type": "number"
    },
    "uuid": {
      "description": "Conversation UUID or unique UUID prefix from fibe_local_conversations_list.",
      "type": "string"
    },
    "view": {
      "description": "Output view: messages (default), chat, user-messages, or full.",
      "enum": [
        "messages",
        "chat",
        "user-messages",
        "full"
      ],
      "type": "string"
    }
  },
  "required": [
    "uuid"
  ],
  "type": "object"
}
```

## `fibe_local_conversations_get_message`
**Tier:** local | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] View one full local conversation message by conversation UUID and message ID.

### Input Schema
```json
{
  "properties": {
    "message_id": {
      "description": "Message ID from fibe_local_conversations_get. Numeric positions such as 1 are also accepted.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "uuid": {
      "description": "Conversation UUID or unique UUID prefix from fibe_local_conversations_list.",
      "type": "string"
    }
  },
  "required": [
    "uuid",
    "message_id"
  ],
  "type": "object"
}
```

## `fibe_local_conversations_list`
**Tier:** local | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] List local Codex, Claude Code, and Claude Desktop conversations from this machine.

### Input Schema
```json
{
  "properties": {
    "cursor": {
      "description": "Opaque cursor returned as next_cursor by a previous list call. Use it to continue to the next page.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum conversations to return. Default 25; pass 0 for no limit.",
      "type": "number"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "query": {
      "description": "Case-insensitive substring search across local transcript file content and conversation UUIDs.",
      "type": "string"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_local_playgrounds_info`
**Tier:** brownfield | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:BROWNFIELD] Inspect local Playground names, current link state, Git repository roots, URLs, mounts, or details from /opt/fibe/playgrounds or HOST_ROOT.

### Input Schema
```json
{
  "properties": {
    "id_or_name": {
      "description": "Local Playground ID, name, Compose project, Spec, or unique Spec prefix. Omit for view=names, view=current, or view=repos; required for view=urls, view=mounts, and view=details.",
      "type": "string"
    },
    "link_dir": {
      "description": "Current-link directory for view=current or view=repos (default: PLAYGROUNDS_DIR, then /app/playground).",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "view": {
      "description": "Output view: names, current, repos, urls, mounts, or details.",
      "enum": [
        "names",
        "current",
        "repos",
        "urls",
        "mounts",
        "details"
      ],
      "type": "string"
    }
  },
  "required": [
    "view"
  ],
  "type": "object"
}
```

## `fibe_local_playgrounds_link`
**Tier:** brownfield | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** false

### Description
[MODE:BROWNFIELD] Link local Playground mounts into a working directory.

### Input Schema
```json
{
  "properties": {
    "id_or_name": {
      "description": "Required at runtime: local Playground ID, name, Compose project, Spec, or unique Spec prefix.",
      "type": "string"
    },
    "link_dir": {
      "description": "Target directory for symlinks (default: PLAYGROUNDS_DIR, then /app/playground).",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_logs_follow`
**Tier:** brownfield | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:BROWNFIELD] Stream live Playground or Task logs as progress notifications. Omitting service streams all services.

### Input Schema
```json
{
  "properties": {
    "duration": {
      "description": "Maximum follow duration such as 30s or 5m (default: 30s).",
      "type": "string"
    },
    "id_or_name": {
      "description": "Playground or Task numeric ID or slug-safe name.",
      "type": "string"
    },
    "max_lines": {
      "description": "Stop after this many new lines (default: 500).",
      "minimum": 1,
      "type": "number"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "service": {
      "description": "Optional Compose service name, for example web or worker. Omit to stream all services.",
      "type": "string"
    },
    "tail": {
      "description": "Initial lines from history (default: 50).",
      "minimum": 1,
      "type": "number"
    },
    "target": {
      "description": "Target type: playground (default) or task (Enterprise-only).",
      "enum": [
        "playground",
        "task"
      ],
      "type": "string"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_memorize`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Create or update an Agent memory grounded in one local source conversation.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "agent_id_or_name": {
      "description": "Optional Fibe Agent ID or name that created the memory. fibe_memorize fills this from FIBE_AGENT_ID when available.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "confidence": {
      "description": "Confidence from 0 to 1.",
      "maximum": 1,
      "minimum": 0,
      "type": "number"
    },
    "content": {
      "description": "Durable memory text.",
      "minLength": 1,
      "type": "string"
    },
    "conversation_id": {
      "description": "Stable local source conversation UUID. This is not a server database ID.",
      "minLength": 1,
      "type": "string"
    },
    "groundings": {
      "description": "Proof references into normalized messages or raw provider events.",
      "items": {
        "additionalProperties": false,
        "properties": {
          "end_character": {
            "description": "End character offset within the normalized message content.",
            "minimum": 0,
            "type": "integer"
          },
          "message_position": {
            "description": "Zero-based source message position.",
            "minimum": 0,
            "type": "integer"
          },
          "metadata": {
            "description": "Optional grounding metadata.",
            "type": "object"
          },
          "provider_message_uuid": {
            "description": "Provider message UUID when available.",
            "type": "string"
          },
          "quote": {
            "description": "Short proof excerpt. Maximum 2000 characters on the server.",
            "type": "string"
          },
          "raw_end_character": {
            "description": "End character offset within raw content or raw event text.",
            "minimum": 0,
            "type": "integer"
          },
          "raw_event_index": {
            "description": "Zero-based raw event index when grounding points to raw events.",
            "minimum": 0,
            "type": "integer"
          },
          "raw_start_character": {
            "description": "Start character offset within raw content or raw event text.",
            "minimum": 0,
            "type": "integer"
          },
          "start_character": {
            "description": "Start character offset within the normalized message content.",
            "minimum": 0,
            "type": "integer"
          }
        },
        "type": "object"
      },
      "type": "array"
    },
    "memory_key": {
      "description": "Optional exact idempotency key. Omit this and the server computes one from content, tags, conversation_id, and groundings.",
      "type": "string"
    },
    "metadata": {
      "description": "Optional memory metadata.",
      "type": "object"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "tags": {
      "description": "Memory tags. The server normalizes tags to lowercase slug-like strings.",
      "items": {
        "type": "string"
      },
      "type": "array"
    }
  },
  "required": [
    "conversation_id",
    "content"
  ],
  "type": "object"
}
```

## `fibe_monitor_follow`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:OVERSEER] Stream Agent monitor events (message and activity; Enterprise also includes mutter and artefact) as live MCP progress notifications.

### Input Schema
```json
{
  "properties": {
    "agent": {
      "description": "Comma-separated Agent IDs or names. Omit for all accessible Agents.",
      "type": "string"
    },
    "content_limit": {
      "description": "Truncate each event payload to this many bytes (default: 32768, max: 131072).",
      "minimum": 1,
      "type": "number"
    },
    "duration": {
      "description": "Maximum follow duration such as 30s or 5m (default: 30s, max: 30m).",
      "type": "string"
    },
    "max_events": {
      "description": "Stop after this many events (default: 100).",
      "minimum": 1,
      "type": "number"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "poll_interval": {
      "description": "Polling interval such as 2s or 5s (default: 2s).",
      "type": "string"
    },
    "q": {
      "description": "Case-insensitive text search across event payloads.",
      "type": "string"
    },
    "since": {
      "description": "Lower bound ISO 8601 timestamp (default: now).",
      "type": "string"
    },
    "type": {
      "description": "Comma-separated event types: message, activity (Enterprise also supports mutter, artefact).",
      "type": "string"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_monitor_list`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:OVERSEER] List Agent monitor events (message and activity; Enterprise also includes mutter and artefact) with pagination.

### Input Schema
```json
{
  "properties": {
    "agent": {
      "description": "Comma-separated Agent IDs or names. Omit for all accessible Agents.",
      "type": "string"
    },
    "content_limit": {
      "description": "Truncate each event payload to this many bytes (default: 32768, max: 131072).",
      "minimum": 1,
      "type": "number"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "page": {
      "description": "Page number (default: 1).",
      "minimum": 1,
      "type": "number"
    },
    "per_page": {
      "description": "Page size (default: 25, max: 100).",
      "minimum": 1,
      "type": "number"
    },
    "q": {
      "description": "Case-insensitive text search across event payloads.",
      "type": "string"
    },
    "since": {
      "description": "Lower bound ISO 8601 timestamp.",
      "type": "string"
    },
    "type": {
      "description": "Comma-separated event types: message, activity (Enterprise also supports mutter, artefact).",
      "type": "string"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_mutter`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Create one short mutter for the current Agent (requires FIBE_AGENT_ID): a visible internal note for proof, problem, or blocker updates.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "body": {
      "description": "Mutter body text.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "playground_id_or_name": {
      "description": "Optional Playground ID or slug-safe name to associate with the mutter.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "type": {
      "description": "Mutter type label (server accepts arbitrary non-empty strings up to 64 characters). Recommended values for Agent updates are proof, problem, and blocker.",
      "type": "string"
    }
  },
  "required": [
    "type",
    "body"
  ],
  "type": "object"
}
```

## `fibe_mutters_get`
**Tier:** overseer | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:OVERSEER] Retrieve an Agent's mutter stream by id_or_name, with optional Playground, query, status, and severity filters.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "id_or_name": {
      "description": "Agent ID or name whose mutter stream should be retrieved.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "page": {
      "description": "Page number for paginated mutter results.",
      "minimum": 1,
      "type": "integer"
    },
    "per_page": {
      "description": "Number of mutter results per page.",
      "minimum": 1,
      "type": "integer"
    },
    "playground_id_or_name": {
      "description": "Optional Playground ID or slug-safe name used to filter the mutter stream.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "query": {
      "description": "Optional substring search across mutter values.",
      "type": "string"
    },
    "severity": {
      "description": "Optional severity filter.",
      "type": "string"
    },
    "status": {
      "description": "Optional status filter.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_pipeline`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Execute multiple Fibe tool calls in one round trip and pass results between them with JSONPath bindings.

### Input Schema
```json
{
  "properties": {
    "cache": {
      "description": "Set false to skip caching this pipeline's result (default: true).",
      "type": "boolean"
    },
    "dry_run": {
      "description": "Validate step structure, tool names, and edition availability without executing tools. JSONPath references to prior step outputs are not evaluated during dry runs.",
      "type": "boolean"
    },
    "idempotency_key": {
      "description": "Optional key threaded through destructive steps for retry safety.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "return": {
      "description": "Optional JSONPath string to project the response result field (the runtime also accepts an object literal with JSONPath values).",
      "type": "string"
    },
    "steps": {
      "description": "Ordered list of steps to execute.\n\nEach step is one of:\n  {\"id\": \"step_id\", \"tool\": \"tool_name\", \"args\": {...}}         (single tool call)\n  {\"parallel\": [step, ...]}                                     (independent concurrent steps)\n  {\"id\": \"step_id\", \"for_each\": \"$.list\", \"as\": \"item\",\n    \"steps\": [step, ...], \"collect\": \"$.field\"}                 (fan-out)\n\nArgs may contain JSONPath references starting with \"$.\", resolved against the map of prior step outputs.",
      "items": {
        "description": "A pipeline step: tool call, parallel block, or for_each fan-out.",
        "properties": {
          "args": {
            "description": "Arguments object for the tool call; string values starting with \"$.\" resolve via JSONPath.",
            "type": "object"
          },
          "as": {
            "description": "Loop variable name bound to each item in a for_each step.",
            "type": "string"
          },
          "collect": {
            "description": "Optional JSONPath expression projecting each for_each iteration's final scope.",
            "type": "string"
          },
          "for_each": {
            "description": "JSONPath expression producing an array to iterate over.",
            "type": "string"
          },
          "id": {
            "description": "Optional step ID used to reference this step's output in later JSONPath expressions.",
            "type": "string"
          },
          "input_path": {
            "description": "Optional JSONPath expression to narrow resolved args before dispatch.",
            "type": "string"
          },
          "on_error": {
            "description": "Error handling mode for this step: abort (default) or continue.",
            "enum": [
              "abort",
              "continue"
            ],
            "type": "string"
          },
          "output_path": {
            "description": "Optional JSONPath expression to project step output before storing it in bindings.",
            "type": "string"
          },
          "parallel": {
            "description": "Sub-steps to execute concurrently.",
            "items": {
              "description": "A nested pipeline step.",
              "properties": {
                "args": {
                  "description": "Arguments object for the tool call; string values starting with \"$.\" resolve via JSONPath.",
                  "type": "object"
                },
                "as": {
                  "description": "Loop variable name bound to each item in a for_each step.",
                  "type": "string"
                },
                "collect": {
                  "description": "Optional JSONPath expression projecting each for_each iteration's final scope.",
                  "type": "string"
                },
                "for_each": {
                  "description": "JSONPath expression producing an array to iterate over.",
                  "type": "string"
                },
                "id": {
                  "description": "Optional step ID used to reference this step's output in later JSONPath expressions.",
                  "type": "string"
                },
                "input_path": {
                  "description": "Optional JSONPath expression to narrow resolved args before dispatch.",
                  "type": "string"
                },
                "on_error": {
                  "description": "Error handling mode for this step: abort (default) or continue.",
                  "enum": [
                    "abort",
                    "continue"
                  ],
                  "type": "string"
                },
                "output_path": {
                  "description": "Optional JSONPath expression to project step output before storing it in bindings.",
                  "type": "string"
                },
                "tool": {
                  "description": "Registered Fibe MCP tool name (fibe_pipeline cannot be nested).",
                  "type": "string"
                }
              },
              "type": "object"
            },
            "type": "array"
          },
          "steps": {
            "description": "Sub-steps executed per for_each iteration.",
            "items": {
              "description": "A nested pipeline step.",
              "properties": {
                "args": {
                  "description": "Arguments object for the tool call; string values starting with \"$.\" resolve via JSONPath.",
                  "type": "object"
                },
                "as": {
                  "description": "Loop variable name bound to each item in a for_each step.",
                  "type": "string"
                },
                "collect": {
                  "description": "Optional JSONPath expression projecting each for_each iteration's final scope.",
                  "type": "string"
                },
                "for_each": {
                  "description": "JSONPath expression producing an array to iterate over.",
                  "type": "string"
                },
                "id": {
                  "description": "Optional step ID used to reference this step's output in later JSONPath expressions.",
                  "type": "string"
                },
                "input_path": {
                  "description": "Optional JSONPath expression to narrow resolved args before dispatch.",
                  "type": "string"
                },
                "on_error": {
                  "description": "Error handling mode for this step: abort (default) or continue.",
                  "enum": [
                    "abort",
                    "continue"
                  ],
                  "type": "string"
                },
                "output_path": {
                  "description": "Optional JSONPath expression to project step output before storing it in bindings.",
                  "type": "string"
                },
                "tool": {
                  "description": "Registered Fibe MCP tool name (fibe_pipeline cannot be nested).",
                  "type": "string"
                }
              },
              "type": "object"
            },
            "type": "array"
          },
          "tool": {
            "description": "Registered Fibe MCP tool name (fibe_pipeline cannot be nested).",
            "type": "string"
          }
        },
        "type": "object"
      },
      "type": "array"
    }
  },
  "required": [
    "steps"
  ],
  "type": "object"
}
```

## `fibe_pipeline_result`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Look up a cached result from an earlier fibe_pipeline execution.

### Input Schema
```json
{
  "properties": {
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "path": {
      "description": "Optional JSONPath expression rooted at step bindings; falls back to the full response for fields like \"$.status\" or \"$.error\".",
      "type": "string"
    },
    "pipeline_id": {
      "description": "Pipeline ID returned by a prior fibe_pipeline call.",
      "type": "string"
    }
  },
  "required": [
    "pipeline_id"
  ],
  "type": "object"
}
```

## `fibe_playgrounds_action`
**Tier:** brownfield | **Hidden:** false | **Destructive:** true | **Idempotent:** true | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Run one Playground lifecycle action: rollout, hard_restart, stop, start, retry_compose, enable_maintenance, or disable_maintenance.

### Input Schema
```json
{
  "properties": {
    "action_type": {
      "description": "Lifecycle action to perform: rollout, hard_restart, stop, start, retry_compose, enable_maintenance, or disable_maintenance.",
      "enum": [
        "rollout",
        "hard_restart",
        "stop",
        "start",
        "retry_compose",
        "enable_maintenance",
        "disable_maintenance"
      ],
      "type": "string"
    },
    "confirm": {
      "description": "Must be true unless the MCP server runs with --yolo.",
      "type": "boolean"
    },
    "force": {
      "description": "Bypass normal state guards when the server permits forced execution.",
      "type": "boolean"
    },
    "id_or_name": {
      "description": "Playground numeric ID or slug-safe name.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name",
    "action_type"
  ],
  "type": "object"
}
```

## `fibe_playgrounds_debug`
**Tier:** brownfield | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Retrieve Playground service, container, port, path, label, status, URL, and recent-log diagnostics. Defaults to mode=summary and refresh=true.

### Input Schema
```json
{
  "properties": {
    "id_or_name": {
      "description": "Playground numeric ID or slug-safe name.",
      "type": "string"
    },
    "logs_tail": {
      "description": "Optional number of recent service log lines to include.",
      "minimum": 1,
      "type": "number"
    },
    "mode": {
      "description": "Output detail mode: summary (default) or full.",
      "enum": [
        "summary",
        "full"
      ],
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "refresh": {
      "description": "Refresh Docker state before reading diagnostics (default: true).",
      "type": "boolean"
    },
    "service": {
      "description": "Optional Compose service name to focus diagnostics on.",
      "type": "string"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_playgrounds_logs`
**Tier:** brownfield | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Retrieve Playground logs. Omitting service returns all services.

### Input Schema
```json
{
  "properties": {
    "id_or_name": {
      "description": "Playground numeric ID or slug-safe name.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "service": {
      "description": "Optional Compose service name, for example web or worker. Omit to return all services.",
      "type": "string"
    },
    "tail": {
      "description": "Number of log lines to return (server defaults to 1000 when omitted; clamped to 1-5000).",
      "minimum": 1,
      "type": "number"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_playgrounds_switch_template`
**Tier:** brownfield | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:BROWNFIELD] Switch a deployed Playground end-to-end: preserve the Playground ID, move it onto a new template shape, provision missing private Gitea or GitHub Repositories for new repositories, roll it out, wait, and diagnose failures. Requires confirm: true in apply mode unless the MCP server runs with --yolo.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "changelog": {
      "description": "Optional changelog recorded on the newly created template version when template_body is provided.",
      "type": "string"
    },
    "confirm": {
      "description": "Required true for mode=apply unless the MCP server runs with --yolo.",
      "type": "boolean"
    },
    "confirm_warnings": {
      "description": "Allow apply to proceed when preview reports switch warnings (for example, dropped services).",
      "type": "boolean"
    },
    "diagnose_on_failure": {
      "description": "When wait fails, attach a Playground debug summary. Defaults to true.",
      "type": "boolean"
    },
    "id_or_name": {
      "description": "ID or slug-safe name of the deployed Playground whose template will be switched.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "mode": {
      "description": "preview validates and reports diffs, warnings, and required variables without writes; apply commits the change. Defaults to apply.",
      "enum": [
        "preview",
        "apply"
      ],
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "provision_inputs": {
      "description": "Per-URL overrides for repository provisioning. Each item accepts source_repo_url and optional name_override, default_branch, description, and auto_init.",
      "items": {
        "additionalProperties": false,
        "properties": {
          "auto_init": {
            "description": "Initialize the provisioned Git repository with default files.",
            "type": "boolean"
          },
          "default_branch": {
            "description": "Optional default branch name for the provisioned Git repository.",
            "type": "string"
          },
          "description": {
            "description": "Optional description for the provisioned Git repository.",
            "type": "string"
          },
          "name_override": {
            "description": "Optional custom name for the provisioned Git repository.",
            "type": "string"
          },
          "source_repo_url": {
            "description": "Source repository URL declared by the target template.",
            "type": "string"
          }
        },
        "required": [
          "source_repo_url"
        ],
        "type": "object"
      },
      "type": "array"
    },
    "provision_missing_repositories": {
      "description": "When the target template references Git repositories without an existing Fibe Repository, automatically provision a new Git repository (in the connected Gitea or GitHub account) and create a matching Repository. Defaults to \"gitea\" on this tool; set \"off\" to require existing Repositories.",
      "enum": [
        "off",
        "gitea",
        "github"
      ],
      "type": "string"
    },
    "provision_private": {
      "description": "Whether newly provisioned Git repositories should be private. Defaults to true.",
      "type": "boolean"
    },
    "regenerate_variables": {
      "description": "Variable names to regenerate from defaults instead of carrying over.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "response_mode": {
      "description": "Response detail mode for the underlying switch result: summary (default) or full.",
      "enum": [
        "summary",
        "full"
      ],
      "type": "string"
    },
    "reuse_existing_repositories": {
      "description": "Reuse the Playground's existing dynamic service Repositories for the target template before creating new ones. Matching keeps same-name services first, then current service order; unused Repositories are retired after the switch.",
      "type": "boolean"
    },
    "template_body": {
      "description": "Inline template YAML. Creates a new template version, then switches the Playground to it. Mutually exclusive with template_version_id.",
      "type": "string"
    },
    "template_body_path": {
      "description": "Absolute local path to a template YAML file (local MCP only).",
      "type": "string"
    },
    "template_id_or_name": {
      "description": "Existing template ID or name to use. Without template_body, selects the latest version; with template_body, publishes a new version under this template.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "template_name": {
      "description": "Optional name for the newly created template when template_body is provided without template_id_or_name. Auto-generated otherwise.",
      "type": "string"
    },
    "template_version_id": {
      "description": "Exact existing template version ID to switch to. Mutually exclusive with template_body.",
      "minimum": 1,
      "type": "integer"
    },
    "variables": {
      "description": "Template variable values for the new template version.",
      "type": "object"
    },
    "wait": {
      "description": "Wait for the Playground to reach a running state after rollout. Defaults to true.",
      "type": "boolean"
    },
    "wait_timeout_seconds": {
      "description": "Maximum seconds to wait. Defaults to 180.",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "id_or_name"
  ],
  "type": "object"
}
```

## `fibe_playgrounds_wait`
**Tier:** brownfield | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Block and poll until a Playground reaches a target status and, for running Playgrounds by default, reported services are ready.

### Input Schema
```json
{
  "properties": {
    "id_or_name": {
      "description": "Playground numeric ID or slug-safe name.",
      "type": "string"
    },
    "interval": {
      "description": "Polling interval such as 3s or 5s (default: 3s).",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "readiness": {
      "description": "Readiness mode: services waits for reported service readiness when status is running; lifecycle waits only for the top-level status. Defaults to services for status=running and lifecycle otherwise.",
      "type": "string"
    },
    "status": {
      "description": "Target Playground status, for example running, stopped, or has_changes.",
      "type": "string"
    },
    "timeout": {
      "description": "Maximum wait duration such as 5m or 10m (default: 10m).",
      "type": "string"
    }
  },
  "required": [
    "id_or_name",
    "status"
  ],
  "type": "object"
}
```

## `fibe_repo_status_check`
**Tier:** other | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Verify Repository readiness. Results describe repository access and may include runtime writability or fork and mirror guidance.

### Input Schema
```json
{
  "properties": {
    "github_urls": {
      "description": "GitHub repository URLs to check.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "github_urls"
  ],
  "type": "object"
}
```

## `fibe_resource_delete`
**Tier:** base | **Hidden:** false | **Destructive:** true | **Idempotent:** true | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Delete a supported Fibe resource by ID, by name for named resources, or by key for secrets.

### Input Schema
```json
{
  "properties": {
    "agent_id_or_name": {
      "description": "Agent ID or name for Agent-scoped deletes such as agent_poke.",
      "type": "string"
    },
    "confirm": {
      "description": "Must be true unless the MCP server runs with --yolo.",
      "type": "boolean"
    },
    "id": {
      "description": "Numeric ID of the selected resource.",
      "minimum": 1,
      "type": "number"
    },
    "id_or_key": {
      "description": "Numeric ID or key for secrets.",
      "type": "string"
    },
    "id_or_name": {
      "description": "Numeric ID or name for named resources.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "resource": {
      "description": "Canonical resource name or explicit alias, for example playground, spec, repository, or api_key.",
      "enum": [
        "agent",
        "agent-poke",
        "agent-pokes",
        "agent_poke",
        "agent_pokes",
        "agents",
        "api-key",
        "api-keys",
        "api_key",
        "api_keys",
        "env-pack",
        "env-packs",
        "env_pack",
        "env_packs",
        "host",
        "hosts",
        "import-template",
        "import-templates",
        "import_template",
        "import_templates",
        "job-env",
        "job-environment",
        "job-environments",
        "job-envs",
        "job_env",
        "job_environment",
        "job_environments",
        "job_envs",
        "memories",
        "memory",
        "playground",
        "playgrounds",
        "pokes",
        "repositories",
        "repository",
        "secret",
        "secrets",
        "spec",
        "specs",
        "task",
        "tasks",
        "template",
        "template-source",
        "template-sources",
        "template-version",
        "template-versions",
        "template_source",
        "template_sources",
        "template_version",
        "template_versions",
        "templates",
        "webhook",
        "webhook-endpoint",
        "webhook-endpoints",
        "webhook_endpoint",
        "webhook_endpoints",
        "webhooks"
      ],
      "type": "string"
    },
    "template_id_or_name": {
      "description": "Template ID or name for template-scoped deletes such as template_version.",
      "type": "string"
    }
  },
  "required": [
    "resource"
  ],
  "type": "object"
}
```

## `fibe_resource_get`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Get a supported Fibe resource by ID, by name for named resources, or by key for secrets. Playground reads include service_urls and service runtime status. Secret and job_env reads do not reveal plaintext values; artefact_attachment and agent_attachment return base64-encoded file content.

### Input Schema
```json
{
  "properties": {
    "agent_id_or_name": {
      "description": "Agent ID or name for Agent-scoped reads such as agent_attachment and agent_poke.",
      "type": "string"
    },
    "conversation_id": {
      "description": "Runtime conversation or thread ID for Agent-scoped reads such as agent_attachment.",
      "type": "string"
    },
    "filename": {
      "description": "Runtime filename for Agent-scoped reads such as agent_attachment.",
      "type": "string"
    },
    "id": {
      "description": "Numeric ID of the selected resource.",
      "minimum": 1,
      "type": "number"
    },
    "id_or_key": {
      "description": "Numeric ID or key for secrets.",
      "type": "string"
    },
    "id_or_name": {
      "description": "Numeric ID or name for named resources.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "resource": {
      "description": "Canonical resource name or explicit alias, for example playground, artefact, artefact_attachment, spec, repository, or webhook.",
      "enum": [
        "agent",
        "agent-attachment",
        "agent-attachments",
        "agent-poke",
        "agent-pokes",
        "agent-upload",
        "agent-uploads",
        "agent_attachment",
        "agent_attachments",
        "agent_poke",
        "agent_pokes",
        "agent_upload",
        "agent_uploads",
        "agents",
        "artefact",
        "artefact-attachment",
        "artefact-attachments",
        "artefact_attachment",
        "artefact_attachments",
        "artefacts",
        "env-pack",
        "env-packs",
        "env_pack",
        "env_packs",
        "host",
        "hosts",
        "import-template",
        "import-templates",
        "import_template",
        "import_templates",
        "job-env",
        "job-environment",
        "job-environments",
        "job-envs",
        "job_env",
        "job_environment",
        "job_environments",
        "job_envs",
        "memories",
        "memory",
        "playground",
        "playgrounds",
        "pokes",
        "repositories",
        "repository",
        "secret",
        "secrets",
        "spec",
        "specs",
        "task",
        "tasks",
        "template",
        "templates",
        "webhook",
        "webhook-endpoint",
        "webhook-endpoints",
        "webhook_endpoint",
        "webhook_endpoints",
        "webhooks"
      ],
      "type": "string"
    }
  },
  "required": [
    "resource"
  ],
  "type": "object"
}
```

## `fibe_resource_list`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] List a supported Fibe resource. Use fibe_schema with resource=list to discover resource names, aliases, and list parameters.

### Input Schema
```json
{
  "properties": {
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "params": {
      "description": "Resource-specific list filters. Inspect with fibe_schema using the target resource and operation \"list\".",
      "properties": {},
      "type": "object"
    },
    "resource": {
      "description": "Canonical resource name or explicit alias, for example playground, spec, repository, or api_key.",
      "enum": [
        "agent",
        "agent-poke",
        "agent-pokes",
        "agent_poke",
        "agent_pokes",
        "agents",
        "api-key",
        "api-keys",
        "api_key",
        "api_keys",
        "artefact",
        "artefacts",
        "audit-log",
        "audit-logs",
        "audit_log",
        "audit_logs",
        "categories",
        "category",
        "env-pack",
        "env-packs",
        "env_pack",
        "env_packs",
        "host",
        "hosts",
        "import-template",
        "import-templates",
        "import_template",
        "import_templates",
        "job-env",
        "job-environment",
        "job-environments",
        "job-envs",
        "job_env",
        "job_environment",
        "job_environments",
        "job_envs",
        "memories",
        "memory",
        "playground",
        "playgrounds",
        "pokes",
        "repositories",
        "repository",
        "secret",
        "secrets",
        "spec",
        "specs",
        "task",
        "tasks",
        "template",
        "template-categories",
        "template-category",
        "template-version",
        "template-versions",
        "template_categories",
        "template_category",
        "template_version",
        "template_versions",
        "templates",
        "webhook",
        "webhook-deliveries",
        "webhook-delivery",
        "webhook-endpoint",
        "webhook-endpoints",
        "webhook_deliveries",
        "webhook_delivery",
        "webhook_endpoint",
        "webhook_endpoints",
        "webhooks"
      ],
      "type": "string"
    }
  },
  "required": [
    "resource"
  ],
  "type": "object"
}
```

## `fibe_resource_mutate`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Create, update, or run a supported resource-scoped mutation with a payload validated locally against fibe_schema before any API request. Pass dry_run=true to validate only, and confirm=true for destructive routed operations (playground.action, playground.switch_template in apply mode, and template.change in apply mode) unless the MCP server runs with --yolo.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "confirm": {
      "description": "Set true for destructive routed operations (playground.action, playground.switch_template in apply mode, and template.change in apply mode) unless the MCP server runs with --yolo.",
      "type": "boolean"
    },
    "dry_run": {
      "description": "Validate the payload against fibe_schema and return without sending any API request.",
      "type": "boolean"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "operation": {
      "description": "Mutation operation. Supported combinations are listed by fibe_schema with resource set to \"list\" and validated before dispatch.",
      "enum": [
        "action",
        "attach",
        "attachment_detach",
        "attachment_retarget",
        "attachments_reorder",
        "attachments_replace",
        "autoconnect_token",
        "change",
        "create",
        "fork",
        "generate_ssh_key",
        "grant_renew",
        "mirror",
        "rerun",
        "restart_chat",
        "source_refresh",
        "source_set",
        "switch_template",
        "sync",
        "test",
        "test_connection",
        "toggle_public",
        "trigger",
        "update",
        "upgrade_specs",
        "upload_attachment"
      ],
      "type": "string"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "payload": {
      "description": "Operation-specific payload. Inspect the required shape with fibe_schema for the target resource and operation; the MCP server validates this schema before sending any API request.",
      "type": "object"
    },
    "resource": {
      "description": "Resource to mutate. Accepts canonical singular snake_case names and explicit aliases.",
      "enum": [
        "agent",
        "agent-poke",
        "agent-pokes",
        "agent_poke",
        "agent_pokes",
        "agents",
        "api-key",
        "api-keys",
        "api_key",
        "api_keys",
        "env-pack",
        "env-packs",
        "env_pack",
        "env_packs",
        "host",
        "hosts",
        "import-template",
        "import-templates",
        "import_template",
        "import_templates",
        "job-env",
        "job-environment",
        "job-environments",
        "job-envs",
        "job_env",
        "job_environment",
        "job_environments",
        "job_envs",
        "playground",
        "playgrounds",
        "pokes",
        "repositories",
        "repository",
        "secret",
        "secrets",
        "spec",
        "specs",
        "task",
        "tasks",
        "template",
        "template-version",
        "template-versions",
        "template_version",
        "template_versions",
        "templates",
        "webhook",
        "webhook-endpoint",
        "webhook-endpoints",
        "webhook_endpoint",
        "webhook_endpoints",
        "webhooks"
      ],
      "type": "string"
    }
  },
  "required": [
    "resource",
    "operation",
    "payload"
  ],
  "type": "object"
}
```

## `fibe_resource_watch`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Watch supported Fibe resource events (currently supports agent resources).

### Input Schema
```json
{
  "properties": {
    "duration": {
      "description": "Maximum watch duration such as 30s or 5m (default: 30s, max: 30m).",
      "type": "string"
    },
    "max_events": {
      "description": "Stop after this many events (default: 25).",
      "minimum": 1,
      "type": "number"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "resource": {
      "description": "Canonical resource name or explicit alias.",
      "enum": [
        "agent",
        "agents"
      ],
      "type": "string"
    }
  },
  "required": [
    "resource"
  ],
  "type": "object"
}
```

## `fibe_run`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:SIDEEFFECTS] Last-resort escape hatch: invoke a Fibe CLI command when no dedicated MCP tool fits. Use sparingly.

### Input Schema
```json
{
  "properties": {
    "args": {
      "description": "Command arguments as typed after fibe. Scalar items (string, number, boolean) are converted to CLI tokens in order.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "confirm": {
      "description": "Required for destructive CLI commands unless the MCP server runs with --yolo.",
      "type": "boolean"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "timeout_ms": {
      "description": "Optional per-call timeout in milliseconds.",
      "minimum": 1,
      "type": "number"
    }
  },
  "required": [
    "args"
  ],
  "type": "object"
}
```

## `fibe_schema`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Return JSON Schema definitions and the schema resource catalog. Pass resource=list to discover resources, aliases, and supported operations.

### Input Schema
```json
{
  "properties": {
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "operation": {
      "description": "Operation name. Supported combinations are resource-dependent; pass resource=list for the catalog.",
      "enum": [
        "action",
        "attach",
        "attachment_detach",
        "attachment_retarget",
        "attachments_get",
        "attachments_reorder",
        "attachments_replace",
        "autoconnect_token",
        "change",
        "create",
        "delete",
        "event_types",
        "fork",
        "generate_ssh_key",
        "get",
        "grant_renew",
        "list",
        "memorize",
        "mirror",
        "rerun",
        "restart_chat",
        "source_refresh",
        "source_set",
        "switch_template",
        "sync",
        "test",
        "test_connection",
        "toggle_public",
        "trigger",
        "update",
        "upgrade_specs",
        "upload_attachment",
        "validate",
        "watch"
      ],
      "type": "string"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "payload": {
      "description": "Optional operation payload for side-effect-free schema-backed validations such as compose.validate.",
      "properties": {},
      "type": "object"
    },
    "resource": {
      "description": "Resource name, alias, or 'list' for the schema resource catalog.",
      "enum": [
        "agent",
        "agent-attachment",
        "agent-attachments",
        "agent-poke",
        "agent-pokes",
        "agent-upload",
        "agent-uploads",
        "agent_attachment",
        "agent_attachments",
        "agent_poke",
        "agent_pokes",
        "agent_upload",
        "agent_uploads",
        "agents",
        "api-key",
        "api-keys",
        "api_key",
        "api_keys",
        "artefact",
        "artefact-attachment",
        "artefact-attachments",
        "artefact_attachment",
        "artefact_attachments",
        "artefacts",
        "audit-log",
        "audit-logs",
        "audit_log",
        "audit_logs",
        "categories",
        "category",
        "compose",
        "composes",
        "docker-compose",
        "docker_compose",
        "env-pack",
        "env-packs",
        "env_pack",
        "env_packs",
        "host",
        "hosts",
        "import-template",
        "import-templates",
        "import_template",
        "import_templates",
        "job-env",
        "job-environment",
        "job-environments",
        "job-envs",
        "job_env",
        "job_environment",
        "job_environments",
        "job_envs",
        "list",
        "memories",
        "memory",
        "mutter",
        "mutters",
        "playground",
        "playgrounds",
        "pokes",
        "repositories",
        "repository",
        "secret",
        "secrets",
        "spec",
        "specs",
        "task",
        "tasks",
        "template",
        "template-categories",
        "template-category",
        "template-source",
        "template-sources",
        "template-version",
        "template-versions",
        "template_categories",
        "template_category",
        "template_source",
        "template_sources",
        "template_version",
        "template_versions",
        "templates",
        "webhook",
        "webhook-deliveries",
        "webhook-delivery",
        "webhook-endpoint",
        "webhook-endpoints",
        "webhook_deliveries",
        "webhook_delivery",
        "webhook_endpoint",
        "webhook_endpoints",
        "webhooks"
      ],
      "type": "string"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_status`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] Show account resource counts (plus quotas and rate limits on Enterprise Personal accounts; Team keys return Playground and Host counts).

## `fibe_team_git_installation_connect`
**Tier:** other | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:DIALOG] Connect and verify a Team GitHub organization installation (requires live human GitHub organization-admin authority; never exports tokens).

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "installation_id": {
      "description": "GitHub App installation ID to connect.",
      "minimum": 1,
      "type": "integer"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "team_id": {
      "description": "Target Team ID that owns the resource (verified against the caller's authority; does not grant access).",
      "minimum": 1,
      "type": "integer"
    },
    "verification_connection_id": {
      "description": "Human GitHub connection ID used to verify organization-admin authority.",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "team_id",
    "installation_id",
    "verification_connection_id"
  ],
  "type": "object"
}
```

## `fibe_team_git_installation_remove`
**Tier:** other | **Hidden:** false | **Destructive:** true | **Idempotent:** false | **Read-only:** false

### Description
[MODE:DIALOG] Remove a Team GitHub installation (requires live human authority; reconcile any held Repository operations first).

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "confirm": {
      "description": "Set true to confirm this destructive operation unless the MCP server runs with --yolo.",
      "type": "boolean"
    },
    "connection_id": {
      "description": "Team GitHub installation connection ID to remove.",
      "minimum": 1,
      "type": "integer"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "team_id": {
      "description": "Target Team ID that owns the resource (verified against the caller's authority; does not grant access).",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "team_id",
    "connection_id"
  ],
  "type": "object"
}
```

## `fibe_team_git_installations_list`
**Tier:** other | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] List verified Team GitHub organization installations and their authority status without exporting tokens.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "team_id": {
      "description": "Target Team ID that owns the resource (verified against the caller's authority; does not grant access).",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "team_id"
  ],
  "type": "object"
}
```

## `fibe_team_principal_create`
**Tier:** other | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:DIALOG] Create a Team service principal (requires live human Team admin authority).

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "name": {
      "description": "Display name for the Team service principal.",
      "minLength": 1,
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "team_id": {
      "description": "Target Team ID that owns the resource (verified against the caller's authority; does not grant access).",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "team_id",
    "name"
  ],
  "type": "object"
}
```

## `fibe_team_principal_revoke`
**Tier:** other | **Hidden:** false | **Destructive:** true | **Idempotent:** false | **Read-only:** false

### Description
[MODE:DIALOG] Revoke a Team service principal (requires live human Team admin authority).

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "confirm": {
      "description": "Set true to confirm this destructive operation unless the MCP server runs with --yolo.",
      "type": "boolean"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "principal_id": {
      "description": "Service principal ID to revoke.",
      "minimum": 1,
      "type": "integer"
    },
    "team_id": {
      "description": "Target Team ID that owns the resource (verified against the caller's authority; does not grant access).",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "team_id",
    "principal_id"
  ],
  "type": "object"
}
```

## `fibe_team_principals_list`
**Tier:** other | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] List Team service principals.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "team_id": {
      "description": "Target Team ID that owns the resource (verified against the caller's authority; does not grant access).",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "team_id"
  ],
  "type": "object"
}
```

## `fibe_team_repository_operation_adopt`
**Tier:** other | **Hidden:** false | **Destructive:** true | **Idempotent:** false | **Read-only:** false

### Description
[MODE:DIALOG] Adopt a verified remote GitHub destination from a Team Repository operation into a Fibe Team Repository (requires a live human credential and verified Team GitHub installation; never overwrites or deletes an unknown destination).

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "confirm": {
      "description": "Set true to confirm this destructive operation unless the MCP server runs with --yolo.",
      "type": "boolean"
    },
    "connection_id": {
      "description": "Optional verified Team GitHub installation connection ID.",
      "minimum": 1,
      "type": "integer"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "request_id": {
      "description": "Exact Team Repository operation request ID from fibe_team_repository_operations_list.",
      "minLength": 1,
      "type": "string"
    },
    "team_id": {
      "description": "Target Team ID that owns the resource (verified against the caller's authority; does not grant access).",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "team_id",
    "request_id"
  ],
  "type": "object"
}
```

## `fibe_team_repository_operation_reconcile`
**Tier:** other | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:DIALOG] Reconcile a pending or unknown Team Repository operation against its remote GitHub destination (requires a live human credential and verified Team GitHub installation; never overwrites or deletes an unknown destination).

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "connection_id": {
      "description": "Optional verified Team GitHub installation connection ID.",
      "minimum": 1,
      "type": "integer"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "request_id": {
      "description": "Exact Team Repository operation request ID from fibe_team_repository_operations_list.",
      "minLength": 1,
      "type": "string"
    },
    "team_id": {
      "description": "Target Team ID that owns the resource (verified against the caller's authority; does not grant access).",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "team_id",
    "request_id"
  ],
  "type": "object"
}
```

## `fibe_team_repository_operations_list`
**Tier:** other | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] List Team Repository operation receipts, including pending and unknown outcomes.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "team_id": {
      "description": "Target Team ID that owns the resource (verified against the caller's authority; does not grant access).",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "team_id"
  ],
  "type": "object"
}
```

## `fibe_team_runtime_principal_recover`
**Tier:** other | **Hidden:** false | **Destructive:** true | **Idempotent:** false | **Read-only:** false

### Description
[MODE:DIALOG] Recover a revoked Team runtime principal (requires live human Team admin authority). Pass an empty replacement_agent_ids list [] to create a replacement without rebinding Agents; replaying an identical completed selection succeeds, while changing the selection returns a conflict. Returns adoption states without exposing runtime key IDs or tokens.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "confirm": {
      "description": "Set true to confirm this destructive operation unless the MCP server runs with --yolo.",
      "type": "boolean"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "principal_id": {
      "description": "Revoked runtime principal ID to recover.",
      "minimum": 1,
      "type": "integer"
    },
    "replacement_agent_ids": {
      "description": "Explicit list of unique Agent IDs to rebind to the replacement principal (pass [] to recover without rebinding Agents).",
      "items": {
        "description": "Agent ID.",
        "minimum": 1,
        "type": "integer"
      },
      "type": "array",
      "uniqueItems": true
    },
    "team_id": {
      "description": "Target Team ID that owns the resource (verified against the caller's authority; does not grant access).",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "team_id",
    "principal_id",
    "replacement_agent_ids"
  ],
  "type": "object"
}
```

## `fibe_templates_change`
**Tier:** brownfield | **Hidden:** true | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:BROWNFIELD] Advanced template change tool: preview or apply template patches or full-body replacements (creating a new template version), switch Specs, Playgrounds, or Tasks to existing template versions, and optionally roll out or trigger a fresh Task run. Requires confirm: true in apply mode unless the MCP server runs with --yolo.

### Input Schema
```json
{
  "additionalProperties": false,
  "properties": {
    "base_version_id": {
      "description": "Base template version ID for patch or overwrite. Inferred from the target when possible.",
      "minimum": 1,
      "type": "integer"
    },
    "change_type": {
      "description": "Template change workflow: patch creates a new template version by applying patches to a base version; overwrite creates a new template version from a full replacement template body; switch_existing repoints the Spec, Playground, or Task at an existing template version.",
      "enum": [
        "patch",
        "overwrite",
        "switch_existing"
      ],
      "type": "string"
    },
    "changelog": {
      "description": "Human-readable changelog for a created template version.",
      "type": "string"
    },
    "confirm": {
      "description": "Required true for mode=apply unless the MCP server runs with --yolo. Not required for previews.",
      "type": "boolean"
    },
    "confirm_warnings": {
      "description": "Allow apply when preview reports switch warnings.",
      "type": "boolean"
    },
    "diagnose_on_failure": {
      "description": "Attach Playground diagnostics when a wait fails (default: true).",
      "type": "boolean"
    },
    "edits": {
      "description": "Alias for patches.",
      "items": {
        "type": "object"
      },
      "type": "array"
    },
    "mode": {
      "description": "preview validates and diffs without writes; apply creates or switches resources.",
      "enum": [
        "preview",
        "apply"
      ],
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "patches": {
      "description": "Patch entries: YAML path set/remove or exact search/replace.",
      "items": {
        "type": "object"
      },
      "type": "array"
    },
    "post_apply": {
      "description": "Optional action after apply (default: none). Tasks can use trigger_task; normal Playgrounds can use rollout_target or rollout_all.",
      "enum": [
        "none",
        "rollout_target",
        "rollout_all",
        "trigger_task"
      ],
      "type": "string"
    },
    "provision_inputs": {
      "description": "Per-URL overrides for repository provisioning. Each source_repo_url must match a URL declared by the target template's services.",
      "items": {
        "additionalProperties": false,
        "properties": {
          "auto_init": {
            "description": "Initialize the provisioned Git repository with default files.",
            "type": "boolean"
          },
          "default_branch": {
            "description": "Optional default branch name for the provisioned Git repository.",
            "type": "string"
          },
          "description": {
            "description": "Optional description for the provisioned Git repository.",
            "type": "string"
          },
          "name_override": {
            "description": "Optional custom name for the provisioned Git repository.",
            "type": "string"
          },
          "source_repo_url": {
            "description": "Source repository URL declared by the target template.",
            "type": "string"
          }
        },
        "required": [
          "source_repo_url"
        ],
        "type": "object"
      },
      "type": "array"
    },
    "provision_missing_repositories": {
      "description": "When the target template references Git repositories without an existing Fibe Repository, automatically provision a new Git repository (in the connected Gitea or GitHub account) and create a matching Repository. \"gitea\" provisions private Gitea repositories seeded from the template's source URLs. \"off\" (default) keeps the default behavior: public repositories auto-create Repositories, while private or missing repositories fail with a manual-creation hint.",
      "enum": [
        "off",
        "gitea",
        "github"
      ],
      "type": "string"
    },
    "provision_private": {
      "description": "Whether newly provisioned Git repositories should be private. Defaults to true.",
      "type": "boolean"
    },
    "public": {
      "description": "Make the created template version public.",
      "type": "boolean"
    },
    "regenerate_variables": {
      "description": "Variable names to regenerate while switching.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "response_mode": {
      "description": "Response detail mode: summary (default) or full.",
      "enum": [
        "summary",
        "full"
      ],
      "type": "string"
    },
    "reuse_existing_repositories": {
      "description": "Reuse the target Spec or Playground's existing dynamic service Repositories before provisioning new ones. Same-name services keep their Repository first; remaining services reuse existing Repositories in current service order; unused Repositories are retired after apply.",
      "type": "boolean"
    },
    "switch_variables": {
      "description": "Template variables to use when switching a Spec.",
      "type": "object"
    },
    "target_id_or_name": {
      "description": "ID or name of the target resource.",
      "oneOf": [
        {
          "minimum": 1,
          "type": "integer"
        },
        {
          "minLength": 1,
          "type": "string"
        }
      ]
    },
    "target_template_version_id": {
      "description": "Existing template version ID to switch the target Spec to. Required for change_type=switch_existing. May belong to another template; the server reconciles Repositories and regenerates services.",
      "minimum": 1,
      "type": "integer"
    },
    "target_type": {
      "description": "Resource to start from. With target_type=playground and change_type=switch_existing, switches a deployed Playground to an existing template version.",
      "enum": [
        "template",
        "spec",
        "playground",
        "task"
      ],
      "type": "string"
    },
    "template_body": {
      "description": "Full replacement template YAML body for change_type=overwrite.",
      "type": "string"
    },
    "template_body_path": {
      "description": "Absolute local path to a full replacement template YAML file (local MCP only).",
      "type": "string"
    },
    "wait": {
      "description": "Wait for rollout targets or triggered Task completion (default: false).",
      "type": "boolean"
    },
    "wait_timeout_seconds": {
      "description": "Maximum seconds to wait (default: 180).",
      "minimum": 1,
      "type": "integer"
    }
  },
  "required": [
    "target_type",
    "target_id_or_name",
    "mode",
    "change_type"
  ],
  "type": "object"
}
```

## `fibe_templates_search`
**Tier:** greenfield | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:GREENFIELD] Search the template catalog by text (substring, word-prefix, and fuzzy name matching) or case-insensitive regular expression. Regex mode supports up to 160 characters and requires a 3+ character literal token to prefilter candidates.

### Input Schema
```json
{
  "properties": {
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "query": {
      "description": "Search query. In regex mode, a case-insensitive regular expression (max 160 characters) containing at least one 3+ character literal token.",
      "type": "string"
    },
    "regex": {
      "description": "Treat query as a case-insensitive regular expression instead of text search. Requires a 3+ character literal token to prefilter candidates.",
      "type": "boolean"
    },
    "template_id_or_name": {
      "description": "Optional template ID or name filter.",
      "type": "string"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_tools_catalog`
**Tier:** meta | **Hidden:** false | **Destructive:** false | **Idempotent:** true | **Read-only:** true

### Description
[MODE:DIALOG] List every registered Fibe MCP tool, including hidden tools and tools not advertised in the current tier.

### Input Schema
```json
{
  "properties": {
    "include_schema": {
      "description": "Include each tool's input JSON Schema (larger response; default: false).",
      "type": "boolean"
    },
    "name_pattern": {
      "description": "Case-insensitive substring to match in tool name or description.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    },
    "tier": {
      "description": "Filter by named tool tier or shortcut. core means meta, base, greenfield, and brownfield; full and all mean every tier.",
      "enum": [
        "meta",
        "base",
        "greenfield",
        "brownfield",
        "overseer",
        "local",
        "other",
        "core",
        "full",
        "all"
      ],
      "type": "string"
    }
  },
  "required": [],
  "type": "object"
}
```

## `fibe_update_name`
**Tier:** base | **Hidden:** false | **Destructive:** false | **Idempotent:** false | **Read-only:** false

### Description
[MODE:DIALOG] Rename the current Agent (identified by FIBE_AGENT_ID), for example when the conversation topic changes.

### Input Schema
```json
{
  "properties": {
    "name": {
      "description": "New Agent name.",
      "type": "string"
    },
    "only": {
      "description": "Fields to keep in each result item. Example: [\"id\",\"name\",\"status\"]. Envelope metadata remains.",
      "items": {
        "type": "string"
      },
      "type": "array"
    },
    "output_path": {
      "description": "JSONPath into the tool result, not a filesystem path. Example: \"$.data[0].id\" returns the first ID; \"$.data\" returns only the array.",
      "type": "string"
    }
  },
  "required": [
    "name"
  ],
  "type": "object"
}
```
