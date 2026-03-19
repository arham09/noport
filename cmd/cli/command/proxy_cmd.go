package command

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/arham09/noport/internal/config"
	"github.com/arham09/noport/internal/daemon"
	"github.com/arham09/noport/internal/proxy"
	"github.com/arham09/noport/internal/registry"
	portlesstls "github.com/arham09/noport/internal/tls"
	"github.com/spf13/cobra"
)

func newProxyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "proxy",
		Short: "Manage the proxy server",
	}

	cmd.AddCommand(newProxyStartCmd())
	cmd.AddCommand(newProxyStopCmd())

	return cmd
}

func newProxyStartCmd() *cobra.Command {
	var (
		port       int
		https      bool
		foreground bool
	)

	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start the proxy server",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("loading config: %w", err)
			}

			if port > 0 {
				cfg.Port = port
			}
			if https {
				cfg.HTTPS = true
			}

			if !foreground {
				return startBackground(cfg, cmd)
			}

			return startForeground(cfg, cmd)
		},
	}

	cmd.Flags().IntVarP(&port, "port", "p", 0, "Port to listen on (default: 80)")
	cmd.Flags().BoolVar(&https, "https", false, "Enable HTTPS with auto-generated certificates")
	cmd.Flags().BoolVar(&foreground, "foreground", false, "Run in foreground (don't daemonize)")

	return cmd
}

func startForeground(cfg *config.Config, cmd *cobra.Command) error {
	// Write PID file
	if err := daemon.WritePID(cfg.PIDFile(), os.Getpid()); err != nil {
		return fmt.Errorf("writing PID file: %w", err)
	}
	defer daemon.RemovePID(cfg.PIDFile())

	reg, err := registry.New(cfg.RoutesFile())
	if err != nil {
		return fmt.Errorf("loading registry: %w", err)
	}

	// Port-in-use detection
	addr := fmt.Sprintf(":%d", cfg.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("port %d is already in use — try a different port with -p", cfg.Port)
	}
	ln.Close()

	logger := proxy.LoggerFromLevel(cfg.LogLevel)
	srv := proxy.NewServer(reg, cfg.TLD, addr, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Fprintln(cmd.OutOrStdout(), "\nShutting down...")
		cancel()
	}()

	if cfg.HTTPS {
		ca, err := portlesstls.LoadOrCreateCA(cfg.CADir())
		if err != nil {
			return fmt.Errorf("loading/creating CA: %w", err)
		}
		cm := portlesstls.NewCertManager(ca)
		fmt.Fprintf(cmd.OutOrStdout(), "noport proxy listening on %s (HTTPS)\n", addr)
		return srv.StartTLS(ctx, cm.TLSConfig())
	}

	fmt.Fprintf(cmd.OutOrStdout(), "noport proxy listening on %s\n", addr)
	return srv.Start(ctx)
}

func startBackground(cfg *config.Config, cmd *cobra.Command) error {
	// Check if already running
	if pid, err := daemon.ReadPID(cfg.PIDFile()); err == nil {
		if daemon.IsRunning(pid) {
			return fmt.Errorf("proxy already running (PID %d)", pid)
		}
		// Stale PID file
		daemon.RemovePID(cfg.PIDFile())
	}

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("finding executable: %w", err)
	}

	args := []string{"proxy", "start", "--foreground", "-p", fmt.Sprintf("%d", cfg.Port)}
	if cfg.HTTPS {
		args = append(args, "--https")
	}

	pid, err := daemon.StartBackground(exe, args, cfg.LogFile())
	if err != nil {
		return err
	}

	if err := daemon.WritePID(cfg.PIDFile(), pid); err != nil {
		return fmt.Errorf("writing PID file: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "noport proxy started (PID %d)\n", pid)
	return nil
}

func newProxyStopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the proxy server",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("loading config: %w", err)
			}

			if err := daemon.StopDaemon(cfg.PIDFile()); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), "noport proxy stopped")
			return nil
		},
	}
}
