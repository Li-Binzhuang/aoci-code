// aoci index root: keep a repository's formal cognition assets outside the
// source repository, in a directory that is itself versioned.
//
// One person indexing many production repositories does not want aoci.txt and
// .aoci/ in those checkouts: they would be untracked content that a cleanup
// destroys and a commit can accidentally capture. The mapping is machine-level
// (never committed to any repository) and resolution happens through
// internal/assetroot, so every other command keeps working unchanged.
package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aoci-spec/aoci-code/internal/assetroot"
	"github.com/aoci-spec/aoci-code/internal/config"
	"github.com/spf13/cobra"
)

func newIndexRootCmd() *cobra.Command {
	rootCommand := &cobra.Command{
		Use:   "root",
		Short: cliMessage("cli.short.index_root"),
		Long:  cliMessage("index.root.long"),
	}

	rootCommand.AddCommand(
		newIndexRootShowCmd(),
		newIndexRootSetCmd(),
		newIndexRootUnsetCmd(),
		newIndexRootListCmd(),
	)

	return rootCommand
}

// newIndexRootShowCmd reports where one repository's assets resolve.
func newIndexRootShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: cliMessage("cli.short.index_root_show"),
		RunE: func(cmd *cobra.Command, args []string) error {
			sourceRoot, err := config.FindRepoRoot(".", flagRepo)
			if err != nil {
				return &ExitError{Code: ExitConfig, Msg: err.Error()}
			}
			indexRoot := assetroot.Root(sourceRoot)
			layout := cliMessage("index.root.show.layout.internal")
			if assetroot.External(sourceRoot) {
				layout = cliMessage("index.root.show.layout.external")
			}
			fmt.Println(cliMessage("index.root.show.source", sourceRoot))
			fmt.Println(cliMessage("index.root.show.index", indexRoot))
			fmt.Println(cliMessage("index.root.show.layout", layout))
			fmt.Println(cliMessage("index.root.show.file", assetroot.FilePath()))
			return nil
		},
	}
}

// newIndexRootSetCmd records the mapping and prepares the index directory.
func newIndexRootSetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set <index-root>",
		Short: cliMessage("cli.short.index_root_set"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sourceRoot, err := config.FindRepoRoot(".", flagRepo)
			if err != nil {
				return &ExitError{Code: ExitConfig, Msg: err.Error()}
			}
			indexRoot, err := filepath.Abs(args[0])
			if err != nil {
				return &ExitError{Code: ExitConfig, Msg: err.Error()}
			}
			if err := os.MkdirAll(indexRoot, 0o755); err != nil {
				return &ExitError{Code: ExitConfig, Msg: cliMessage("index.root.mkdir_error", err)}
			}
			if err := assetroot.Set(sourceRoot, indexRoot); err != nil {
				return &ExitError{Code: ExitConfig, Msg: err.Error()}
			}
			fmt.Println(cliMessage("index.root.set.done", sourceRoot, indexRoot))
			fmt.Println(cliMessage("index.root.show.file", assetroot.FilePath()))
			fmt.Println(cliMessage("index.root.set.next", sourceRoot))
			return nil
		},
	}
}

// newIndexRootUnsetCmd removes the mapping, restoring the in-repository layout.
func newIndexRootUnsetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unset",
		Short: cliMessage("cli.short.index_root_unset"),
		RunE: func(cmd *cobra.Command, args []string) error {
			sourceRoot, err := config.FindRepoRoot(".", flagRepo)
			if err != nil {
				return &ExitError{Code: ExitConfig, Msg: err.Error()}
			}
			if err := assetroot.Unset(sourceRoot); err != nil {
				return &ExitError{Code: ExitConfig, Msg: err.Error()}
			}
			fmt.Println(cliMessage("index.root.unset.done", sourceRoot))
			return nil
		},
	}
}

// newIndexRootListCmd prints every machine-level mapping.
func newIndexRootListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: cliMessage("cli.short.index_root_list"),
		RunE: func(cmd *cobra.Command, args []string) error {
			projects, err := assetroot.Projects()
			if err != nil {
				var exitErr *ExitError
				if errors.As(err, &exitErr) {
					return exitErr
				}
				return &ExitError{Code: ExitConfig, Msg: err.Error()}
			}
			if len(projects) == 0 {
				fmt.Println(cliMessage("index.root.list.empty", assetroot.FilePath()))
				return nil
			}
			sources := make([]string, 0, len(projects))
			for source := range projects {
				sources = append(sources, source)
			}
			sort.Strings(sources)
			for _, source := range sources {
				fmt.Println(strings.TrimSpace(cliMessage("index.root.set.done", source, projects[source])))
			}
			return nil
		},
	}
}
