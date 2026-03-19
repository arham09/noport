package command

import (
	"fmt"
	"text/tabwriter"

	"github.com/arham09/noport/internal/config"
	"github.com/arham09/noport/internal/registry"
	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List all registered routes",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("loading config: %w", err)
			}

			reg, err := registry.New(cfg.RoutesFile())
			if err != nil {
				return fmt.Errorf("loading registry: %w", err)
			}

			routes := reg.List()
			if len(routes) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No routes configured. Use 'noport alias <name> <port>' to add one.")
				return nil
			}

			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tPORT\tURL\tSOURCE\tCREATED")
			for _, r := range routes {
				url := fmt.Sprintf("http://%s.%s", r.Name, cfg.TLD)
				fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\n",
					r.Name, r.TargetPort, url, r.Source,
					r.CreatedAt.Format("2006-01-02 15:04:05"))
			}
			w.Flush()

			return nil
		},
	}
}
