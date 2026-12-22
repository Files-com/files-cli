package cmd

import (
	"fmt"
	"reflect"

	"github.com/Files-com/files-cli/lib"
	"github.com/Files-com/files-cli/lib/clierr"
	files_sdk "github.com/Files-com/files-sdk-go/v3"
	flib "github.com/Files-com/files-sdk-go/v3/lib"
	"github.com/Files-com/files-sdk-go/v3/partner"
	"github.com/spf13/cobra"
)

func init() {
	RootCmd.AddCommand(Partners())
}

func Partners() *cobra.Command {
	Partners := &cobra.Command{
		Use:   "partners [command]",
		Short: "A Partner is a first-class entity that cleanly represents an external organization, enables delegated administration, and enforces strict boundaries.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return clierr.Errorf(clierr.ErrorCodeUsage, "invalid command partners\n\t%v", args[0])
		},
	}
	var fieldsList []string
	var formatList []string
	usePagerList := true
	filterbyList := make(map[string]string)
	paramsPartnerList := files_sdk.PartnerListParams{}
	var MaxPagesList int64
	var jsonEnvelopeList bool
	var listSortByArgs string
	var listFilterArgs []string

	cmdList := &cobra.Command{
		Use:     "list",
		Short:   "List Partners",
		Long:    `List Partners`,
		Args:    cobra.NoArgs,
		Aliases: []string{"ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			params := paramsPartnerList
			params.MaxPages = MaxPagesList
			var envelopeStyle string
			if jsonEnvelopeList {
				var envelopeErr error
				if envelopeStyle, envelopeErr = lib.PrepareJSONEnvelope(cmd, Profile(cmd).Current().SetResourceFormat(cmd, formatList), &params.MaxPages); envelopeErr != nil {
					return envelopeErr
				}
			}

			parsedListSortBy, parseListSortByErr := lib.ParseAPIListSortFlag("sort-by", listSortByArgs)
			if parseListSortByErr != nil {
				return parseListSortByErr
			}
			if parsedListSortBy != nil {
				params.SortBy = parsedListSortBy
			}
			parsedListFilter, parseListFilterErr := lib.ParseAPIListQueryFlag("filter", listFilterArgs)
			if parseListFilterErr != nil {
				return parseListFilterErr
			}
			if parsedListFilter != nil {
				params.Filter = parsedListFilter
			}

			client := partner.Client{Config: config}
			it, err := client.List(params, files_sdk.WithContext(ctx))
			it.OnPageError = func(err error) (*[]interface{}, error) {
				overriddenValues, newErr := lib.ErrorWithOriginalResponse(err, config.Logger)
				values, ok := overriddenValues.([]interface{})
				if ok {
					return &values, newErr
				} else {
					return &[]interface{}{}, newErr
				}
			}
			if err != nil {
				return lib.CliClientError(Profile(cmd), err, cmd.ErrOrStderr())
			}
			var listFilter lib.FilterIter
			if len(filterbyList) > 0 {
				listFilter = func(i interface{}) (interface{}, bool, error) {
					matchOk, err := lib.MatchFilter(filterbyList, i)
					return i, matchOk, err
				}
			}
			if jsonEnvelopeList {
				err = lib.JSONEnvelopeIter(it, fieldsList, listFilter, usePagerList, envelopeStyle, cmd.OutOrStdout())
			} else {
				err = lib.FormatIter(ctx, it, Profile(cmd).Current().SetResourceFormat(cmd, formatList), fieldsList, usePagerList, listFilter, cmd.OutOrStdout())
			}
			return lib.CliClientError(Profile(cmd), err, cmd.ErrOrStderr())
		},
	}

	cmdList.Flags().StringToStringVar(&filterbyList, "filter-by", filterbyList, "Client-side wildcard filtering, for example field-name=*.jpg or field-name=?ello")
	lib.SetFlagDisplayType(cmdList.Flags(), "filter-by", "field=pattern")
	cmdList.Flags().StringVar(&listSortByArgs, "sort-by", "", "Sort partners by field in ascending or descending order.")
	lib.SetFlagDisplayType(cmdList.Flags(), "sort-by", "field=asc|desc")
	cmdList.Flags().StringArrayVar(&listFilterArgs, "filter", []string{}, "Find partners where field exactly matches value.")
	lib.SetFlagDisplayType(cmdList.Flags(), "filter", "field=value")

	cmdList.Flags().StringVar(&paramsPartnerList.Cursor, "cursor", "", "Used for pagination.  When a list request has more records available, cursors are provided in the response headers `X-Files-Cursor-Next` and `X-Files-Cursor-Prev`.  Send one of those cursor value here to resume an existing list from the next available record.  Note: many of our SDKs have iterator methods that will automatically handle cursor-based pagination.")
	cmdList.Flags().Int64Var(&paramsPartnerList.PerPage, "per-page", 0, "Number of records to show per page.  (Max: 10000, 1,000 or less is recommended).")

	cmdList.Flags().Int64VarP(&MaxPagesList, "max-pages", "m", 0, "When per-page is set max-pages limits the total number of pages requested")
	cmdList.Flags().StringSliceVar(&fieldsList, "fields", []string{}, "comma separated list of field names to include in response")
	cmdList.Flags().StringSliceVar(&formatList, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdList.Flags().BoolVar(&usePagerList, "use-pager", usePagerList, "Use $PAGER (.ie less, more, etc)")
	cmdList.Flags().BoolVar(&jsonEnvelopeList, "json-envelope", false, lib.JSONEnvelopeHelpText)
	lib.SetCommandEffect(cmdList, lib.EffectReadOnly)
	lib.SetCommandResponse(cmdList, "Partner", true)
	Partners.AddCommand(cmdList)
	var fieldsFind []string
	var formatFind []string
	usePagerFind := true
	paramsPartnerFind := files_sdk.PartnerFindParams{}

	cmdFind := &cobra.Command{
		Use:   "find",
		Short: `Show Partner`,
		Long:  `Show Partner`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := partner.Client{Config: config}

			var partner interface{}
			var err error
			partner, err = client.Find(paramsPartnerFind, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), partner, err, Profile(cmd).Current().SetResourceFormat(cmd, formatFind), fieldsFind, usePagerFind, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdFind.Flags().Int64Var(&paramsPartnerFind.Id, "id", 0, "Partner ID.")
	lib.SetFlagAPIRequired(cmdFind.Flags(), "id")

	cmdFind.Flags().StringSliceVar(&fieldsFind, "fields", []string{}, "comma separated list of field names")
	cmdFind.Flags().StringSliceVar(&formatFind, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdFind.Flags().BoolVar(&usePagerFind, "use-pager", usePagerFind, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdFind, lib.EffectReadOnly)
	lib.SetCommandResponse(cmdFind, "Partner", false)
	Partners.AddCommand(cmdFind)
	var fieldsCreate []string
	var formatCreate []string
	usePagerCreate := true
	createAllowBypassing2faPolicies := true
	createAllowCredentialChanges := true
	createAllowProvidingGpgKeys := true
	createAllowUserCreation := true
	createCcEmailsToResponsibleParty := true
	createShowPartnerChannelHomePage := true
	paramsPartnerCreate := files_sdk.PartnerCreateParams{}

	cmdCreate := &cobra.Command{
		Use:   "create",
		Short: `Create Partner`,
		Long:  `Create Partner`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := partner.Client{Config: config}

			if cmd.Flags().Changed("allow-bypassing-2fa-policies") {
				paramsPartnerCreate.AllowBypassing2faPolicies = flib.Bool(createAllowBypassing2faPolicies)
			}
			if cmd.Flags().Changed("allow-credential-changes") {
				paramsPartnerCreate.AllowCredentialChanges = flib.Bool(createAllowCredentialChanges)
			}
			if cmd.Flags().Changed("allow-providing-gpg-keys") {
				paramsPartnerCreate.AllowProvidingGpgKeys = flib.Bool(createAllowProvidingGpgKeys)
			}
			if cmd.Flags().Changed("allow-user-creation") {
				paramsPartnerCreate.AllowUserCreation = flib.Bool(createAllowUserCreation)
			}
			if cmd.Flags().Changed("cc-emails-to-responsible-party") {
				paramsPartnerCreate.CcEmailsToResponsibleParty = flib.Bool(createCcEmailsToResponsibleParty)
			}
			if cmd.Flags().Changed("show-partner-channel-home-page") {
				paramsPartnerCreate.ShowPartnerChannelHomePage = flib.Bool(createShowPartnerChannelHomePage)
			}

			var partner interface{}
			var err error
			partner, err = client.Create(paramsPartnerCreate, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), partner, err, Profile(cmd).Current().SetResourceFormat(cmd, formatCreate), fieldsCreate, usePagerCreate, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdCreate.Flags().Int64Var(&paramsPartnerCreate.AiAssistantPersonalityId, "ai-assistant-personality-id", 0, "AI Assistant Personality ID assigned to this Partner, if any. Users in the Partner inherit it unless a direct per-user assignment overrides it.")
	cmdCreate.Flags().StringVar(&paramsPartnerCreate.AllowedIps, "allowed-ips", "", "A list of allowed IPs for this Partner. Newline delimited. Partner User IP access is allowed when the IP matches the Partner, User, or Site allowed IP lists.")
	cmdCreate.Flags().BoolVar(&createAllowBypassing2faPolicies, "allow-bypassing-2fa-policies", createAllowBypassing2faPolicies, "Allow Partner Admins to change Two-Factor Authentication requirements for Partner Users.")
	cmdCreate.Flags().BoolVar(&createAllowCredentialChanges, "allow-credential-changes", createAllowCredentialChanges, "Allow Partner Admins to change usernames and email addresses, and change or reset credentials, for users belonging to this Partner.")
	cmdCreate.Flags().BoolVar(&createAllowProvidingGpgKeys, "allow-providing-gpg-keys", createAllowProvidingGpgKeys, "Allow Partner Admins to provide GPG keys.")
	cmdCreate.Flags().BoolVar(&createAllowUserCreation, "allow-user-creation", createAllowUserCreation, "Allow Partner Admins to create users.")
	cmdCreate.Flags().BoolVar(&createCcEmailsToResponsibleParty, "cc-emails-to-responsible-party", createCcEmailsToResponsibleParty, "When `true`, the responsible User or Group receives eligible email copies for Partner Users without their own Responsible Party. Welcome emails trigger a separate onboarding notice. Password recovery links, email verification codes, and signed export links go only to the primary email address.")
	cmdCreate.Flags().StringVar(&paramsPartnerCreate.Notes, "notes", "", "Notes about this Partner.")
	cmdCreate.Flags().Int64Var(&paramsPartnerCreate.PartnerChannelTemplateId, "partner-channel-template-id", 0, "First assigned Partner Channel Template ID, for compatibility. Use partner_channel_template_ids for all assignments. Writing this field replaces all assignments with this one Template; null removes all assignments. The list takes precedence when both fields are provided.")
	cmdCreate.Flags().Int64SliceVar(&paramsPartnerCreate.PartnerChannelTemplateIds, "partner-channel-template-ids", []int64{}, "IDs of Partner Channel Templates assigned to this Partner, in the same Site and Workspace. Providing this replaces all assignments; an empty array removes all assignments. Each Template maintains its own Channel. Unassigned Channels remain in place as manually managed Channels.")
	cmdCreate.Flags().Int64Var(&paramsPartnerCreate.ResponsibleGroupId, "responsible-group-id", 0, "ID of the Group responsible for this Partner.")
	cmdCreate.Flags().Int64Var(&paramsPartnerCreate.ResponsibleUserId, "responsible-user-id", 0, "ID of the User responsible for this Partner.")
	cmdCreate.Flags().BoolVar(&createShowPartnerChannelHomePage, "show-partner-channel-home-page", createShowPartnerChannelHomePage, "Show Partner users a simplified home page built from this Partner's Channels.")
	cmdCreate.Flags().StringVar(&paramsPartnerCreate.Tags, "tags", "", "Comma-separated list of Tags for this Partner. Tags are used for other features, such as UserLifecycleRules, which can target specific tags.  Tags must only contain lowercase letters, numbers, and hyphens.")
	cmdCreate.Flags().StringVar(&paramsPartnerCreate.Name, "name", "", "The name of the Partner.")
	lib.SetFlagAPIRequired(cmdCreate.Flags(), "name")
	cmdCreate.Flags().StringVar(&paramsPartnerCreate.RootFolder, "root-folder", "", "The root folder path for this Partner.")
	lib.SetFlagAPIRequired(cmdCreate.Flags(), "root-folder")
	cmdCreate.Flags().Int64Var(&paramsPartnerCreate.WorkspaceId, "workspace-id", 0, "ID of the Workspace associated with this Partner.")

	cmdCreate.Flags().StringSliceVar(&fieldsCreate, "fields", []string{}, "comma separated list of field names")
	cmdCreate.Flags().StringSliceVar(&formatCreate, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdCreate.Flags().BoolVar(&usePagerCreate, "use-pager", usePagerCreate, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdCreate, lib.EffectMutating)
	lib.SetCommandResponse(cmdCreate, "Partner", false)
	Partners.AddCommand(cmdCreate)
	var fieldsUpdate []string
	var formatUpdate []string
	usePagerUpdate := true
	updateAllowBypassing2faPolicies := true
	updateAllowCredentialChanges := true
	updateAllowProvidingGpgKeys := true
	updateAllowUserCreation := true
	updateCcEmailsToResponsibleParty := true
	updateShowPartnerChannelHomePage := true
	paramsPartnerUpdate := files_sdk.PartnerUpdateParams{}
	PartnerUpdatePartnershipRole := ""

	cmdUpdate := &cobra.Command{
		Use:   "update",
		Short: `Update Partner`,
		Long:  `Update Partner`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := partner.Client{Config: config}

			mapParams, convertErr := lib.StructToMap(files_sdk.PartnerUpdateParams{})
			if convertErr != nil {
				return convertErr
			}

			var PartnerUpdatePartnershipRoleErr error
			paramsPartnerUpdate.PartnershipRole, PartnerUpdatePartnershipRoleErr = lib.FetchKey("partnership-role", paramsPartnerUpdate.PartnershipRole.Enum(), PartnerUpdatePartnershipRole)
			if PartnerUpdatePartnershipRole != "" && PartnerUpdatePartnershipRoleErr != nil {
				return PartnerUpdatePartnershipRoleErr
			}

			if cmd.Flags().Changed("id") {
				lib.FlagUpdate(cmd, "id", paramsPartnerUpdate.Id, mapParams)
			}
			if cmd.Flags().Changed("ai-assistant-personality-id") {
				lib.FlagUpdate(cmd, "ai_assistant_personality_id", paramsPartnerUpdate.AiAssistantPersonalityId, mapParams)
			}
			if cmd.Flags().Changed("allowed-ips") {
				lib.FlagUpdate(cmd, "allowed_ips", paramsPartnerUpdate.AllowedIps, mapParams)
			}
			if cmd.Flags().Changed("allow-bypassing-2fa-policies") {
				mapParams["allow_bypassing_2fa_policies"] = updateAllowBypassing2faPolicies
			}
			if cmd.Flags().Changed("allow-credential-changes") {
				mapParams["allow_credential_changes"] = updateAllowCredentialChanges
			}
			if cmd.Flags().Changed("allow-providing-gpg-keys") {
				mapParams["allow_providing_gpg_keys"] = updateAllowProvidingGpgKeys
			}
			if cmd.Flags().Changed("allow-user-creation") {
				mapParams["allow_user_creation"] = updateAllowUserCreation
			}
			if cmd.Flags().Changed("cc-emails-to-responsible-party") {
				mapParams["cc_emails_to_responsible_party"] = updateCcEmailsToResponsibleParty
			}
			if cmd.Flags().Changed("notes") {
				lib.FlagUpdate(cmd, "notes", paramsPartnerUpdate.Notes, mapParams)
			}
			if cmd.Flags().Changed("partner-channel-template-id") {
				lib.FlagUpdate(cmd, "partner_channel_template_id", paramsPartnerUpdate.PartnerChannelTemplateId, mapParams)
			}
			if cmd.Flags().Changed("partner-channel-template-ids") {
				lib.FlagUpdateLen(cmd, "partner_channel_template_ids", paramsPartnerUpdate.PartnerChannelTemplateIds, mapParams)
			}
			if cmd.Flags().Changed("responsible-group-id") {
				lib.FlagUpdate(cmd, "responsible_group_id", paramsPartnerUpdate.ResponsibleGroupId, mapParams)
			}
			if cmd.Flags().Changed("responsible-user-id") {
				lib.FlagUpdate(cmd, "responsible_user_id", paramsPartnerUpdate.ResponsibleUserId, mapParams)
			}
			if cmd.Flags().Changed("show-partner-channel-home-page") {
				mapParams["show_partner_channel_home_page"] = updateShowPartnerChannelHomePage
			}
			if cmd.Flags().Changed("tags") {
				lib.FlagUpdate(cmd, "tags", paramsPartnerUpdate.Tags, mapParams)
			}
			if cmd.Flags().Changed("name") {
				lib.FlagUpdate(cmd, "name", paramsPartnerUpdate.Name, mapParams)
			}
			if cmd.Flags().Changed("partnership-role") {
				lib.FlagUpdate(cmd, "partnership_role", paramsPartnerUpdate.PartnershipRole, mapParams)
			}
			if cmd.Flags().Changed("root-folder") {
				lib.FlagUpdate(cmd, "root_folder", paramsPartnerUpdate.RootFolder, mapParams)
			}

			var partner interface{}
			var err error
			partner, err = client.UpdateWithMap(mapParams, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), partner, err, Profile(cmd).Current().SetResourceFormat(cmd, formatUpdate), fieldsUpdate, usePagerUpdate, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdUpdate.Flags().Int64Var(&paramsPartnerUpdate.Id, "id", 0, "Partner ID.")
	lib.SetFlagAPIRequired(cmdUpdate.Flags(), "id")
	cmdUpdate.Flags().Int64Var(&paramsPartnerUpdate.AiAssistantPersonalityId, "ai-assistant-personality-id", 0, "AI Assistant Personality ID assigned to this Partner, if any. Users in the Partner inherit it unless a direct per-user assignment overrides it.")
	cmdUpdate.Flags().StringVar(&paramsPartnerUpdate.AllowedIps, "allowed-ips", "", "A list of allowed IPs for this Partner. Newline delimited. Partner User IP access is allowed when the IP matches the Partner, User, or Site allowed IP lists.")
	cmdUpdate.Flags().BoolVar(&updateAllowBypassing2faPolicies, "allow-bypassing-2fa-policies", updateAllowBypassing2faPolicies, "Allow Partner Admins to change Two-Factor Authentication requirements for Partner Users.")
	cmdUpdate.Flags().BoolVar(&updateAllowCredentialChanges, "allow-credential-changes", updateAllowCredentialChanges, "Allow Partner Admins to change usernames and email addresses, and change or reset credentials, for users belonging to this Partner.")
	cmdUpdate.Flags().BoolVar(&updateAllowProvidingGpgKeys, "allow-providing-gpg-keys", updateAllowProvidingGpgKeys, "Allow Partner Admins to provide GPG keys.")
	cmdUpdate.Flags().BoolVar(&updateAllowUserCreation, "allow-user-creation", updateAllowUserCreation, "Allow Partner Admins to create users.")
	cmdUpdate.Flags().BoolVar(&updateCcEmailsToResponsibleParty, "cc-emails-to-responsible-party", updateCcEmailsToResponsibleParty, "When `true`, the responsible User or Group receives eligible email copies for Partner Users without their own Responsible Party. Welcome emails trigger a separate onboarding notice. Password recovery links, email verification codes, and signed export links go only to the primary email address.")
	cmdUpdate.Flags().StringVar(&paramsPartnerUpdate.Notes, "notes", "", "Notes about this Partner.")
	cmdUpdate.Flags().Int64Var(&paramsPartnerUpdate.PartnerChannelTemplateId, "partner-channel-template-id", 0, "First assigned Partner Channel Template ID, for compatibility. Use partner_channel_template_ids for all assignments. Writing this field replaces all assignments with this one Template; null removes all assignments. The list takes precedence when both fields are provided.")
	cmdUpdate.Flags().Int64SliceVar(&paramsPartnerUpdate.PartnerChannelTemplateIds, "partner-channel-template-ids", []int64{}, "IDs of Partner Channel Templates assigned to this Partner, in the same Site and Workspace. Providing this replaces all assignments; an empty array removes all assignments. Each Template maintains its own Channel. Unassigned Channels remain in place as manually managed Channels.")
	cmdUpdate.Flags().Int64Var(&paramsPartnerUpdate.ResponsibleGroupId, "responsible-group-id", 0, "ID of the Group responsible for this Partner.")
	cmdUpdate.Flags().Int64Var(&paramsPartnerUpdate.ResponsibleUserId, "responsible-user-id", 0, "ID of the User responsible for this Partner.")
	cmdUpdate.Flags().BoolVar(&updateShowPartnerChannelHomePage, "show-partner-channel-home-page", updateShowPartnerChannelHomePage, "Show Partner users a simplified home page built from this Partner's Channels.")
	cmdUpdate.Flags().StringVar(&paramsPartnerUpdate.Tags, "tags", "", "Comma-separated list of Tags for this Partner. Tags are used for other features, such as UserLifecycleRules, which can target specific tags.  Tags must only contain lowercase letters, numbers, and hyphens.")
	cmdUpdate.Flags().StringVar(&paramsPartnerUpdate.Name, "name", "", "The name of the Partner.")
	cmdUpdate.Flags().StringVar(&PartnerUpdatePartnershipRole, "partnership-role", "", fmt.Sprintf("This site's role for this Partner in Connected Sites relationships. `host` is a Partner this site configured. `guest` is a Partner created by approving another site's connection request; it has no root folder and cannot hold users, permissions, or Partner Channels, or host a connection. `host_and_guest` is a configured Partner that is also the guest side of a connection. Promote a `guest` Partner by setting this to `host_and_guest` together with a `root_folder`. %v", reflect.ValueOf(paramsPartnerUpdate.PartnershipRole.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdUpdate.Flags(), "partnership-role", paramsPartnerUpdate.PartnershipRole.Enum())
	cmdUpdate.Flags().StringVar(&paramsPartnerUpdate.RootFolder, "root-folder", "", "The root folder path for this Partner.")

	cmdUpdate.Flags().StringSliceVar(&fieldsUpdate, "fields", []string{}, "comma separated list of field names")
	cmdUpdate.Flags().StringSliceVar(&formatUpdate, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdUpdate.Flags().BoolVar(&usePagerUpdate, "use-pager", usePagerUpdate, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdUpdate, lib.EffectDestructive)
	lib.SetCommandResponse(cmdUpdate, "Partner", false)
	Partners.AddCommand(cmdUpdate)
	var fieldsDelete []string
	var formatDelete []string
	usePagerDelete := true
	paramsPartnerDelete := files_sdk.PartnerDeleteParams{}

	cmdDelete := &cobra.Command{
		Use:   "delete",
		Short: `Delete Partner`,
		Long:  `Delete Partner`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := partner.Client{Config: config}

			var err error
			err = client.Delete(paramsPartnerDelete, files_sdk.WithContext(ctx))
			if err != nil {
				return lib.CliClientError(Profile(cmd), err, cmd.ErrOrStderr())
			}
			return nil
		},
	}
	cmdDelete.Flags().Int64Var(&paramsPartnerDelete.Id, "id", 0, "Partner ID.")
	lib.SetFlagAPIRequired(cmdDelete.Flags(), "id")

	cmdDelete.Flags().StringSliceVar(&fieldsDelete, "fields", []string{}, "comma separated list of field names")
	cmdDelete.Flags().StringSliceVar(&formatDelete, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdDelete.Flags().BoolVar(&usePagerDelete, "use-pager", usePagerDelete, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdDelete, lib.EffectDestructive)
	lib.SetCommandResponse(cmdDelete, "", false)
	Partners.AddCommand(cmdDelete)
	return Partners
}
