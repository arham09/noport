package command

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "dev"

// SetVersion sets the version string for the CLI.
func SetVersion(v string) {
	if v != "" {
		version = v
	}
}

// NewRootCmd creates the root cobra command.
func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "noport",
		Short: "Local dev reverse proxy — map *.localhost to local ports",
		Long: `noport maps <name>.localhost subdomains to local ports,
replacing localhost:<port> URLs with stable, human-readable .localhost URLs.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) >= 2 {
				return handleRunShorthand(args)
			}
			return cmd.Help()
		},
	}

	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.FParseErrWhitelist.UnknownFlags = true

	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newAliasCmd())
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newProxyCmd())
	rootCmd.AddCommand(newRunCmd())
	rootCmd.AddCommand(newTrustCmd())
	rootCmd.AddCommand(newHostsCmd())

	return rootCmd
}

// Execute runs the root command.
func Execute() {
	rootCmd := NewRootCmd()
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}
