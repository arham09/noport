package command

import (
	"fmt"
	"strconv"
	"time"

	"github.com/arham09/noport/internal/config"
	"github.com/arham09/noport/internal/registry"
	"github.com/spf13/cobra"
)

func newAliasCmd() *cobra.Command {
	var (
		force  bool
		remove string
	)

	cmd := &cobra.Command{
		Use:   "alias <name> <port>",
		Short: "Create or remove a route alias",
		Long:  `Map a subdomain name to a local port. Use --remove to delete an alias.`,
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("loading config: %w", err)
			}

			reg, err := registry.New(cfg.RoutesFile())
			if err != nil {
				return fmt.Errorf("loading registry: %w", err)
			}

			// Handle --remove
			if remove != "" {
				if err := reg.Remove(remove); err != nil {
					return err
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Removed route %q\n", remove)
				return nil
			}

			if len(args) < 2 {
				return fmt.Errorf("usage: noport alias <name> <port>")
			}

			name := args[0]
			port, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("invalid port %q: %w", args[1], err)
			}
			if port < 1 || port > 65535 {
				return fmt.Errorf("port must be between 1 and 65535, got %d", port)
			}

			route := &registry.Route{
				Name:       name,
				TargetPort: port,
				Source:     registry.SourceAlias,
				CreatedAt:  time.Now(),
			}

			if err := reg.Register(route, force); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Registered %s.%s → localhost:%d\n", name, cfg.TLD, port)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "Overwrite existing route")
	cmd.Flags().StringVar(&remove, "remove", "", "Remove the named route")

	return cmd
}
