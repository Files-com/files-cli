package cmd

import (
	"fmt"
	"reflect"

	"github.com/Files-com/files-cli/lib"
	"github.com/Files-com/files-cli/lib/clierr"
	files_sdk "github.com/Files-com/files-sdk-go/v3"
	"github.com/Files-com/files-sdk-go/v3/clickwrap"
	"github.com/spf13/cobra"
)

func init() {
	RootCmd.AddCommand(Clickwraps())
}

func Clickwraps() *cobra.Command {
	Clickwraps := &cobra.Command{
		Use:   "clickwraps [command]",
		Short: "A Clickwrap is a legal agreement (such as an NDA or Terms of Use) that your Users and/or Bundle/Inbox participants will need to agree to via a \"Clickwrap\" UI before accessing the site, bundle, or inbox.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return clierr.Errorf(clierr.ErrorCodeUsage, "invalid command clickwraps\n\t%v", args[0])
		},
	}
	var fieldsList []string
	var formatList []string
	usePagerList := true
	filterbyList := make(map[string]string)
	paramsClickwrapList := files_sdk.ClickwrapListParams{}
	var MaxPagesList int64
	var jsonEnvelopeList bool
	var listSortByArgs string

	cmdList := &cobra.Command{
		Use:     "list",
		Short:   "List Clickwraps",
		Long:    `List Clickwraps`,
		Args:    cobra.NoArgs,
		Aliases: []string{"ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			params := paramsClickwrapList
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

			client := clickwrap.Client{Config: config}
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
	cmdList.Flags().StringVar(&listSortByArgs, "sort-by", "", "Sort clickwraps by field in ascending or descending order.")
	lib.SetFlagDisplayType(cmdList.Flags(), "sort-by", "field=asc|desc")

	cmdList.Flags().StringVar(&paramsClickwrapList.Cursor, "cursor", "", "Used for pagination.  When a list request has more records available, cursors are provided in the response headers `X-Files-Cursor-Next` and `X-Files-Cursor-Prev`.  Send one of those cursor value here to resume an existing list from the next available record.  Note: many of our SDKs have iterator methods that will automatically handle cursor-based pagination.")
	cmdList.Flags().Int64Var(&paramsClickwrapList.PerPage, "per-page", 0, "Number of records to show per page.  (Max: 10000, 1,000 or less is recommended).")

	cmdList.Flags().Int64VarP(&MaxPagesList, "max-pages", "m", 0, "When per-page is set max-pages limits the total number of pages requested")
	cmdList.Flags().StringSliceVar(&fieldsList, "fields", []string{}, "comma separated list of field names to include in response")
	cmdList.Flags().StringSliceVar(&formatList, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdList.Flags().BoolVar(&usePagerList, "use-pager", usePagerList, "Use $PAGER (.ie less, more, etc)")
	cmdList.Flags().BoolVar(&jsonEnvelopeList, "json-envelope", false, lib.JSONEnvelopeHelpText)
	lib.SetCommandEffect(cmdList, lib.EffectReadOnly)
	lib.SetCommandResponse(cmdList, "Clickwrap", true)
	Clickwraps.AddCommand(cmdList)
	var fieldsFind []string
	var formatFind []string
	usePagerFind := true
	paramsClickwrapFind := files_sdk.ClickwrapFindParams{}

	cmdFind := &cobra.Command{
		Use:   "find",
		Short: `Show Clickwrap`,
		Long:  `Show Clickwrap`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := clickwrap.Client{Config: config}

			var clickwrap interface{}
			var err error
			clickwrap, err = client.Find(paramsClickwrapFind, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), clickwrap, err, Profile(cmd).Current().SetResourceFormat(cmd, formatFind), fieldsFind, usePagerFind, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdFind.Flags().Int64Var(&paramsClickwrapFind.Id, "id", 0, "Clickwrap ID.")
	lib.SetFlagAPIRequired(cmdFind.Flags(), "id")

	cmdFind.Flags().StringSliceVar(&fieldsFind, "fields", []string{}, "comma separated list of field names")
	cmdFind.Flags().StringSliceVar(&formatFind, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdFind.Flags().BoolVar(&usePagerFind, "use-pager", usePagerFind, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdFind, lib.EffectReadOnly)
	lib.SetCommandResponse(cmdFind, "Clickwrap", false)
	Clickwraps.AddCommand(cmdFind)
	var fieldsCreate []string
	var formatCreate []string
	usePagerCreate := true
	paramsClickwrapCreate := files_sdk.ClickwrapCreateParams{}
	ClickwrapCreateUseWithBundles := ""
	ClickwrapCreateUseWithInboxes := ""
	ClickwrapCreateUseWithUsers := ""

	cmdCreate := &cobra.Command{
		Use:   "create",
		Short: `Create Clickwrap`,
		Long:  `Create Clickwrap`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := clickwrap.Client{Config: config}

			var ClickwrapCreateUseWithBundlesErr error
			paramsClickwrapCreate.UseWithBundles, ClickwrapCreateUseWithBundlesErr = lib.FetchKey("use-with-bundles", paramsClickwrapCreate.UseWithBundles.Enum(), ClickwrapCreateUseWithBundles)
			if ClickwrapCreateUseWithBundles != "" && ClickwrapCreateUseWithBundlesErr != nil {
				return ClickwrapCreateUseWithBundlesErr
			}
			var ClickwrapCreateUseWithInboxesErr error
			paramsClickwrapCreate.UseWithInboxes, ClickwrapCreateUseWithInboxesErr = lib.FetchKey("use-with-inboxes", paramsClickwrapCreate.UseWithInboxes.Enum(), ClickwrapCreateUseWithInboxes)
			if ClickwrapCreateUseWithInboxes != "" && ClickwrapCreateUseWithInboxesErr != nil {
				return ClickwrapCreateUseWithInboxesErr
			}
			var ClickwrapCreateUseWithUsersErr error
			paramsClickwrapCreate.UseWithUsers, ClickwrapCreateUseWithUsersErr = lib.FetchKey("use-with-users", paramsClickwrapCreate.UseWithUsers.Enum(), ClickwrapCreateUseWithUsers)
			if ClickwrapCreateUseWithUsers != "" && ClickwrapCreateUseWithUsersErr != nil {
				return ClickwrapCreateUseWithUsersErr
			}

			var clickwrap interface{}
			var err error
			clickwrap, err = client.Create(paramsClickwrapCreate, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), clickwrap, err, Profile(cmd).Current().SetResourceFormat(cmd, formatCreate), fieldsCreate, usePagerCreate, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdCreate.Flags().StringVar(&paramsClickwrapCreate.Name, "name", "", "Name of the Clickwrap agreement (used when selecting from multiple Clickwrap agreements.)")
	cmdCreate.Flags().StringVar(&paramsClickwrapCreate.Body, "body", "", "Body text of Clickwrap (supports Markdown formatting). Cannot be changed while the Clickwrap is in use. Create a new Clickwrap for revised terms.")
	cmdCreate.Flags().StringVar(&ClickwrapCreateUseWithBundles, "use-with-bundles", "", fmt.Sprintf("Use this Clickwrap for Bundles? %v", reflect.ValueOf(paramsClickwrapCreate.UseWithBundles.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdCreate.Flags(), "use-with-bundles", paramsClickwrapCreate.UseWithBundles.Enum())
	cmdCreate.Flags().StringVar(&ClickwrapCreateUseWithInboxes, "use-with-inboxes", "", fmt.Sprintf("Use this Clickwrap for Inboxes? %v", reflect.ValueOf(paramsClickwrapCreate.UseWithInboxes.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdCreate.Flags(), "use-with-inboxes", paramsClickwrapCreate.UseWithInboxes.Enum())
	cmdCreate.Flags().StringVar(&ClickwrapCreateUseWithUsers, "use-with-users", "", fmt.Sprintf("Use this Clickwrap for Users?  Values: `none`, `require` (new user signup via email invitation only), `require_all_users_once` (show to all users at their next web login; once accepted, not shown again), `require_all_users_always` (show to all users on every web login). %v", reflect.ValueOf(paramsClickwrapCreate.UseWithUsers.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdCreate.Flags(), "use-with-users", paramsClickwrapCreate.UseWithUsers.Enum())

	cmdCreate.Flags().StringSliceVar(&fieldsCreate, "fields", []string{}, "comma separated list of field names")
	cmdCreate.Flags().StringSliceVar(&formatCreate, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdCreate.Flags().BoolVar(&usePagerCreate, "use-pager", usePagerCreate, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdCreate, lib.EffectMutating)
	lib.SetCommandResponse(cmdCreate, "Clickwrap", false)
	Clickwraps.AddCommand(cmdCreate)
	var fieldsUpdate []string
	var formatUpdate []string
	usePagerUpdate := true
	paramsClickwrapUpdate := files_sdk.ClickwrapUpdateParams{}
	ClickwrapUpdateUseWithBundles := ""
	ClickwrapUpdateUseWithInboxes := ""
	ClickwrapUpdateUseWithUsers := ""

	cmdUpdate := &cobra.Command{
		Use:   "update",
		Short: `Update Clickwrap`,
		Long:  `Update Clickwrap`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := clickwrap.Client{Config: config}

			mapParams, convertErr := lib.StructToMap(files_sdk.ClickwrapUpdateParams{})
			if convertErr != nil {
				return convertErr
			}

			var ClickwrapUpdateUseWithBundlesErr error
			paramsClickwrapUpdate.UseWithBundles, ClickwrapUpdateUseWithBundlesErr = lib.FetchKey("use-with-bundles", paramsClickwrapUpdate.UseWithBundles.Enum(), ClickwrapUpdateUseWithBundles)
			if ClickwrapUpdateUseWithBundles != "" && ClickwrapUpdateUseWithBundlesErr != nil {
				return ClickwrapUpdateUseWithBundlesErr
			}
			var ClickwrapUpdateUseWithInboxesErr error
			paramsClickwrapUpdate.UseWithInboxes, ClickwrapUpdateUseWithInboxesErr = lib.FetchKey("use-with-inboxes", paramsClickwrapUpdate.UseWithInboxes.Enum(), ClickwrapUpdateUseWithInboxes)
			if ClickwrapUpdateUseWithInboxes != "" && ClickwrapUpdateUseWithInboxesErr != nil {
				return ClickwrapUpdateUseWithInboxesErr
			}
			var ClickwrapUpdateUseWithUsersErr error
			paramsClickwrapUpdate.UseWithUsers, ClickwrapUpdateUseWithUsersErr = lib.FetchKey("use-with-users", paramsClickwrapUpdate.UseWithUsers.Enum(), ClickwrapUpdateUseWithUsers)
			if ClickwrapUpdateUseWithUsers != "" && ClickwrapUpdateUseWithUsersErr != nil {
				return ClickwrapUpdateUseWithUsersErr
			}

			if cmd.Flags().Changed("id") {
				lib.FlagUpdate(cmd, "id", paramsClickwrapUpdate.Id, mapParams)
			}
			if cmd.Flags().Changed("name") {
				lib.FlagUpdate(cmd, "name", paramsClickwrapUpdate.Name, mapParams)
			}
			if cmd.Flags().Changed("body") {
				lib.FlagUpdate(cmd, "body", paramsClickwrapUpdate.Body, mapParams)
			}
			if cmd.Flags().Changed("use-with-bundles") {
				lib.FlagUpdate(cmd, "use_with_bundles", paramsClickwrapUpdate.UseWithBundles, mapParams)
			}
			if cmd.Flags().Changed("use-with-inboxes") {
				lib.FlagUpdate(cmd, "use_with_inboxes", paramsClickwrapUpdate.UseWithInboxes, mapParams)
			}
			if cmd.Flags().Changed("use-with-users") {
				lib.FlagUpdate(cmd, "use_with_users", paramsClickwrapUpdate.UseWithUsers, mapParams)
			}

			var clickwrap interface{}
			var err error
			clickwrap, err = client.UpdateWithMap(mapParams, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), clickwrap, err, Profile(cmd).Current().SetResourceFormat(cmd, formatUpdate), fieldsUpdate, usePagerUpdate, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdUpdate.Flags().Int64Var(&paramsClickwrapUpdate.Id, "id", 0, "Clickwrap ID.")
	lib.SetFlagAPIRequired(cmdUpdate.Flags(), "id")
	cmdUpdate.Flags().StringVar(&paramsClickwrapUpdate.Name, "name", "", "Name of the Clickwrap agreement (used when selecting from multiple Clickwrap agreements.)")
	cmdUpdate.Flags().StringVar(&paramsClickwrapUpdate.Body, "body", "", "Body text of Clickwrap (supports Markdown formatting). Cannot be changed while the Clickwrap is in use. Create a new Clickwrap for revised terms.")
	cmdUpdate.Flags().StringVar(&ClickwrapUpdateUseWithBundles, "use-with-bundles", "", fmt.Sprintf("Use this Clickwrap for Bundles? %v", reflect.ValueOf(paramsClickwrapUpdate.UseWithBundles.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdUpdate.Flags(), "use-with-bundles", paramsClickwrapUpdate.UseWithBundles.Enum())
	cmdUpdate.Flags().StringVar(&ClickwrapUpdateUseWithInboxes, "use-with-inboxes", "", fmt.Sprintf("Use this Clickwrap for Inboxes? %v", reflect.ValueOf(paramsClickwrapUpdate.UseWithInboxes.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdUpdate.Flags(), "use-with-inboxes", paramsClickwrapUpdate.UseWithInboxes.Enum())
	cmdUpdate.Flags().StringVar(&ClickwrapUpdateUseWithUsers, "use-with-users", "", fmt.Sprintf("Use this Clickwrap for Users?  Values: `none`, `require` (new user signup via email invitation only), `require_all_users_once` (show to all users at their next web login; once accepted, not shown again), `require_all_users_always` (show to all users on every web login). %v", reflect.ValueOf(paramsClickwrapUpdate.UseWithUsers.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdUpdate.Flags(), "use-with-users", paramsClickwrapUpdate.UseWithUsers.Enum())

	cmdUpdate.Flags().StringSliceVar(&fieldsUpdate, "fields", []string{}, "comma separated list of field names")
	cmdUpdate.Flags().StringSliceVar(&formatUpdate, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdUpdate.Flags().BoolVar(&usePagerUpdate, "use-pager", usePagerUpdate, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdUpdate, lib.EffectDestructive)
	lib.SetCommandResponse(cmdUpdate, "Clickwrap", false)
	Clickwraps.AddCommand(cmdUpdate)
	var fieldsDelete []string
	var formatDelete []string
	usePagerDelete := true
	paramsClickwrapDelete := files_sdk.ClickwrapDeleteParams{}

	cmdDelete := &cobra.Command{
		Use:   "delete",
		Short: `Delete Clickwrap`,
		Long:  `Delete Clickwrap`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := clickwrap.Client{Config: config}

			var err error
			err = client.Delete(paramsClickwrapDelete, files_sdk.WithContext(ctx))
			if err != nil {
				return lib.CliClientError(Profile(cmd), err, cmd.ErrOrStderr())
			}
			return nil
		},
	}
	cmdDelete.Flags().Int64Var(&paramsClickwrapDelete.Id, "id", 0, "Clickwrap ID.")
	lib.SetFlagAPIRequired(cmdDelete.Flags(), "id")

	cmdDelete.Flags().StringSliceVar(&fieldsDelete, "fields", []string{}, "comma separated list of field names")
	cmdDelete.Flags().StringSliceVar(&formatDelete, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdDelete.Flags().BoolVar(&usePagerDelete, "use-pager", usePagerDelete, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdDelete, lib.EffectDestructive)
	lib.SetCommandResponse(cmdDelete, "", false)
	Clickwraps.AddCommand(cmdDelete)
	return Clickwraps
}
