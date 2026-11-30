---
name: filescom-application-connections
description: |
  Files.com Application Connections via files-cli.
---

# filescom-application-connections

Files.com Application Connections management via files-cli.

All subcommands also accept the flags documented in [`CONTEXT.md`](../../CONTEXT.md) (`--api-key`, `--format`, `--workspace-id`, `--debug`, and the pagination flags `--cursor` / `--per-page` / `--max-pages` on `list`). Those are not repeated below.

## Commands

### `files-cli application-connections list`

List Application Connections.

| Flag | Type | Description |
| --- | --- | --- |
| `--sort-by` | object | If set, sort records by the specified field in either `asc` or `desc` direction. Valid fields are `workspace_id`, `name` or `application_key`. |
| `--filter` | object | If set, return records where the specified field is equal to the supplied value. Valid fields are `workspace_id` and `application_key`. Valid field combinations are `[ workspace_id, application_key ]`. |
| `--filter-prefix` | object | If set, return records where the specified field is prefixed by the supplied value. Valid fields are `application_key`. |

### `files-cli application-connections find`

Show Application Connection.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Application Connection ID. **Required.** |

### `files-cli application-connections create`

Create Application Connection.

| Flag | Type | Description |
| --- | --- | --- |
| `--name` | string | Connection display name. **Required.** |
| `--secret-id` | int64 | ID of the credential in the Secret Store, if the connection uses a credential. |
| `--application-key` | string | Application key from the Automation applications list. **Required.** |
| `--origin` | string | HTTPS origin for this connection. **Required.** |
| `--workspace-id` | int64 | Workspace that owns this connection. |

### `files-cli application-connections update`

Update Application Connection.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Application Connection ID. **Required.** |
| `--name` | string | Connection display name. |
| `--secret-id` | int64 | ID of the credential in the Secret Store, if the connection uses a credential. |

### `files-cli application-connections delete`

Delete Application Connection.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Application Connection ID. **Required.** |

