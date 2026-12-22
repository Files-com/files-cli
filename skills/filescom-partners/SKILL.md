---
name: filescom-partners
description: |
  A Partner is a first-class entity that cleanly represents an external organization, enables delegated administration, and enforces strict boundaries.
---

# filescom-partners

A Partner is a first-class entity that cleanly represents an external organization, enables delegated administration, and enforces strict boundaries.

All subcommands also accept the flags documented in [`CONTEXT.md`](../../CONTEXT.md) (`--api-key`, `--format`, `--workspace-id`, `--debug`, and the pagination flags `--cursor` / `--per-page` / `--max-pages` on `list`). Those are not repeated below.

## Commands

### `files-cli partners list`

List Partners.

| Flag | Type | Description |
| --- | --- | --- |
| `--sort-by` | object | If set, sort records by the specified field in either `asc` or `desc` direction. Valid fields are `workspace_id` and `name`. |
| `--filter` | object | If set, return records where the specified field is equal to the supplied value. Valid fields are `workspace_id`. |

### `files-cli partners find`

Show Partner.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Partner ID. **Required.** |

### `files-cli partners create`

Create Partner.

| Flag | Type | Description |
| --- | --- | --- |
| `--ai-assistant-personality-id` | int64 | AI Assistant Personality ID assigned to this Partner, if any. Users in the Partner inherit it unless a direct per-user assignment overrides it. |
| `--allowed-ips` | string | A list of allowed IPs for this Partner. Newline delimited. Partner User IP access is allowed when the IP matches the Partner, User, or Site allowed IP lists. |
| `--allow-bypassing-2fa-policies` | bool | Allow Partner Admins to change Two-Factor Authentication requirements for Partner Users. |
| `--allow-credential-changes` | bool | Allow Partner Admins to change usernames and email addresses, and change or reset credentials, for users belonging to this Partner. |
| `--allow-providing-gpg-keys` | bool | Allow Partner Admins to provide GPG keys. |
| `--allow-user-creation` | bool | Allow Partner Admins to create users. |
| `--cc-emails-to-responsible-party` | bool | When `true`, the responsible User or Group receives eligible email copies for Partner Users without their own Responsible Party. Welcome emails trigger a separate onboarding notice. Password recovery links, email verification codes, and signed export links go only to the primary email address. |
| `--notes` | string | Notes about this Partner. |
| `--partner-channel-template-id` | int64 | First assigned Partner Channel Template ID, for compatibility. Use partner_channel_template_ids for all assignments. Writing this field replaces all assignments with this one Template; null removes all assignments. The list takes precedence when both fields are provided. |
| `--partner-channel-template-ids` | []int64 | IDs of Partner Channel Templates assigned to this Partner, in the same Site and Workspace. Providing this replaces all assignments; an empty array removes all assignments. Each Template maintains its own Channel. Unassigned Channels remain in place as manually managed Channels. |
| `--responsible-group-id` | int64 | ID of the Group responsible for this Partner. |
| `--responsible-user-id` | int64 | ID of the User responsible for this Partner. |
| `--show-partner-channel-home-page` | bool | Show Partner users a simplified home page built from this Partner's Channels. |
| `--tags` | string | Comma-separated list of Tags for this Partner. Tags are used for other features, such as UserLifecycleRules, which can target specific tags.  Tags must only contain lowercase letters, numbers, and hyphens. |
| `--name` | string | The name of the Partner. **Required.** |
| `--root-folder` | string | The root folder path for this Partner. **Required.** |
| `--workspace-id` | int64 | ID of the Workspace associated with this Partner. |

### `files-cli partners update`

Update Partner.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Partner ID. **Required.** |
| `--ai-assistant-personality-id` | int64 | AI Assistant Personality ID assigned to this Partner, if any. Users in the Partner inherit it unless a direct per-user assignment overrides it. |
| `--allowed-ips` | string | A list of allowed IPs for this Partner. Newline delimited. Partner User IP access is allowed when the IP matches the Partner, User, or Site allowed IP lists. |
| `--allow-bypassing-2fa-policies` | bool | Allow Partner Admins to change Two-Factor Authentication requirements for Partner Users. |
| `--allow-credential-changes` | bool | Allow Partner Admins to change usernames and email addresses, and change or reset credentials, for users belonging to this Partner. |
| `--allow-providing-gpg-keys` | bool | Allow Partner Admins to provide GPG keys. |
| `--allow-user-creation` | bool | Allow Partner Admins to create users. |
| `--cc-emails-to-responsible-party` | bool | When `true`, the responsible User or Group receives eligible email copies for Partner Users without their own Responsible Party. Welcome emails trigger a separate onboarding notice. Password recovery links, email verification codes, and signed export links go only to the primary email address. |
| `--notes` | string | Notes about this Partner. |
| `--partner-channel-template-id` | int64 | First assigned Partner Channel Template ID, for compatibility. Use partner_channel_template_ids for all assignments. Writing this field replaces all assignments with this one Template; null removes all assignments. The list takes precedence when both fields are provided. |
| `--partner-channel-template-ids` | []int64 | IDs of Partner Channel Templates assigned to this Partner, in the same Site and Workspace. Providing this replaces all assignments; an empty array removes all assignments. Each Template maintains its own Channel. Unassigned Channels remain in place as manually managed Channels. |
| `--responsible-group-id` | int64 | ID of the Group responsible for this Partner. |
| `--responsible-user-id` | int64 | ID of the User responsible for this Partner. |
| `--show-partner-channel-home-page` | bool | Show Partner users a simplified home page built from this Partner's Channels. |
| `--tags` | string | Comma-separated list of Tags for this Partner. Tags are used for other features, such as UserLifecycleRules, which can target specific tags.  Tags must only contain lowercase letters, numbers, and hyphens. |
| `--name` | string | The name of the Partner. |
| `--partnership-role` | enum | This site's role for this Partner in Connected Sites relationships. `host` is a Partner this site configured. `guest` is a Partner created by approving another site's connection request; it has no root folder and cannot hold users, permissions, or Partner Channels, or host a connection. `host_and_guest` is a configured Partner that is also the guest side of a connection. Promote a `guest` Partner by setting this to `host_and_guest` together with a `root_folder`. One of: `host`, `guest`, `host_and_guest`. |
| `--root-folder` | string | The root folder path for this Partner. |

### `files-cli partners delete`

Delete Partner.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Partner ID. **Required.** |

