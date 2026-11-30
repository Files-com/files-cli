package cmd

import (
	"github.com/Files-com/files-cli/lib/clierr"
	"github.com/spf13/cobra"
)

func init() {
	RootCmd.AddCommand(AutomationApplications())
}

func AutomationApplications() *cobra.Command {
	AutomationApplications := &cobra.Command{
		Use:   "automation-applications [command]",
		Short: "",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return clierr.Errorf(clierr.ErrorCodeUsage, "invalid command automation-applications\n\t%v", args[0])
		},
	}
	return AutomationApplications
}
