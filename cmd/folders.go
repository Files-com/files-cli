package cmd

import (
	"time"

	"github.com/Files-com/files-cli/lib"
	"github.com/Files-com/files-cli/lib/clierr"
	files_sdk "github.com/Files-com/files-sdk-go/v3"
	"github.com/Files-com/files-sdk-go/v3/file"
	"github.com/Files-com/files-sdk-go/v3/folder"
	flib "github.com/Files-com/files-sdk-go/v3/lib"
	"github.com/spf13/cobra"
)

func init() {
	RootCmd.AddCommand(Folders())
}

func Folders() *cobra.Command {
	Folders := &cobra.Command{
		Use:   "folders [command]",
		Short: "A File object represents a file or folder on your Files.com site.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return clierr.Errorf(clierr.ErrorCodeUsage, "invalid command folders\n\t%v", args[0])
		},
	}
	var fieldsListFor []string
	var formatListFor []string
	usePagerListFor := true
	filterbyListFor := make(map[string]string)
	paramsFolderListFor := files_sdk.FolderListForParams{}
	var MaxPagesListFor int64
	var jsonEnvelopeListFor bool
	var listForSortByArgs string
	listForSearchAll := true
	listForWithPreviews := true
	listForWithPriorityColor := true

	var listOnlyFolders bool
	var listRecursively bool
	var concurrentDirectoryScanning int

	cmdListFor := &cobra.Command{
		Use:     "list-for [path]",
		Short:   "List Folders by Path",
		Long:    `List Folders by Path`,
		Args:    cobra.RangeArgs(0, 1),
		Aliases: []string{"ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			params := paramsFolderListFor
			params.MaxPages = MaxPagesListFor
			var envelopeStyle string
			if jsonEnvelopeListFor {
				var envelopeErr error
				if envelopeStyle, envelopeErr = lib.PrepareJSONEnvelope(cmd, Profile(cmd).Current().SetResourceFormat(cmd, formatListFor), &params.MaxPages); envelopeErr != nil {
					return envelopeErr
				}
			}
			if len(args) > 0 && args[0] != "" {
				params.Path = args[0]
			}

			if params.ModifiedAtDatetime.IsZero() {
				params.ModifiedAtDatetime = nil
			}

			parsedListForSortBy, parseListForSortByErr := lib.ParseAPIListSortFlag("sort-by", listForSortByArgs)
			if parseListForSortByErr != nil {
				return parseListForSortByErr
			}
			if parsedListForSortBy != nil {
				params.SortBy = parsedListForSortBy
			}

			if cmd.Flags().Changed("search-all") {
				params.SearchAll = flib.Bool(listForSearchAll)
			}
			if cmd.Flags().Changed("with-previews") {
				params.WithPreviews = flib.Bool(listForWithPreviews)
			}
			if cmd.Flags().Changed("with-priority-color") {
				params.WithPriorityColor = flib.Bool(listForWithPriorityColor)
			}

			var it lib.Iter
			var err error
			fileClient := file.Client{Config: config}
			if listRecursively {
				it, err = fileClient.ListForRecursive(params, files_sdk.WithContext(ctx))
			} else {
				it, err = fileClient.ListFor(params, files_sdk.WithContext(ctx))
			}
			if err != nil {
				return lib.CliClientError(Profile(cmd), err, cmd.ErrOrStderr())
			}
			var listFilter lib.FilterIter
			listOnlyFoldersFilter := func(i interface{}) bool {
				isDir, ok := i.(flib.IsDir)
				if ok {
					return isDir.IsDir()
				}
				return false
			}
			if listOnlyFolders || len(filterbyListFor) > 0 {
				listFilter = func(i interface{}) (interface{}, bool, error) {
					if listOnlyFolders && len(filterbyListFor) > 0 {
						matchOk, err := lib.MatchFilter(filterbyListFor, i)

						return i, listOnlyFoldersFilter(i) && matchOk, err
					}
					if listOnlyFolders {
						return i, listOnlyFoldersFilter(i), nil
					} else {
						matchOk, err := lib.MatchFilter(filterbyListFor, i)

						return i, matchOk, err
					}
				}
			}
			if jsonEnvelopeListFor {
				err = lib.JSONEnvelopeIter(it, fieldsListFor, listFilter, usePagerListFor, envelopeStyle, cmd.OutOrStdout())
			} else {
				err = lib.FormatIter(ctx, it, Profile(cmd).Current().SetResourceFormat(cmd, formatListFor), fieldsListFor, usePagerListFor, listFilter, cmd.OutOrStdout())
			}
			return lib.CliClientError(Profile(cmd), err, cmd.ErrOrStderr())
		},
	}

	cmdListFor.Flags().BoolVar(&listOnlyFolders, "only-folders", listOnlyFolders, "only return folders and not files")
	cmdListFor.Flags().BoolVar(&listRecursively, "recursive", listOnlyFolders, "list folders/files recursively")
	cmdListFor.Flags().IntVar(&concurrentDirectoryScanning, "concurrent-directory-list-limit", 0, "Deprecated: recursive listing concurrency is managed by Files.com; use --per-page and --max-pages to limit results.")
	cmdListFor.Flags().MarkDeprecated("concurrent-directory-list-limit", "recursive listing concurrency is managed by Files.com; use --per-page and --max-pages to limit results")
	cmdListFor.Flags().StringToStringVar(&filterbyListFor, "filter-by", filterbyListFor, "Client-side wildcard filtering, for example field-name=*.jpg or field-name=?ello")
	lib.SetFlagDisplayType(cmdListFor.Flags(), "filter-by", "field=pattern")
	cmdListFor.Flags().StringVar(&listForSortByArgs, "sort-by", "", "Sort folders by field in ascending or descending order.")
	lib.SetFlagDisplayType(cmdListFor.Flags(), "sort-by", "field=asc|desc")

	cmdListFor.Flags().StringVar(&paramsFolderListFor.Path, "path", "", "Path to operate on.")
	cmdListFor.Flags().StringVar(&paramsFolderListFor.Cursor, "cursor", "", "Send cursor to resume an existing list from the point at which you left off.  Get a cursor from an existing list via the X-Files-Cursor-Next header or the X-Files-Cursor-Prev header.")
	cmdListFor.Flags().Int64Var(&paramsFolderListFor.PerPage, "per-page", 0, "Number of records to show per page.  (Max: 10000, 1,000 or less is recommended).")
	cmdListFor.Flags().StringVar(&paramsFolderListFor.PreviewSize, "preview-size", "", "Request a preview size.  Can be `small` (default), `large`, `xlarge`, or `pdf`.")
	cmdListFor.Flags().StringVar(&paramsFolderListFor.Search, "search", "", "If specified, will search the folders/files list by name. Ignores text before last `/`. This is the same API used by the search bar in the web UI when running 'Search This Folder'.  Search results are a best effort, not real time, and not guaranteed to perfectly match the latest folder listing.  Results may be truncated if 10,000 or more possible matches exist, in which case the response includes the header `X-Files-Search-Truncated: true`.  This field should only be used for ad-hoc (human) searching, and not as part of an automated process.")
	cmdListFor.Flags().StringVar(&paramsFolderListFor.SearchCustomMetadataKey, "search-custom-metadata-key", "", "If provided, the search string in `search` will search for files where this custom metadata key matches the value sent in `search`.  Set this to `*` to allow any metadata key to match the value sent in `search`.")
	cmdListFor.Flags().BoolVar(&listForSearchAll, "search-all", listForSearchAll, "Search entire site?  If true, we will search the entire site.  Do not provide a path when using this parameter.  The search term must contain at least 3 characters after replacing `*` with spaces and trimming leading and trailing whitespace.  This is the same API used by the search bar in the web UI when running 'Search All Files'.  Search results are a best effort, not real time, and not guaranteed to match every file.  Results may be truncated if 10,000 or more possible matches exist, in which case the response includes the header `X-Files-Search-Truncated: true`.  This field should only be used for ad-hoc (human) searching, and not as part of an automated process.")
	cmdListFor.Flags().BoolVar(&listForWithPreviews, "with-previews", listForWithPreviews, "Include file previews?")
	cmdListFor.Flags().BoolVar(&listForWithPriorityColor, "with-priority-color", listForWithPriorityColor, "Include file priority color information?")
	cmdListFor.Flags().StringVar(&paramsFolderListFor.Type, "type", "", "Type of objects to return.  Can be `folder` or `file`.")
	paramsFolderListFor.ModifiedAtDatetime = &time.Time{}
	lib.TimeVar(cmdListFor.Flags(), paramsFolderListFor.ModifiedAtDatetime, "modified-at-datetime", "If provided, will only return files/folders modified after this time. Can be used only in combination with `type` filter.")

	cmdListFor.Flags().Int64VarP(&MaxPagesListFor, "max-pages", "m", 0, "When per-page is set max-pages limits the total number of pages requested")
	cmdListFor.Flags().StringSliceVar(&fieldsListFor, "fields", []string{}, "comma separated list of field names to include in response")
	cmdListFor.Flags().StringSliceVar(&formatListFor, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdListFor.Flags().BoolVar(&usePagerListFor, "use-pager", usePagerListFor, "Use $PAGER (.ie less, more, etc)")
	cmdListFor.Flags().BoolVar(&jsonEnvelopeListFor, "json-envelope", false, lib.JSONEnvelopeHelpText)
	lib.SetCommandEffect(cmdListFor, lib.EffectReadOnly)
	lib.SetCommandResponse(cmdListFor, "File", true)
	Folders.AddCommand(cmdListFor)
	var fieldsCreate []string
	var formatCreate []string
	usePagerCreate := true
	createMkdirParents := true
	paramsFolderCreate := files_sdk.FolderCreateParams{}

	cmdCreate := &cobra.Command{
		Use:   "create [path]",
		Short: `Create Folder`,
		Long:  `Create Folder`,
		Args:  cobra.RangeArgs(0, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			config := ctx.Value("config").(files_sdk.Config)
			client := folder.Client{Config: config}

			if cmd.Flags().Changed("mkdir-parents") {
				paramsFolderCreate.MkdirParents = flib.Bool(createMkdirParents)
			}

			if paramsFolderCreate.ProvidedMtime.IsZero() {
				paramsFolderCreate.ProvidedMtime = nil
			}

			if len(args) > 0 && args[0] != "" {
				paramsFolderCreate.Path = args[0]
			}
			var file interface{}
			var err error
			file, err = client.Create(paramsFolderCreate, files_sdk.WithContext(ctx))
			return lib.HandleResponse(ctx, Profile(cmd), file, err, Profile(cmd).Current().SetResourceFormat(cmd, formatCreate), fieldsCreate, usePagerCreate, cmd.OutOrStdout(), cmd.ErrOrStderr(), config.Logger)
		},
	}
	cmdCreate.Flags().StringVar(&paramsFolderCreate.Path, "path", "", "Path to operate on.")
	cmdCreate.Flags().BoolVar(&createMkdirParents, "mkdir-parents", createMkdirParents, "Create parent directories if they do not exist?")
	paramsFolderCreate.ProvidedMtime = &time.Time{}
	lib.TimeVar(cmdCreate.Flags(), paramsFolderCreate.ProvidedMtime, "provided-mtime", "User provided modification time.")

	cmdCreate.Flags().StringSliceVar(&fieldsCreate, "fields", []string{}, "comma separated list of field names")
	cmdCreate.Flags().StringSliceVar(&formatCreate, "format", lib.FormatDefaults, lib.FormatHelpText)
	cmdCreate.Flags().BoolVar(&usePagerCreate, "use-pager", usePagerCreate, "Use $PAGER (.ie less, more, etc)")

	lib.SetCommandEffect(cmdCreate, lib.EffectMutating)
	lib.SetCommandResponse(cmdCreate, "File", false)
	Folders.AddCommand(cmdCreate)
	return Folders
}
