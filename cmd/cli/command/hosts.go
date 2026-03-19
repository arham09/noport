package command

import (
	"fmt"
	"os"
	"runtime"

	"github.com/arham09/noport/internal/config"
	"github.com/arham09/noport/internal/hosts"
	"github.com/arham09/noport/internal/registry"
	"github.com/spf13/cobra"
)

const defaultHostsPath = "/etc/hosts"

func newHostsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hosts",
		Short: "Manage /etc/hosts entries for routes",
	}

	cmd.AddCommand(newHostsSyncCmd())
	cmd.AddCommand(newHostsCleanCmd())

	return cmd
}

func newHostsSyncCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Sync routes to /etc/hosts",
		Long:  `Add entries for all registered routes to /etc/hosts. Requires root/sudo.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkRoot(cmd); err != nil {
				return err
			}

			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("loading config: %w", err)
			}

			reg, err := registry.New(cfg.RoutesFile())
			if err != nil {
				return fmt.Errorf("loading registry: %w", err)
			}

			routes := reg.List()
			if err := hosts.Sync(defaultHostsPath, routes, cfg.TLD); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Synced %d route(s) to %s\n", len(routes), defaultHostsPath)
			return nil
		},
	}
}

func newHostsCleanCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "clean",
		Short: "Remove noport entries from /etc/hosts",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkRoot(cmd); err != nil {
				return err
			}

			if err := hosts.Clean(defaultHostsPath); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Cleaned noport entries from %s\n", defaultHostsPath)
			return nil
		},
	}
}

func checkRoot(cmd *cobra.Command) error {
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		fmt.Fprintln(cmd.ErrOrStderr(), "Warning: this command may require sudo to modify /etc/hosts")
	}
	return nil
}
