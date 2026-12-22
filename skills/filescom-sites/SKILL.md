---
name: filescom-sites
description: |
  A Site is the place you'll come to update site settings, as well as manage site-wide API keys.
---

# filescom-sites

A Site is the place you'll come to update site settings, as well as manage site-wide API keys.

Most site settings can be set via the API.

All subcommands also accept the flags documented in [`CONTEXT.md`](../../CONTEXT.md) (`--api-key`, `--format`, `--workspace-id`, `--debug`, and the pagination flags `--cursor` / `--per-page` / `--max-pages` on `list`). Those are not repeated below.

## Commands

### `files-cli sites get`

Show Site Settings.

No flags beyond the global ones.

### `files-cli sites get-usage`

Get the most recent usage snapshot (usage data for billing purposes) for a Site.

No flags beyond the global ones.

### `files-cli sites extend-automation-migration-window`

Extend the Automations conversion window by up to six weeks beyond its originally announced end date.

| Flag | Type | Description |
| --- | --- | --- |
| `--end-date` | string | New conversion-window end date in YYYY-MM-DD format, in Eastern Time (EST/EDT). Must be a Tuesday, Wednesday, or Thursday. Can only extend the current end date, within six weeks of the originally announced end date. **Required.** |

### `files-cli sites update`

Update Site Settings.

| Flag | Type | Description |
| --- | --- | --- |
| `--name` | string | Site name |
| `--subdomain` | string | Site subdomain |
| `--domain` | string | Custom domain |
| `--domain-hsts-header` | bool | Send HSTS (HTTP Strict Transport Security) header when visitors access the site via a custom domain? |
| `--domain-letsencrypt-chain` | string | Letsencrypt chain to use when registering SSL Certificate for domain. No longer used as of 2026. |
| `--email` | string | Main email for this site |
| `--reply-to-email` | string | Reply-to email for this site |
| `--allow-bundle-names` | bool | Are manual Bundle names allowed? |
| `--bundle-expiration` | int64 | Site-wide Bundle expiration in days |
| `--bundle-max-uses` | int64 | Maximum visitors per Share Link on this Site. Applies immediately to existing Share Links and across all Workspaces. Null disables the Site-wide cap. |
| `--dangerously-use-custom-domain-for-transfer-urls` | bool | Allow eligible Remote Server Mount and Files.com Agent transfer URLs to use the Site's custom domain. Enabling can serve file content from the same hostname as the signed-in web app. Disabled by default. |
| `--welcome-email-enabled` | bool | Will the welcome email be sent to new users? |
| `--ask-about-overwrites` | bool | If false, rename conflicting files instead of asking for overwrite confirmation.  Only applies to web interface. |
| `--show-request-access-link` | bool | Show request access link for users without access?  Currently unused. |
| `--always-mkdir-parents` | bool | Create parent directories if they do not exist during uploads?  This is primarily used to work around broken upload clients that assume servers will perform this step. |
| `--welcome-email-cc` | string | Copy welcome emails to this address when the email contains neither a create-password link nor a password. |
| `--welcome-email-subject` | string | Include this email subject in welcome emails if enabled |
| `--welcome-custom-text` | string | Custom text send in user welcome email |
| `--language` | string | Site default language |
| `--windows-mode-ftp` | bool | Does FTP user Windows emulation mode? |
| `--default-time-zone` | string | Site default time zone |
| `--desktop-app` | bool | Is the desktop app enabled? |
| `--desktop-app-session-ip-pinning` | bool | Is desktop app session IP pinning enabled? |
| `--desktop-app-session-lifetime` | int64 | Desktop app session lifetime (in hours) |
| `--mobile-app` | bool | Is the mobile app enabled? |
| `--mobile-app-session-ip-pinning` | bool | Is mobile app session IP pinning enabled? |
| `--mobile-app-session-lifetime` | int64 | Mobile app session lifetime (in hours) |
| `--folder-permissions-groups-only` | bool | If true, permissions for this site must be bound to a group (not a user). |
| `--welcome-screen` | string | Does the welcome screen appear? |
| `--office-integration-available` | bool | If true, allows users to use a document editing integration. |
| `--office-integration-type` | string | Which document editing integration to support. Files.com Editor or Microsoft Office for the Web. |
| `--pin-all-remote-servers-to-site-region` | bool | If true, we will ensure that all internal communications with any remote server are made through the primary region of the site. This setting overrides individual remote server settings. |
| `--motd-text` | string | A message to show users when they connect via FTP or SFTP. |
| `--motd-use-for-ftp` | bool | Show message to users connecting via FTP |
| `--motd-use-for-sftp` | bool | Show message to users connecting via SFTP |
| `--left-navigation-visibility` | object | Visibility settings for account navigation |
| `--disable-all-ai-features` | bool | If true, all AI features are disabled for this site. |
| `--ai-feature-availability` | object | Availability settings for AI features. Each feature requires the site_admins, workspace_admins, folder_admins, and all_users keys. Optional selected_group_members defaults to false; when true, members of at least one group in group_ids get access regardless of the other options. All availability options are additive: any enabled option matching the user grants access. Optional group_ids is an array of integer IDs of active groups on this site, from any workspace. Omitted or empty group_ids grants no access through selected_group_members and does not affect other options. Disabling all AI features overrides these settings. |
| `--mcp-dcr-enabled` | bool | Is OAuth DCR (dynamic client registration) for MCP enabled? |
| `--additional-text-file-types` | []string | Additional extensions that are considered text files |
| `--bundle-require-note` | bool | Do Bundles require internal notes? |
| `--bundle-send-shared-receipts` | bool | Do Bundle creators receive receipts of invitations? |
| `--bundles-default-owned-by-primary-group` | bool | If true, new Share Links created by a user with a primary group will default to that group as owner. |
| `--calculate-file-checksums-crc32` | bool | Calculate CRC32 checksums for files? |
| `--calculate-file-checksums-md5` | bool | Calculate MD5 checksums for files? |
| `--calculate-file-checksums-sha1` | bool | Calculate SHA1 checksums for files? |
| `--calculate-file-checksums-sha256` | bool | Calculate SHA256 checksums for files? |
| `--legacy-checksums-mode` | bool | Use legacy checksums mode? |
| `--migrate-remote-server-sync-to-sync` | bool | If true, we will migrate all remote server syncs to the new Sync model. |
| `--as2-message-retention-days` | int64 | Number of days to retain AS2 messages (incoming and outgoing). |
| `--file-activity-events-enabled` | bool | If true, file operations produce file_action.activity.v1 EventChannel events in all workspaces. Defaults to false; subscription filters and workspace access still control delivery. |
| `--username-display` | string | How usernames are displayed in the web UI. Can be `username_only`, `full_name_only`, `full_name_username`, `full_name_company`, or `full_name_username_company`. |
| `--integration-centric-remote-server-admin-access` | string | Administrator access to user-owned Remote Servers in every Workspace: always_visible (default), never_visible, user_choice_default_visible, or user_choice_default_personal. Forced modes override owner preferences; choice modes use the preference or their default. |
| `--session-expiry-minutes` | int64 | Session expiry in minutes, from 15 to 10080. Set to null to use the default. |
| `--legacy-pairing-enabled` | bool | Allow legacy app pairing in all workspaces? Disabled for new sites; existing sites remain enabled until changed. Disabling blocks new pairing exchanges without revoking existing app credentials or affecting OAuth sign-in. Site administrators can re-enable it. |
| `--ssl-required` | bool | Is SSL required?  Disabling this is insecure. |
| `--ftp-tls-session-reuse-required` | bool | Require TLS-protected FTP data connections to reuse the control connection TLS session? Applies to all workspaces. |
| `--sftp-insecure-ciphers` | bool | If true, we will allow weak and known insecure ciphers to be used for SFTP connections.  Enabling this setting severely weakens the security of your site and it is not recommend, except as a last resort for compatibility. |
| `--sftp-insecure-diffie-hellman` | bool | If true, we will allow weak Diffie Hellman parameters to be used within ciphers for SFTP that are otherwise on our secure list.  This has the effect of making the cipher weaker than our normal threshold for security, but is required to support certain legacy or broken SSH and MFT clients.  Enabling this weakens security, but not nearly as much as enabling the full `sftp_insecure_ciphers` option. |
| `--disable-files-certificate-generation` | bool | If set, Files.com will not set the CAA records required to generate future SSL certificates for this domain. |
| `--fedramp` | bool | Are FedRAMP security restrictions enabled for this site? |
| `--user-lockout` | bool | Will users be locked out after incorrect login attempts? |
| `--user-lockout-tries` | int64 | Number of login tries within `user_lockout_within` hours before users are locked out |
| `--user-lockout-within` | int64 | Number of hours for user lockout window |
| `--user-lockout-lock-period` | int64 | How many hours to lock user out for failed password? |
| `--include-password-in-welcome-email` | bool | Include password in emails to new users? |
| `--allowed-countries` | string | Comma separated list of allowed Country codes |
| `--allowed-ips` | string | List of allowed IP addresses |
| `--allow-user-level-2fa-override` | bool | Allow the site-wide two-factor authentication requirement to be overriden on a per-user-basis? |
| `--allow-user-level-allowed-ip-override` | bool | Allow the site-wide allowed IP restriction to be overriden on a per-user-basis? |
| `--allow-user-level-ssl-override` | bool | Allow the site-wide FTP SSL requirement to be overriden on a per-user-basis? |
| `--allow-user-level-ftp-tls-session-reuse-override` | bool | Allow per-user overrides of the FTP TLS session reuse requirement? |
| `--enforce-parent-site-user-ip-restrictions` | bool | Require Parent Site users entering this Child Site to match its allowed IP addresses in addition to their existing IP restrictions. Applies to all Workspaces. Defaults to false. |
| `--disallowed-countries` | string | Comma separated list of disallowed Country codes |
| `--days-to-retain-backups` | int64 | Number of days to keep deleted files |
| `--max-prior-passwords` | int64 | Number of prior passwords to disallow |
| `--password-validity-days` | int64 | Number of days password is valid |
| `--password-min-length` | int64 | Shortest password length for users |
| `--password-require-letter` | bool | Require a letter in passwords? |
| `--password-require-mixed` | bool | Require lower and upper case letters in passwords? |
| `--password-require-special` | bool | Require special characters in password? |
| `--password-require-number` | bool | Require a number in passwords? |
| `--password-require-unbreached` | bool | Require passwords that have not been previously breached? (see https://haveibeenpwned.com/) |
| `--require-logout-from-bundles-and-inboxes` | bool | If true, we will hide the 'Remember Me' box on Inbox and Bundle registration pages, requiring that the user logout and log back in every time they visit the page. |
| `--dav-user-root-enabled` | bool | Use user FTP roots also for WebDAV? |
| `--sftp-user-root-enabled` | bool | Use user FTP roots also for SFTP? |
| `--disable-password-reset` | bool | Is password reset disabled? |
| `--immutable-files` | bool | Are files protected from modification? |
| `--bundle-not-found-message` | string | Custom error message to show when bundle is not found. |
| `--bundle-password-required` | bool | Do Bundles require password protection? |
| `--bundle-require-registration` | bool | Do Bundles require registration? |
| `--bundle-require-share-recipient` | bool | Do Bundles require recipients for sharing? |
| `--bundle-send-one-time-password-to-recipient-at-registration` | bool | If true, new Share Links must send a one-time password to the recipient when they register. Requires bundle_require_share_recipient and cannot be enabled with bundle_password_required. |
| `--bundle-registration-notifications` | string | Do Bundle owners receive registration notification? |
| `--bundle-activity-notifications` | string | Do Bundle owners receive activity notifications? |
| `--bundle-upload-receipt-notifications` | string | Do Bundle uploaders receive upload confirmation notifications? |
| `--document-edits-in-bundle-allowed` | bool | If true, allow public viewers of Bundles with full permissions to use document editing integrations. |
| `--password-requirements-apply-to-bundles` | bool | Require bundles' passwords, and passwords for other items (inboxes, public shares, etc.) to conform to the same requirements as users' passwords? |
| `--prevent-root-permissions-for-non-site-admins` | bool | If true, we will prevent non-administrators from receiving any permissions directly on the root folder.  This is commonly used to prevent the accidental application of permissions. |
| `--restrict-root-folder-behaviors-to-site-admins` | bool | If true, only site admins may create, modify, or delete any behavior at the site root, or a skip that would disable one. |
| `--root-folder-behaviors-apply-to-workspaces` | bool | If true, supported protective behaviors at the site root also apply within named workspaces. Requires restrict_root_folder_behaviors_to_site_admins to be enabled. |
| `--opt-out-global` | bool | Use servers in the USA only? |
| `--use-provided-modified-at` | bool | Allow uploaders to set `provided_modified_at` for uploaded files? |
| `--custom-namespace` | bool | Is this site using a custom namespace for users? |
| `--non-sso-groups-allowed` | bool | If true, groups can be manually created / modified / deleted by Site Admins. Otherwise, groups can only be managed via your SSO provider. |
| `--non-sso-users-allowed` | bool | If true, users can be manually created / modified / deleted by Site Admins. Otherwise, users can only be managed via your SSO provider. |
| `--sharing-enabled` | bool | Allow bundle creation |
| `--snapshot-sharing-enabled` | bool | Allow snapshot share links creation |
| `--user-requests-enabled` | bool | Enable User Requests feature |
| `--user-requests-notify-admins` | bool | Send email to site admins when a user request is received? |
| `--dav-enabled` | bool | Is WebDAV enabled? |
| `--files-com-remote-server-enabled` | bool | Allow other Files.com sites to use this site's API keys for native Files.com Remote Server connections? Defaults to true and applies to all keys and workspaces on this site. When false, new pairings and access through existing connections are rejected without revoking keys or deleting connections. Re-enabling permits access again with usable keys. Does not disable this site's connections to other sites, ordinary API access, or Connected Sites. |
| `--ftp-enabled` | bool | Is FTP enabled? |
| `--s3-compatible-endpoint-enabled` | bool | Is the S3-compatible endpoint enabled for all users and workspaces on this site? Defaults to true. When false, user and group S3 permissions do not allow access. |
| `--sftp-enabled` | bool | Is SFTP enabled? |
| `--sftp-finalize-partial-uploads` | bool | Finalize partial SFTP uploads from interrupted connections? Default: true. |
| `--users-can-create-api-keys` | bool | Allow users to create their own API keys? |
| `--users-can-create-ssh-keys` | bool | Allow users to create their own SSH keys? |
| `--show-user-notifications-log-in-link` | bool | Show log in link in user notifications? |
| `--exavault-api-available` | bool | Allow the legacy ExaVault v1.2 and v2.0 APIs across all Workspaces. Only Files.com can enable them. Site Administrators can disable them permanently; once disabled, nobody can re-enable them. New sites default to disabled. |
| `--sftp-host-key-type` | string | Sftp Host Key Type |
| `--active-sftp-host-key-id` | int64 | Id of the currently selected custom SFTP Host Key |
| `--active-sftp-host-key-ids` | []int64 | Ids of the selected custom SFTP Host Keys |
| `--protocol-access-groups-only` | bool | If true, protocol access permissions on users will be ignored, and only protocol access permissions set on Groups will be honored.  Make sure that your current user is a member of a group with API permission when changing this value to avoid locking yourself out of your site. |
| `--revoke-bundle-access-on-disable-or-delete` | bool | Auto-removes bundles for disabled/deleted users and enforces bundle expiry within user access period. |
| `--group-admins-can-add-users` | bool | Allow group admins to create users in their groups |
| `--group-admins-can-manage-group-memberships` | bool | Allow group admins to add or remove existing users in their groups |
| `--group-admins-can-delete-users` | bool | Allow group admins to delete users in their groups |
| `--group-admins-can-enable-disable-users` | bool | Allow group admins to enable or disable users in their groups |
| `--group-admins-can-modify-users` | bool | Allow group admins to modify users in their groups |
| `--group-admins-can-bypass-user-lifecycle-rules` | bool | Allow group admins to exempt users in their groups from lifecycle rules |
| `--group-admins-can-reset-passwords` | bool | Allow group admins to reset passwords for users in their groups |
| `--group-admins-can-set-user-password` | bool | Allow group admins to set password authentication method |
| `--child-site-folder-admins-can-see-parent-site-directory` | bool | If true, administrators on this site's Child Sites, including Folder Admins, can list this site's Default Workspace users and groups and grant them folder permissions and notifications on Child Site paths. |
| `--workspace-folder-admins-can-see-default-workspace-directory` | bool | If true, Workspace Administrators and Folder Admins in a Custom Workspace can list the Default Workspace users and groups that have permissions in that Workspace and choose them as Email Notification recipients. |
| `--bundle-recipient-blacklist-free-email-domains` | bool | Disallow free email domains for Bundle/Inbox recipients? |
| `--bundle-recipient-blacklist-domains` | []string | List of email domains to disallow when entering a Bundle/Inbox recipients |
| `--admins-bypass-locked-subfolders` | bool | Allow admins to bypass the locked subfolders setting. |
| `--allowed-2fa-method-sms` | bool | Is SMS two factor authentication allowed? |
| `--allowed-2fa-method-totp` | bool | Is TOTP two factor authentication allowed? |
| `--allowed-2fa-method-webauthn` | bool | Is WebAuthn two factor authentication allowed? |
| `--allowed-2fa-method-yubi` | bool | Is yubikey two factor authentication allowed? |
| `--allowed-2fa-method-email` | bool | Is OTP via email two factor authentication allowed? |
| `--allowed-2fa-method-static` | bool | Is OTP via static codes for two factor authentication allowed? |
| `--allowed-2fa-method-bypass-for-ftp-sftp-dav` | bool | Are users allowed to configure their two factor authentication to be bypassed for FTP/SFTP/WebDAV? |
| `--require-2fa` | bool | Require two-factor authentication for all users? |
| `--require-2fa-exempt-all-sso-users` | bool | If true, SSO users using the default user-level two-factor authentication setting are exempt from the site-wide two-factor authentication requirement. |
| `--require-2fa-user-type` | string | What type of user is required to use two-factor authentication (when require_2fa is set to `true` for this site)? |
| `--color2-top` | string | Top bar background color |
| `--color2-left` | string | Page link and button color |
| `--color2-link` | string | Top bar link color |
| `--color2-text` | string | Page link and button color |
| `--color2-top-text` | string | Top bar text color |
| `--site-header` | string | Custom site header text for authenticated pages |
| `--site-footer` | string | Custom site footer text for authenticated pages |
| `--site-public-header` | string | Custom site header text for public pages |
| `--site-public-footer` | string | Custom site footer text for public pages |
| `--login-help-text` | string | Login help text |
| `--use-dedicated-ips-for-smtp` | bool | If using custom SMTP, should we use dedicated IPs to deliver emails? |
| `--email-footer-custom-text` | string | Custom footer text for system-generated emails (as Markdown). Supports standard strftime date/time patterns like %Y (4-digit year), %m (month), %d (day). |
| `--smtp-address` | string | SMTP server hostname or IP. Changing this clears the saved password unless smtp_password is provided with the change. |
| `--smtp-authentication` | string | SMTP server authentication type |
| `--smtp-from` | string | From address to use when mailing through custom SMTP |
| `--smtp-username` | string | SMTP server username |
| `--smtp-port` | int64 | SMTP server port |
| `--smtp-ssl` | string | Custom SMTP encryption mode: if_available (default) uses STARTTLS when offered and otherwise sends credentials and messages unencrypted. A certificate-verified STARTTLS connection automatically changes if_available to require unless smtp_ssl is managed by a parent policy. require requires STARTTLS before authentication; require_implicit uses TLS from connection start; never disables TLS. TLS verifies the server certificate against smtp_address. Encryption is never automatically downgraded. |
| `--uploads-via-email-authentication` | bool | Require email authentication, virus, and spam checks for incoming emails to Inboxes and Incoming Email Automations in every Workspace on this site? |
| `--bundle-watermark-value` | object | Preview watermark settings applied to all bundle items. Uses the same keys as Behavior.value |
| `--icon16-file` | file | (no description) |
| `--icon16-delete` | bool | If true, will delete the file stored in icon16 |
| `--icon32-file` | file | (no description) |
| `--icon32-delete` | bool | If true, will delete the file stored in icon32 |
| `--icon48-file` | file | (no description) |
| `--icon48-delete` | bool | If true, will delete the file stored in icon48 |
| `--icon128-file` | file | (no description) |
| `--icon128-delete` | bool | If true, will delete the file stored in icon128 |
| `--logo-file` | file | (no description) |
| `--logo-delete` | bool | If true, will delete the file stored in logo |
| `--bundle-watermark-attachment-file` | file | (no description) |
| `--bundle-watermark-attachment-delete` | bool | If true, will delete the file stored in bundle_watermark_attachment |
| `--login-page-background-image-file` | file | (no description) |
| `--login-page-background-image-delete` | bool | If true, will delete the file stored in login_page_background_image |
| `--disable-2fa-with-delay` | bool | If set to true, we will begin the process of disabling 2FA on this site. |
| `--redirect-old-subdomain` | bool | If true, and if changing the site subdomain, then create a redirect from the previous Files.com subdomain to the new Files.com subdomain. |
| `--smtp-password` | string | Password for SMTP server. Required when changing smtp_address if SMTP authentication is enabled. |

