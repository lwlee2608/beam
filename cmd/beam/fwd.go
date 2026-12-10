package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lwlee2608/beam/internal/ports"
	"github.com/lwlee2608/beam/internal/ssh"
)

var fwdCmd = &cobra.Command{
	Use:   "fwd <host> <port|local:remote>...",
	Short: "Forward remote ports to localhost until Ctrl+C",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		var forwards []ports.Forward
		for _, s := range args[1:] {
			f, err := ports.ParseForward(s)
			if err != nil {
				return err
			}
			forwards = append(forwards, f)
		}

		ctx := cmd.Context()
		m, err := ssh.StartMaster(ctx, args[0])
		if err != nil {
			return err
		}
		defer m.Close()

		for _, f := range forwards {
			if err := m.Forward(ctx, f); err != nil {
				return fmt.Errorf("forward %s: %w", f, err)
			}
			fmt.Printf("forward http://localhost:%d -> %s:%d\n", f.Local, args[0], f.Remote)
		}

		select {
		case <-ctx.Done():
			return nil
		case <-m.Done():
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("connection to %s closed", args[0])
		}
	},
}
