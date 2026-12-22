package cmd

import (
	"fmt"

	"github.com/Files-com/files-cli/lib"
	sdklib "github.com/Files-com/files-sdk-go/v3/lib"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func init() {
	RootCmd.AddCommand(Config())
}

func Config() *cobra.Command {
	Config := &cobra.Command{
		Use:   "config",
		Short: "Manages settings stored in the files-cli config file.",
		Args:  cobra.ExactArgs(0),
		Run:   func(cmd *cobra.Command, args []string) {},
	}
	configParams := &lib.Profile{}
	directTransfers := true
	checkDownloadModificationTime := true
	configSet := &cobra.Command{
		Use:     "set",
		Short:   "Stores connection settings and defaults in the config file.",
		Aliases: []string{"config-set"},
		Run: func(cmd *cobra.Command, args []string) {
			if configParams.Endpoint != "" {
				Profile(cmd).SetSite("", configParams.Endpoint)
			} else if configParams.Subdomain != "" {
				Profile(cmd).SetSite(configParams.Subdomain, "")
			}
			if configParams.Username != "" {
				Profile(cmd).Current().Username = configParams.Username
			}
			if configParams.APIKey != "" {
				Profile(cmd).Current().APIKey = configParams.APIKey
			}
			if configParams.SessionId != "" {
				Profile(cmd).Current().APIKey = ""
				Profile(cmd).Current().SetSessionId(configParams.SessionId)
			}
			if configParams.WorkspaceId != "" {
				Profile(cmd).Current().WorkspaceId = configParams.WorkspaceId
			}
			if configParams.Language != "" {
				Profile(cmd).Current().Language = configParams.Language
			}

			if configParams.ConcurrentConnectionLimit != 0 {
				Profile(cmd).Current().ConcurrentConnectionLimit = configParams.ConcurrentConnectionLimit
			}

			if cmd.Flags().Changed("direct-transfers") {
				Profile(cmd).Current().DisableDirectTransfers = !directTransfers
			}
			if cmd.Flags().Changed("check-download-modification-time") {
				Profile(cmd).Current().CheckDownloadModificationTime = sdklib.Bool(checkDownloadModificationTime)
			}

			if len(configParams.ResourceFormat) > 0 {
				Profile(cmd).Current().ResourceFormat = configParams.ResourceFormat
			}

			Profile(cmd).Save()
		},
	}
	configSet.Flags().StringVarP(&configParams.Subdomain, "subdomain", "d", configParams.Subdomain, "Subdomain of site. Replaces a saved endpoint.")
	configSet.Flags().StringVarP(&configParams.Username, "username", "u", configParams.Username, "Username to sign in as")
	configSet.Flags().StringVarP(&configParams.APIKey, "api-key", "a", configParams.APIKey, "Store API Key in plain text config file `~/.config/files-cli`")
	configSet.Flags().StringVar(&configParams.SessionId, flagNameSessionId, configParams.SessionId, "Store Session ID in plain text config file `~/.config/files-cli`")
	configSet.Flags().StringVar(&configParams.WorkspaceId, flagNameWorkspaceId, configParams.WorkspaceId, "Store Workspace ID to scope every command to a specific Workspace")
	configSet.Flags().StringVarP(&configParams.Endpoint, "endpoint", "e", configParams.Endpoint, "For use with custom domains. Example: 'https://myfilescustomdomain.com'. Replaces a saved subdomain and is used instead of --subdomain when both are given.")
	configSet.Flags().StringVarP(&configParams.Language, "language", "l", configParams.Language, "Language to use")
	configSet.Flags().IntVarP(&configParams.ConcurrentConnectionLimit, "concurrent-connection-limit", "c", configParams.ConcurrentConnectionLimit, "Set the maximum number of concurrent connections.")
	configSet.Flags().BoolVar(&directTransfers, "direct-transfers", directTransfers, "Attempt direct transfer paths to the Files Agent when available; set to false to use proxied paths only.")
	configSet.Flags().BoolVar(&checkDownloadModificationTime, "check-download-modification-time", true, "Check Last-Modified during downloads; set to false to disable timestamp checks while retaining stronger checks.")
	configSet.Flags().StringSliceVarP(&configParams.ResourceFormat, "format", "f", configParams.ResourceFormat, fmt.Sprintf("Set default resource format: %v", lib.FormatHelpText))

	Config.AddCommand(configSet)
	resetConfig := lib.ResetConfig{}
	var resetDelete *cobra.Command
	resetDelete = &cobra.Command{
		Use:     "reset",
		Short:   "Resets the flagged settings, or the whole profile when no flags are given.",
		Aliases: []string{"config-reset"},
		RunE: func(cmd *cobra.Command, args []string) error {
			anyFlagSet := false
			resetDelete.Flags().Visit(func(flag *pflag.Flag) {
				anyFlagSet = true
			})

			if anyFlagSet {
				return Profile(cmd).ResetWith(resetConfig)
			} else {
				return Profile(cmd).Reset()
			}
		},
	}
	resetDelete.Flags().BoolVarP(&resetConfig.Subdomain, "subdomain", "d", false, "Subdomain of site")
	resetDelete.Flags().BoolVarP(&resetConfig.Username, "username", "u", false, "Username to sign in as")
	resetDelete.Flags().BoolVarP(&resetConfig.APIKey, "api-key", "a", false, "API Key")
	resetDelete.Flags().BoolVarP(&resetConfig.Endpoint, "endpoint", "e", false, "For testing only, example: 'https://site.files.com'\nTo change subdomain use flag instead.")
	resetDelete.Flags().BoolVarP(&resetConfig.Language, "language", "l", false, "Language")
	resetDelete.Flags().BoolVarP(&resetConfig.Session, "session", "s", false, "")
	resetDelete.Flags().BoolVar(&resetConfig.Session, flagNameSessionId, false, "")
	resetDelete.Flags().BoolVar(&resetConfig.WorkspaceId, flagNameWorkspaceId, false, "Workspace ID")
	resetDelete.Flags().BoolVarP(&resetConfig.VersionCheck, "version-check", "v", false, "")
	resetDelete.Flags().BoolVarP(&resetConfig.ConcurrentConnectionLimit, "concurrent-connection-limit", "c", false, "Reset the maximum number of concurrent connections.")
	resetDelete.Flags().BoolVar(&resetConfig.DirectTransfers, "direct-transfers", false, "Restore the enabled default for direct transfers to the Files Agent.")
	resetDelete.Flags().BoolVar(&resetConfig.CheckDownloadModificationTime, "check-download-modification-time", false, "Restore the enabled default for download timestamp checks.")
	resetDelete.Flags().BoolVarP(&resetConfig.ResourceFormat, "format", "f", false, "Reset default resource format")

	Config.AddCommand(resetDelete)

	configShow := &cobra.Command{
		Use:     "show",
		Short:   "Shows the settings stored for the current profile.",
		Aliases: []string{"config-show"},
		Run: func(cmd *cobra.Command, args []string) {
			fields := ""
			if len(args) > 0 {
				fields = args[0]
			}
			lib.JsonMarshal(Profile(cmd).Display(), []string{fields}, false, "")
		},
	}
	IgnoreCredentialsCheck = append(IgnoreCredentialsCheck, "config")
	Config.AddCommand(configShow)
	return Config
}
