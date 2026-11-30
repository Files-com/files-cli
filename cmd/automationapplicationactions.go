package cmd

import (
	"github.com/Files-com/files-cli/lib/clierr"
	"github.com/spf13/cobra"
)

func init() {
	RootCmd.AddCommand(AutomationApplicationActions())
}

func AutomationApplicationActions() *cobra.Command {
	AutomationApplicationActions := &cobra.Command{
		Use:   "automation-application-actions [command]",
		Short: "",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return clierr.Errorf(clierr.ErrorCodeUsage, "invalid command automation-application-actions\n\t%v", args[0])
		},
	}
	return AutomationApplicationActions
}
