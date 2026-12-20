---
name: filescom-form-field-sets
description: |
  A Form Field Set is a custom form that can be used for Share Link and Inbox registrations, Partner Channel uploads, and Shared Workflows.
---

# filescom-form-field-sets

A Form Field Set is a custom form that can be used for Share Link and Inbox registrations, Partner Channel uploads, and Shared Workflows.

Each Form Field Set contains one or more Form Fields. A form and all of its form fields are submitted in a single create request. The order of form fields in the array is the order they will be displayed.

Once created, a form field set can then be associated with one or more bundle(s) and/or inbox(s). Once associated, you will be required to submit well-formatted form-data when creating a bundle-registration or inbox registration.

Custom answers saved on a registration are saved as Custom Metadata on each file uploaded through that registration, with field labels as keys. This applies to existing registrations as well as new ones. Unanswered optional fields and values exceeding 1024 characters are omitted; the first 32 remaining answers in saved form-answer order are captured. Dates use YYYY-MM-DD. Existing answers with unavailable field definitions or unparseable dates are omitted. Built-in name, email, and company fields are excluded. Form answers take precedence over explicit upload metadata. Explicit upload metadata cannot set any label the form has used, including labels of edited or removed fields, so a label without a captured answer stays absent.

Multi-select answers are single CSV records without headers. The complete CSV value, including separators and quoting, counts toward the 1024-character limit. An oversized answer is omitted in full rather than capturing only some selections.

Enable require_complete_metadata_capture to reject answers exceeding these value or count limits instead of omitting them. Uploaded files use the labels and answers accepted at registration even if the form is edited later.

Editing a field definition creates a replacement field with a new ID and preserves the original definition for existing registration answers. Unchanged fields and fields moved within the layout retain their IDs. Use the returned form_layout when submitting new answers or editing the form again.

Authenticated form field set responses include historical definitions in form_fields so existing answers can still be interpreted. Only IDs in form_layout are current fields. Forms embedded in Share Link and Inbox responses contain current definitions only.

All subcommands also accept the flags documented in [`CONTEXT.md`](../../CONTEXT.md) (`--api-key`, `--format`, `--workspace-id`, `--debug`, and the pagination flags `--cursor` / `--per-page` / `--max-pages` on `list`). Those are not repeated below.

## Commands

### `files-cli form-field-sets list`

List Form Field Sets.

| Flag | Type | Description |
| --- | --- | --- |
| `--user-id` | int64 | User ID.  Provide a value of `0` to operate the current session's user. |

### `files-cli form-field-sets find`

Show Form Field Set.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Form Field Set ID. **Required.** |

### `files-cli form-field-sets create`

Create Form Field Set.

| Flag | Type | Description |
| --- | --- | --- |
| `--user-id` | int64 | User ID.  Provide a value of `0` to operate the current session's user. |
| `--title` | string | Title to be displayed |
| `--require-complete-metadata-capture` | bool | Reject answers over 1024 characters or more than 32 answered custom fields to ensure complete file metadata capture |
| `--workspace-id` | int64 | Workspace ID |
| `--skip-email` | bool | Skip validating form email |
| `--skip-name` | bool | Skip validating form name |
| `--skip-company` | bool | Skip validating company |
| `--form-fields` | []object | (no description) |

### `files-cli form-field-sets update`

Update Form Field Set.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Form Field Set ID. **Required.** |
| `--title` | string | Title to be displayed |
| `--require-complete-metadata-capture` | bool | Reject answers over 1024 characters or more than 32 answered custom fields to ensure complete file metadata capture |
| `--workspace-id` | int64 | Workspace ID |
| `--skip-email` | bool | Skip validating form email |
| `--skip-name` | bool | Skip validating form name |
| `--skip-company` | bool | Skip validating company |
| `--form-fields` | []object | (no description) |

### `files-cli form-field-sets delete`

Delete Form Field Set.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Form Field Set ID. **Required.** |

