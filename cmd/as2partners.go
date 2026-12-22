package cmd

import (
	"fmt"
	"reflect"

	"github.com/Files-com/files-cli/lib"
	"github.com/Files-com/files-cli/lib/clierr"
	files_sdk "github.com/Files-com/files-sdk-go/v3"
	as2_partner "github.com/Files-com/files-sdk-go/v3/as2partner"
	flib "github.com/Files-com/files-sdk-go/v3/lib"
	"github.com/spf13/cobra"
)

func init() {
	RootCmd.AddCommand(As2Partners())
}

func As2Partners() *cobra.Command {
	As2Partners := &cobra.Command{
		Use:   "as2-partners [command]",
		Short: "An AS2Partner is a counterparty of the Files.com site's AS2 connectivity.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return clierr.Errorf(clierr.ErrorCodeUsage, "invalid command as2-partners\n\t%v", args[0])
		},
	}
	var fieldsList []string
	var formatList []string
	usePagerList := true
	filterbyList := make(map[string]string)
	paramsAs2PartnerList := files_sdk.As2PartnerListParams{}
	var MaxPagesList int64
	var jsonEnvelopeList bool
	var listSortByArgs string
	var listFilterArgs []string

	cmdList := &cobra.Command{
		Use:     "list",
		Short:   "List AS2 Partners",
		Long:    `List AS2 Partners`,
		Args:    cobra.NoArgs,
		Aliases: []string{"ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			params := paramsAs2PartnerList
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

			client := as2_partner.Client{Config: config}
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
	cmdList.Flags().StringVar(&listSortByArgs, "sort-by", "", "Sort as2 partners by field in ascending or descending order.")
	lib.SetFlagDisplayType(cmdList.Flags(), "sort-by", "field=asc|desc")
	cmdList.Flags().StringArrayVar(&listFilterArgs, "filter", []string{}, "Find as2 partners where field exactly matches value.")
	lib.SetFlagDisplayType(cmdList.Flags(), "filter", "field=value")

	cmdList.Flags().StringVar(&paramsAs2PartnerList.Cursor, "cursor", "", "Used for pagination.  When a list request has more records available, cursors are provided in the response headers `X-Files-Cursor-Next` and `X-Files-Cursor-Prev`.  Send one of those cursor value here to resume an existing list from the next available record.  Note: many of our SDKs have iterator methods that will automatically handle cursor-based pagination.")
	cmdList.Flags().Int64Var(&paramsAs2PartnerList.PerPage, "per-page", 0, "Number of records to show per page.  (Max: 10000, 1,000 or less is recommended).")

	cmdList.Flags().Int64VarP(&MaxPagesList, "max-pages", "m", 0, "When per-page is set max-pages limits the total number of pages requested")
	cmdList.Flags().StringSliceVar(&fieldsList, "fields", []string{}, "comma separated list of field names to include in response")
	cmdList.Flags().StringSliceVar(&formatList, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdList.Flags().BoolVar(&usePagerList, "use-pager", usePagerList, "Use $PAGER (.ie less, more, etc)")
	cmdList.Flags().BoolVar(&jsonEnvelopeList, "json-envelope", false, lib.JSONEnvelopeHelpText)
	lib.SetCommandEffect(cmdList, lib.EffectReadOnly)
	lib.SetCommandResponse(cmdList, "As2Partner", true)
	As2Partners.AddCommand(cmdList)
	var fieldsFind []string
	var formatFind []string
	usePagerFind := true
	paramsAs2PartnerFind := files_sdk.As2PartnerFindParams{}

	cmdFind := &cobra.Command{
		Use:   "find",
		Short: `Show AS2 Partner`,
		Long:  `Show AS2 Partner`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := as2_partner.Client{Config: config}

			var as2Partner interface{}
			var err error
			as2Partner, err = client.Find(paramsAs2PartnerFind, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), as2Partner, err, Profile(cmd).Current().SetResourceFormat(cmd, formatFind), fieldsFind, usePagerFind, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdFind.Flags().Int64Var(&paramsAs2PartnerFind.Id, "id", 0, "As2 Partner ID.")
	lib.SetFlagAPIRequired(cmdFind.Flags(), "id")

	cmdFind.Flags().StringSliceVar(&fieldsFind, "fields", []string{}, "comma separated list of field names")
	cmdFind.Flags().StringSliceVar(&formatFind, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdFind.Flags().BoolVar(&usePagerFind, "use-pager", usePagerFind, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdFind, lib.EffectReadOnly)
	lib.SetCommandResponse(cmdFind, "As2Partner", false)
	As2Partners.AddCommand(cmdFind)
	var fieldsCreate []string
	var formatCreate []string
	usePagerCreate := true
	createEnableDedicatedIps := true
	paramsAs2PartnerCreate := files_sdk.As2PartnerCreateParams{}
	As2PartnerCreateMdnValidationLevel := ""
	As2PartnerCreateSignatureValidationLevel := ""
	As2PartnerCreateServerCertificate := ""

	createAdditionalHttpHeadersJSON := ""

	cmdCreate := &cobra.Command{
		Use:   "create",
		Short: `Create AS2 Partner`,
		Long:  `Create AS2 Partner`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := as2_partner.Client{Config: config}

			var As2PartnerCreateMdnValidationLevelErr error
			paramsAs2PartnerCreate.MdnValidationLevel, As2PartnerCreateMdnValidationLevelErr = lib.FetchKey("mdn-validation-level", paramsAs2PartnerCreate.MdnValidationLevel.Enum(), As2PartnerCreateMdnValidationLevel)
			if As2PartnerCreateMdnValidationLevel != "" && As2PartnerCreateMdnValidationLevelErr != nil {
				return As2PartnerCreateMdnValidationLevelErr
			}
			var As2PartnerCreateSignatureValidationLevelErr error
			paramsAs2PartnerCreate.SignatureValidationLevel, As2PartnerCreateSignatureValidationLevelErr = lib.FetchKey("signature-validation-level", paramsAs2PartnerCreate.SignatureValidationLevel.Enum(), As2PartnerCreateSignatureValidationLevel)
			if As2PartnerCreateSignatureValidationLevel != "" && As2PartnerCreateSignatureValidationLevelErr != nil {
				return As2PartnerCreateSignatureValidationLevelErr
			}
			var As2PartnerCreateServerCertificateErr error
			paramsAs2PartnerCreate.ServerCertificate, As2PartnerCreateServerCertificateErr = lib.FetchKey("server-certificate", paramsAs2PartnerCreate.ServerCertificate.Enum(), As2PartnerCreateServerCertificate)
			if As2PartnerCreateServerCertificate != "" && As2PartnerCreateServerCertificateErr != nil {
				return As2PartnerCreateServerCertificateErr
			}

			if cmd.Flags().Changed("enable-dedicated-ips") {
				paramsAs2PartnerCreate.EnableDedicatedIps = flib.Bool(createEnableDedicatedIps)
			}
			if cmd.Flags().Changed("additional-http-headers") {
				parsedCreateAdditionalHttpHeaders, parseCreateAdditionalHttpHeadersErr := lib.ParseJSONObjectFlag("additional-http-headers", createAdditionalHttpHeadersJSON)
				if parseCreateAdditionalHttpHeadersErr != nil {
					return parseCreateAdditionalHttpHeadersErr
				}
				paramsAs2PartnerCreate.AdditionalHttpHeaders = parsedCreateAdditionalHttpHeaders
			}

			var as2Partner interface{}
			var err error
			as2Partner, err = client.Create(paramsAs2PartnerCreate, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), as2Partner, err, Profile(cmd).Current().SetResourceFormat(cmd, formatCreate), fieldsCreate, usePagerCreate, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdCreate.Flags().BoolVar(&createEnableDedicatedIps, "enable-dedicated-ips", createEnableDedicatedIps, "If `true`, we will use your site's dedicated IPs for all outbound connections to this AS2 Partner.")
	cmdCreate.Flags().StringVar(&paramsAs2PartnerCreate.HttpAuthUsername, "http-auth-username", "", "Username to send to server for HTTP Authentication.")
	cmdCreate.Flags().StringVar(&paramsAs2PartnerCreate.HttpAuthPassword, "http-auth-password", "", "Password to send to server for HTTP Authentication.")
	cmdCreate.Flags().StringVar(&As2PartnerCreateMdnValidationLevel, "mdn-validation-level", "", fmt.Sprintf("How should Files.com evaluate message transfer success based on a partner's MDN response?  This setting does not affect MDN storage; all MDNs received from a partner are always stored. `none`: MDN is stored for informational purposes only, a successful HTTPS transfer is a successful AS2 transfer. `weak`: Inspect the MDN for MIC and Disposition only. `normal`: `weak` plus validate MDN signature matches body, `strict`: `normal` but do not allow signatures from self-signed or incorrectly purposed certificates. `auto`: Automatically set the correct value for this setting based on next mdn received. %v", reflect.ValueOf(paramsAs2PartnerCreate.MdnValidationLevel.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdCreate.Flags(), "mdn-validation-level", paramsAs2PartnerCreate.MdnValidationLevel.Enum())
	cmdCreate.Flags().StringVar(&As2PartnerCreateSignatureValidationLevel, "signature-validation-level", "", fmt.Sprintf("Should Files.com require signatures on incoming AS2 messages?  `normal`: require that incoming messages are signed with a valid matching signature. `none`: Unsigned incoming messages are allowed. `auto`: A one-time starting state. The next message received is always accepted and switches this to `normal` if it carries a valid signature, or `none` if it does not. %v", reflect.ValueOf(paramsAs2PartnerCreate.SignatureValidationLevel.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdCreate.Flags(), "signature-validation-level", paramsAs2PartnerCreate.SignatureValidationLevel.Enum())
	cmdCreate.Flags().StringVar(&As2PartnerCreateServerCertificate, "server-certificate", "", fmt.Sprintf("Should we require that the remote HTTP server have a valid SSL Certificate for HTTPS? (This only applies to Outgoing AS2 message from Files.com to a Partner.) %v", reflect.ValueOf(paramsAs2PartnerCreate.ServerCertificate.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdCreate.Flags(), "server-certificate", paramsAs2PartnerCreate.ServerCertificate.Enum())
	cmdCreate.Flags().StringVar(&paramsAs2PartnerCreate.DefaultMimeType, "default-mime-type", "", "Default mime type of the file attached to the encrypted message")
	cmdCreate.Flags().StringVar(&createAdditionalHttpHeadersJSON, "additional-http-headers", "", "Additional HTTP Headers for outgoing message sent to this partner. Provide as a JSON object.")
	lib.SetFlagDisplayType(cmdCreate.Flags(), "additional-http-headers", "json")
	cmdCreate.Flags().Int64Var(&paramsAs2PartnerCreate.As2StationId, "as2-station-id", 0, "ID of the AS2 Station associated with this partner.")
	lib.SetFlagAPIRequired(cmdCreate.Flags(), "as2-station-id")
	cmdCreate.Flags().StringVar(&paramsAs2PartnerCreate.Name, "name", "", "The partner's formal AS2 name.")
	lib.SetFlagAPIRequired(cmdCreate.Flags(), "name")
	cmdCreate.Flags().StringVar(&paramsAs2PartnerCreate.Uri, "uri", "", "Public URI where we will send the AS2 messages (via HTTP/HTTPS). Changing this clears the saved HTTP Authentication password unless http_auth_password is provided with the change.")
	lib.SetFlagAPIRequired(cmdCreate.Flags(), "uri")
	cmdCreate.Flags().StringVar(&paramsAs2PartnerCreate.PublicCertificate, "public-certificate", "", "Public certificate for AS2 Partner.  Note: This is the certificate for AS2 message security, not a certificate used for HTTPS authentication.")
	cmdCreate.Flags().StringVar(&paramsAs2PartnerCreate.Pkcs12, "pkcs12", "", "Base64-encoded PKCS#12 (.pfx or .p12) file containing the partner's public certificate. Provide this instead of public_certificate. Any private key in the file is discarded. A public-only file must contain exactly one certificate.")
	cmdCreate.Flags().StringVar(&paramsAs2PartnerCreate.Pkcs12Password, "pkcs12-password", "", "Password for pkcs12. The file and password are used only for import; the extracted public certificate is stored as PEM.")

	cmdCreate.Flags().StringSliceVar(&fieldsCreate, "fields", []string{}, "comma separated list of field names")
	cmdCreate.Flags().StringSliceVar(&formatCreate, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdCreate.Flags().BoolVar(&usePagerCreate, "use-pager", usePagerCreate, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdCreate, lib.EffectMutating)
	lib.SetCommandResponse(cmdCreate, "As2Partner", false)
	As2Partners.AddCommand(cmdCreate)
	var fieldsUpdate []string
	var formatUpdate []string
	usePagerUpdate := true
	updateEnableDedicatedIps := true
	paramsAs2PartnerUpdate := files_sdk.As2PartnerUpdateParams{}
	As2PartnerUpdateMdnValidationLevel := ""
	As2PartnerUpdateSignatureValidationLevel := ""
	As2PartnerUpdateServerCertificate := ""

	updateAdditionalHttpHeadersJSON := ""

	cmdUpdate := &cobra.Command{
		Use:   "update",
		Short: `Update AS2 Partner`,
		Long:  `Update AS2 Partner`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := as2_partner.Client{Config: config}

			mapParams, convertErr := lib.StructToMap(files_sdk.As2PartnerUpdateParams{})
			if convertErr != nil {
				return convertErr
			}

			var As2PartnerUpdateMdnValidationLevelErr error
			paramsAs2PartnerUpdate.MdnValidationLevel, As2PartnerUpdateMdnValidationLevelErr = lib.FetchKey("mdn-validation-level", paramsAs2PartnerUpdate.MdnValidationLevel.Enum(), As2PartnerUpdateMdnValidationLevel)
			if As2PartnerUpdateMdnValidationLevel != "" && As2PartnerUpdateMdnValidationLevelErr != nil {
				return As2PartnerUpdateMdnValidationLevelErr
			}
			var As2PartnerUpdateSignatureValidationLevelErr error
			paramsAs2PartnerUpdate.SignatureValidationLevel, As2PartnerUpdateSignatureValidationLevelErr = lib.FetchKey("signature-validation-level", paramsAs2PartnerUpdate.SignatureValidationLevel.Enum(), As2PartnerUpdateSignatureValidationLevel)
			if As2PartnerUpdateSignatureValidationLevel != "" && As2PartnerUpdateSignatureValidationLevelErr != nil {
				return As2PartnerUpdateSignatureValidationLevelErr
			}
			var As2PartnerUpdateServerCertificateErr error
			paramsAs2PartnerUpdate.ServerCertificate, As2PartnerUpdateServerCertificateErr = lib.FetchKey("server-certificate", paramsAs2PartnerUpdate.ServerCertificate.Enum(), As2PartnerUpdateServerCertificate)
			if As2PartnerUpdateServerCertificate != "" && As2PartnerUpdateServerCertificateErr != nil {
				return As2PartnerUpdateServerCertificateErr
			}

			if cmd.Flags().Changed("id") {
				lib.FlagUpdate(cmd, "id", paramsAs2PartnerUpdate.Id, mapParams)
			}
			if cmd.Flags().Changed("enable-dedicated-ips") {
				mapParams["enable_dedicated_ips"] = updateEnableDedicatedIps
			}
			if cmd.Flags().Changed("http-auth-username") {
				lib.FlagUpdate(cmd, "http_auth_username", paramsAs2PartnerUpdate.HttpAuthUsername, mapParams)
			}
			if cmd.Flags().Changed("http-auth-password") {
				lib.FlagUpdate(cmd, "http_auth_password", paramsAs2PartnerUpdate.HttpAuthPassword, mapParams)
			}
			if cmd.Flags().Changed("mdn-validation-level") {
				lib.FlagUpdate(cmd, "mdn_validation_level", paramsAs2PartnerUpdate.MdnValidationLevel, mapParams)
			}
			if cmd.Flags().Changed("signature-validation-level") {
				lib.FlagUpdate(cmd, "signature_validation_level", paramsAs2PartnerUpdate.SignatureValidationLevel, mapParams)
			}
			if cmd.Flags().Changed("server-certificate") {
				lib.FlagUpdate(cmd, "server_certificate", paramsAs2PartnerUpdate.ServerCertificate, mapParams)
			}
			if cmd.Flags().Changed("default-mime-type") {
				lib.FlagUpdate(cmd, "default_mime_type", paramsAs2PartnerUpdate.DefaultMimeType, mapParams)
			}
			if cmd.Flags().Changed("additional-http-headers") {
				parsedUpdateAdditionalHttpHeaders, parseUpdateAdditionalHttpHeadersErr := lib.ParseJSONObjectFlag("additional-http-headers", updateAdditionalHttpHeadersJSON)
				if parseUpdateAdditionalHttpHeadersErr != nil {
					return parseUpdateAdditionalHttpHeadersErr
				}
				mapParams["additional_http_headers"] = parsedUpdateAdditionalHttpHeaders
			}
			if cmd.Flags().Changed("name") {
				lib.FlagUpdate(cmd, "name", paramsAs2PartnerUpdate.Name, mapParams)
			}
			if cmd.Flags().Changed("uri") {
				lib.FlagUpdate(cmd, "uri", paramsAs2PartnerUpdate.Uri, mapParams)
			}
			if cmd.Flags().Changed("public-certificate") {
				lib.FlagUpdate(cmd, "public_certificate", paramsAs2PartnerUpdate.PublicCertificate, mapParams)
			}
			if cmd.Flags().Changed("pkcs12") {
				lib.FlagUpdate(cmd, "pkcs12", paramsAs2PartnerUpdate.Pkcs12, mapParams)
			}
			if cmd.Flags().Changed("pkcs12-password") {
				lib.FlagUpdate(cmd, "pkcs12_password", paramsAs2PartnerUpdate.Pkcs12Password, mapParams)
			}

			var as2Partner interface{}
			var err error
			as2Partner, err = client.UpdateWithMap(mapParams, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), as2Partner, err, Profile(cmd).Current().SetResourceFormat(cmd, formatUpdate), fieldsUpdate, usePagerUpdate, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdUpdate.Flags().Int64Var(&paramsAs2PartnerUpdate.Id, "id", 0, "As2 Partner ID.")
	lib.SetFlagAPIRequired(cmdUpdate.Flags(), "id")
	cmdUpdate.Flags().BoolVar(&updateEnableDedicatedIps, "enable-dedicated-ips", updateEnableDedicatedIps, "If `true`, we will use your site's dedicated IPs for all outbound connections to this AS2 Partner.")
	cmdUpdate.Flags().StringVar(&paramsAs2PartnerUpdate.HttpAuthUsername, "http-auth-username", "", "Username to send to server for HTTP Authentication.")
	cmdUpdate.Flags().StringVar(&paramsAs2PartnerUpdate.HttpAuthPassword, "http-auth-password", "", "Password to send to server for HTTP Authentication.")
	cmdUpdate.Flags().StringVar(&As2PartnerUpdateMdnValidationLevel, "mdn-validation-level", "", fmt.Sprintf("How should Files.com evaluate message transfer success based on a partner's MDN response?  This setting does not affect MDN storage; all MDNs received from a partner are always stored. `none`: MDN is stored for informational purposes only, a successful HTTPS transfer is a successful AS2 transfer. `weak`: Inspect the MDN for MIC and Disposition only. `normal`: `weak` plus validate MDN signature matches body, `strict`: `normal` but do not allow signatures from self-signed or incorrectly purposed certificates. `auto`: Automatically set the correct value for this setting based on next mdn received. %v", reflect.ValueOf(paramsAs2PartnerUpdate.MdnValidationLevel.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdUpdate.Flags(), "mdn-validation-level", paramsAs2PartnerUpdate.MdnValidationLevel.Enum())
	cmdUpdate.Flags().StringVar(&As2PartnerUpdateSignatureValidationLevel, "signature-validation-level", "", fmt.Sprintf("Should Files.com require signatures on incoming AS2 messages?  `normal`: require that incoming messages are signed with a valid matching signature. `none`: Unsigned incoming messages are allowed. `auto`: A one-time starting state. The next message received is always accepted and switches this to `normal` if it carries a valid signature, or `none` if it does not. %v", reflect.ValueOf(paramsAs2PartnerUpdate.SignatureValidationLevel.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdUpdate.Flags(), "signature-validation-level", paramsAs2PartnerUpdate.SignatureValidationLevel.Enum())
	cmdUpdate.Flags().StringVar(&As2PartnerUpdateServerCertificate, "server-certificate", "", fmt.Sprintf("Should we require that the remote HTTP server have a valid SSL Certificate for HTTPS? (This only applies to Outgoing AS2 message from Files.com to a Partner.) %v", reflect.ValueOf(paramsAs2PartnerUpdate.ServerCertificate.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdUpdate.Flags(), "server-certificate", paramsAs2PartnerUpdate.ServerCertificate.Enum())
	cmdUpdate.Flags().StringVar(&paramsAs2PartnerUpdate.DefaultMimeType, "default-mime-type", "", "Default mime type of the file attached to the encrypted message")
	cmdUpdate.Flags().StringVar(&updateAdditionalHttpHeadersJSON, "additional-http-headers", "", "Additional HTTP Headers for outgoing message sent to this partner. Provide as a JSON object.")
	lib.SetFlagDisplayType(cmdUpdate.Flags(), "additional-http-headers", "json")
	cmdUpdate.Flags().StringVar(&paramsAs2PartnerUpdate.Name, "name", "", "The partner's formal AS2 name.")
	cmdUpdate.Flags().StringVar(&paramsAs2PartnerUpdate.Uri, "uri", "", "Public URI where we will send the AS2 messages (via HTTP/HTTPS). Changing this clears the saved HTTP Authentication password unless http_auth_password is provided with the change.")
	cmdUpdate.Flags().StringVar(&paramsAs2PartnerUpdate.PublicCertificate, "public-certificate", "", "Public certificate for AS2 Partner.  Note: This is the certificate for AS2 message security, not a certificate used for HTTPS authentication.")
	cmdUpdate.Flags().StringVar(&paramsAs2PartnerUpdate.Pkcs12, "pkcs12", "", "Base64-encoded PKCS#12 (.pfx or .p12) file containing the partner's public certificate. Provide this instead of public_certificate. Any private key in the file is discarded. A public-only file must contain exactly one certificate.")
	cmdUpdate.Flags().StringVar(&paramsAs2PartnerUpdate.Pkcs12Password, "pkcs12-password", "", "Password for pkcs12. The file and password are used only for import; the extracted public certificate is stored as PEM.")

	cmdUpdate.Flags().StringSliceVar(&fieldsUpdate, "fields", []string{}, "comma separated list of field names")
	cmdUpdate.Flags().StringSliceVar(&formatUpdate, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdUpdate.Flags().BoolVar(&usePagerUpdate, "use-pager", usePagerUpdate, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdUpdate, lib.EffectDestructive)
	lib.SetCommandResponse(cmdUpdate, "As2Partner", false)
	As2Partners.AddCommand(cmdUpdate)
	var fieldsDelete []string
	var formatDelete []string
	usePagerDelete := true
	paramsAs2PartnerDelete := files_sdk.As2PartnerDeleteParams{}

	cmdDelete := &cobra.Command{
		Use:   "delete",
		Short: `Delete AS2 Partner`,
		Long:  `Delete AS2 Partner`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := as2_partner.Client{Config: config}

			var err error
			err = client.Delete(paramsAs2PartnerDelete, files_sdk.WithContext(ctx))
			if err != nil {
				return lib.CliClientError(Profile(cmd), err, cmd.ErrOrStderr())
			}
			return nil
		},
	}
	cmdDelete.Flags().Int64Var(&paramsAs2PartnerDelete.Id, "id", 0, "As2 Partner ID.")
	lib.SetFlagAPIRequired(cmdDelete.Flags(), "id")

	cmdDelete.Flags().StringSliceVar(&fieldsDelete, "fields", []string{}, "comma separated list of field names")
	cmdDelete.Flags().StringSliceVar(&formatDelete, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdDelete.Flags().BoolVar(&usePagerDelete, "use-pager", usePagerDelete, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdDelete, lib.EffectDestructive)
	lib.SetCommandResponse(cmdDelete, "", false)
	As2Partners.AddCommand(cmdDelete)
	return As2Partners
}
