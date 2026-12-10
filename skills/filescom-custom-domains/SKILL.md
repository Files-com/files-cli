---
name: filescom-custom-domains
description: |
  A CustomDomain object represents an additional customer-owned domain that routes to a Files.com site.
---

# filescom-custom-domains

A CustomDomain object represents an additional customer-owned domain that routes to a Files.com site.

All subcommands also accept the flags documented in [`CONTEXT.md`](../../CONTEXT.md) (`--api-key`, `--format`, `--workspace-id`, `--debug`, and the pagination flags `--cursor` / `--per-page` / `--max-pages` on `list`). Those are not repeated below.

## Commands

### `files-cli custom-domains list`

List Custom Domains.

| Flag | Type | Description |
| --- | --- | --- |
| `--sort-by` | object | If set, sort records by the specified field in either `asc` or `desc` direction. Valid fields are `workspace_id`, `id` or `available_to_all_workspaces`. |
| `--filter` | object | If set, return records where the specified field is equal to the supplied value. Valid fields are `workspace_id`. |

### `files-cli custom-domains find`

Show Custom Domain.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Custom Domain ID. **Required.** |

### `files-cli custom-domains create`

Create Custom Domain.

| Flag | Type | Description |
| --- | --- | --- |
| `--available-to-all-workspaces` | bool | Allow all workspaces to use this default-workspace Custom Domain. |
| `--workspace-id` | int64 | Workspace ID (0 for the default workspace). |
| `--destination` | enum | Where this custom domain routes. Can be `site_alias`, `public_hosting`, `s3_endpoint`, `file_content`, or `unassigned` (not routing traffic). Each Site can have one File Content domain in its default workspace. It applies to the whole Site and uses the Site's existing dedicated HTTPS IPs. Set to `unassigned` automatically when a bound `public_hosting` folder behavior is deleted, and can be set manually via the API for any reason. One of: `site_alias`, `public_hosting`, `s3_endpoint`, `unassigned`, `file_content`. |
| `--s3-cors-allowed-origins` | []string | Exact HTTP or HTTPS origins allowed to make cross-origin S3 requests on this custom domain. Requires destination s3_endpoint. Include nondefault ports when needed. Wildcards and null origins are not supported. An unset or empty list disables CORS. |
| `--folder-behavior-id` | int64 | Public Hosting behavior ID when this domain routes to a specific Public Hosting behavior.  Preserved as historical context when `destination` becomes `unassigned`. |
| `--ssl-certificate-id` | int64 | Current SSL certificate ID. |
| `--domain` | string | Customer-owned domain name. **Required.** |

### `files-cli custom-domains create-allocate-ip`

Allocate dedicated IP addresses to this Custom Domain.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Custom Domain ID. **Required.** |
| `--count` | int64 | Number of dedicated IP addresses to allocate. One of: `1`, `2`. **Required.** |

### `files-cli custom-domains update`

Update Custom Domain.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Custom Domain ID. **Required.** |
| `--available-to-all-workspaces` | bool | Allow all workspaces to use this default-workspace Custom Domain. |
| `--workspace-id` | int64 | Workspace ID (0 for the default workspace). |
| `--destination` | enum | Where this custom domain routes. Can be `site_alias`, `public_hosting`, `s3_endpoint`, `file_content`, or `unassigned` (not routing traffic). Each Site can have one File Content domain in its default workspace. It applies to the whole Site and uses the Site's existing dedicated HTTPS IPs. Set to `unassigned` automatically when a bound `public_hosting` folder behavior is deleted, and can be set manually via the API for any reason. One of: `site_alias`, `public_hosting`, `s3_endpoint`, `unassigned`, `file_content`. |
| `--s3-cors-allowed-origins` | []string | Exact HTTP or HTTPS origins allowed to make cross-origin S3 requests on this custom domain. Requires destination s3_endpoint. Include nondefault ports when needed. Wildcards and null origins are not supported. An unset or empty list disables CORS. |
| `--folder-behavior-id` | int64 | Public Hosting behavior ID when this domain routes to a specific Public Hosting behavior.  Preserved as historical context when `destination` becomes `unassigned`. |
| `--ssl-certificate-id` | int64 | Current SSL certificate ID. |
| `--domain` | string | Customer-owned domain name. |

### `files-cli custom-domains delete`

Delete Custom Domain.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Custom Domain ID. **Required.** |

