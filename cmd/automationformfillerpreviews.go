package cmd

import (
	"fmt"
	"reflect"

	"github.com/Files-com/files-cli/lib"
	"github.com/Files-com/files-cli/lib/clierr"
	files_sdk "github.com/Files-com/files-sdk-go/v3"
	automation_form_filler_preview "github.com/Files-com/files-sdk-go/v3/automationformfillerpreview"
	flib "github.com/Files-com/files-sdk-go/v3/lib"
	"github.com/spf13/cobra"
)

func init() {
	RootCmd.AddCommand(AutomationFormFillerPreviews())
}

func AutomationFormFillerPreviews() *cobra.Command {
	AutomationFormFillerPreviews := &cobra.Command{
		Use:   "automation-form-filler-previews [command]",
		Short: "",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return clierr.Errorf(clierr.ErrorCodeUsage, "invalid command automation-form-filler-previews\n\t%v", args[0])
		},
	}
	var fieldsFind []string
	var formatFind []string
	usePagerFind := true
	paramsAutomationFormFillerPreviewFind := files_sdk.AutomationFormFillerPreviewFindParams{}

	cmdFind := &cobra.Command{
		Use:   "find",
		Short: `Show Automation Form Filler Preview`,
		Long:  `Show Automation Form Filler Preview`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := automation_form_filler_preview.Client{Config: config}

			var automationFormFillerPreview interface{}
			var err error
			automationFormFillerPreview, err = client.Find(paramsAutomationFormFillerPreviewFind, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), automationFormFillerPreview, err, Profile(cmd).Current().SetResourceFormat(cmd, formatFind), fieldsFind, usePagerFind, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdFind.Flags().Int64Var(&paramsAutomationFormFillerPreviewFind.Id, "id", 0, "Automation Form Filler Preview ID.")
	lib.SetFlagAPIRequired(cmdFind.Flags(), "id")

	cmdFind.Flags().StringSliceVar(&fieldsFind, "fields", []string{}, "comma separated list of field names")
	cmdFind.Flags().StringSliceVar(&formatFind, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdFind.Flags().BoolVar(&usePagerFind, "use-pager", usePagerFind, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdFind, lib.EffectReadOnly)
	lib.SetCommandResponse(cmdFind, "AutomationFormFillerPreview", false)
	AutomationFormFillerPreviews.AddCommand(cmdFind)
	var fieldsCreate []string
	var formatCreate []string
	usePagerCreate := true
	createFlattenPdf := true
	createShrinkPdfText := true
	paramsAutomationFormFillerPreviewCreate := files_sdk.AutomationFormFillerPreviewCreateParams{}
	AutomationFormFillerPreviewCreateMode := ""

	cmdCreate := &cobra.Command{
		Use:   "create",
		Short: `Create Automation Form Filler Preview`,
		Long:  `Create Automation Form Filler Preview`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := automation_form_filler_preview.Client{Config: config}

			var AutomationFormFillerPreviewCreateModeErr error
			paramsAutomationFormFillerPreviewCreate.Mode, AutomationFormFillerPreviewCreateModeErr = lib.FetchKey("mode", paramsAutomationFormFillerPreviewCreate.Mode.Enum(), AutomationFormFillerPreviewCreateMode)
			if AutomationFormFillerPreviewCreateMode != "" && AutomationFormFillerPreviewCreateModeErr != nil {
				return AutomationFormFillerPreviewCreateModeErr
			}

			if cmd.Flags().Changed("flatten-pdf") {
				paramsAutomationFormFillerPreviewCreate.FlattenPdf = flib.Bool(createFlattenPdf)
			}
			if cmd.Flags().Changed("shrink-pdf-text") {
				paramsAutomationFormFillerPreviewCreate.ShrinkPdfText = flib.Bool(createShrinkPdfText)
			}

			var automationFormFillerPreview interface{}
			var err error
			automationFormFillerPreview, err = client.Create(paramsAutomationFormFillerPreviewCreate, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), automationFormFillerPreview, err, Profile(cmd).Current().SetResourceFormat(cmd, formatCreate), fieldsCreate, usePagerCreate, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdCreate.Flags().StringVar(&AutomationFormFillerPreviewCreateMode, "mode", "", fmt.Sprintf("Operation: inspect or preview. %v", reflect.ValueOf(paramsAutomationFormFillerPreviewCreate.Mode.Enum()).MapKeys()))
	lib.SetFlagEnum(cmdCreate.Flags(), "mode", paramsAutomationFormFillerPreviewCreate.Mode.Enum())
	lib.SetFlagAPIRequired(cmdCreate.Flags(), "mode")
	cmdCreate.Flags().StringVar(&paramsAutomationFormFillerPreviewCreate.TemplateFile, "template-file", "", "DOCX, XLSX, or PDF template file path.")
	lib.SetFlagAPIRequired(cmdCreate.Flags(), "template-file")
	cmdCreate.Flags().StringVar(&paramsAutomationFormFillerPreviewCreate.MappingScript, "mapping-script", "", "TransformScript mapping script. Required for PDF templates.")
	cmdCreate.Flags().BoolVar(&createFlattenPdf, "flatten-pdf", createFlattenPdf, "Flatten filled PDF fields.")
	cmdCreate.Flags().BoolVar(&createShrinkPdfText, "shrink-pdf-text", createShrinkPdfText, "Automatically size PDF text fields to fit their values.")

	cmdCreate.Flags().StringSliceVar(&fieldsCreate, "fields", []string{}, "comma separated list of field names")
	cmdCreate.Flags().StringSliceVar(&formatCreate, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdCreate.Flags().BoolVar(&usePagerCreate, "use-pager", usePagerCreate, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdCreate, lib.EffectMutating)
	lib.SetCommandResponse(cmdCreate, "AutomationFormFillerPreview", false)
	AutomationFormFillerPreviews.AddCommand(cmdCreate)
	return AutomationFormFillerPreviews
}
