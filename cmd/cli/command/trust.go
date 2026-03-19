package command

import (
	"fmt"

	"github.com/arham09/noport/internal/config"
	portlesstls "github.com/arham09/noport/internal/tls"
	"github.com/spf13/cobra"
)

func newTrustCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "trust",
		Short: "Install the noport CA certificate into the system trust store",
		Long:  `Generates the CA (if needed) and installs it. May require sudo.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("loading config: %w", err)
			}

			ca, err := portlesstls.LoadOrCreateCA(cfg.CADir())
			if err != nil {
				return fmt.Errorf("loading/creating CA: %w", err)
			}

			certPath := portlesstls.CertPath(cfg.CADir())
			fmt.Fprintf(cmd.OutOrStdout(), "Installing CA certificate from %s\n", certPath)
			fmt.Fprintln(cmd.OutOrStdout(), "This may require sudo / administrator privileges.")

			_ = ca // CA was loaded/created to ensure it exists

			if err := portlesstls.InstallCA(certPath); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), "CA certificate installed successfully.")
			return nil
		},
	}
}
