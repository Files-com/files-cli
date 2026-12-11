---
name: filescom-automation-form-filler-previews
description: |
  Files.com Automation Form Filler Previews via files-cli.
---

# filescom-automation-form-filler-previews

Files.com Automation Form Filler Previews management via files-cli.

All subcommands also accept the flags documented in [`CONTEXT.md`](../../CONTEXT.md) (`--api-key`, `--format`, `--workspace-id`, `--debug`, and the pagination flags `--cursor` / `--per-page` / `--max-pages` on `list`). Those are not repeated below.

## Commands

### `files-cli automation-form-filler-previews find`

Show Automation Form Filler Preview.

| Flag | Type | Description |
| --- | --- | --- |
| `--id` | int64 | Automation Form Filler Preview ID. **Required.** |

### `files-cli automation-form-filler-previews create`

Create Automation Form Filler Preview.

| Flag | Type | Description |
| --- | --- | --- |
| `--mode` | enum | Operation: inspect or preview. One of: `inspect`, `preview`. **Required.** |
| `--template-file` | string | DOCX, XLSX, or PDF template file path. **Required.** |
| `--mapping-script` | string | TransformScript mapping script. Required for PDF templates. |
| `--flatten-pdf` | bool | Flatten filled PDF fields. |
| `--shrink-pdf-text` | bool | Automatically size PDF text fields to fit their values. |

