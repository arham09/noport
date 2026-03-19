package command

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/arham09/noport/internal/config"
	"github.com/arham09/noport/internal/proxy"
	"github.com/arham09/noport/internal/registry"
	"github.com/arham09/noport/internal/runner"
	"github.com/spf13/cobra"
)

func newRunCmd() *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "run [flags] -- <command> [args...]",
		Short: "Run a command and auto-detect its port",
		Long:  `Run a command, detect the port it listens on, and register a route for it.`,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" {
				return fmt.Errorf("--name is required")
			}
			return runCommand(name, args[0], args[1:])
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "Name for the route (required)")
	cmd.MarkFlagRequired("name")

	return cmd
}

func runCommand(name, command string, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	reg, err := registry.New(cfg.RoutesFile())
	if err != nil {
		return fmt.Errorf("loading registry: %w", err)
	}

	if err := registry.ValidateName(name); err != nil {
		return err
	}

	logger := proxy.LoggerFromLevel(cfg.LogLevel)

	r := &runner.Runner{
		Name:     name,
		Command:  command,
		Args:     args,
		Registry: reg,
		Logger:   logger,
		TLD:      cfg.TLD,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	return r.Run(ctx)
}

// handleRunShorthand handles the `noport <name> <cmd> [args...]` shorthand.
func handleRunShorthand(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: noport <name> <command> [args...]")
	}
	return runCommand(args[0], args[1], args[2:])
}
