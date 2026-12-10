package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/spf13/cobra"

	"github.com/lwlee2608/beam/internal/ports"
	"github.com/lwlee2608/beam/internal/ssh"
)

var (
	watchInterval time.Duration
	watchMinPort  int
)

var watchCmd = &cobra.Command{
	Use:   "watch <host>",
	Short: "Forward every port that listens on the host, as ports open and close",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		host := args[0]
		ctx := cmd.Context()
		m, err := ssh.StartMaster(ctx, host)
		if err != nil {
			return err
		}
		defer m.Close()

		fmt.Printf("watch %s for ports >= %d, Ctrl+C to stop\n", host, watchMinPort)
		seen := map[int]bool{}
		tick := time.NewTicker(watchInterval)
		defer tick.Stop()
		for {
			if current, err := listening(ctx, m); err != nil {
				if ctx.Err() == nil {
					log.Printf("list ports: %v", err)
				}
			} else {
				sync(ctx, m, host, seen, current)
				seen = current
			}
			select {
			case <-ctx.Done():
				return nil
			case <-m.Done():
				return fmt.Errorf("connection to %s closed", host)
			case <-tick.C:
			}
		}
	},
}

func listening(ctx context.Context, m *ssh.Master) (map[int]bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := m.Run(ctx, "ss -tlnH")
	if err != nil {
		return nil, err
	}
	return ports.ParseListening(out, watchMinPort), nil
}

func sync(ctx context.Context, m *ssh.Master, host string, seen, current map[int]bool) {
	added, removed := ports.Diff(seen, current)
	for _, p := range removed {
		f := ports.Forward{Local: p, Remote: p}
		if err := m.Cancel(ctx, f); err == nil {
			log.Printf("closed  localhost:%d", p)
		}
	}
	for _, p := range added {
		f := ports.Forward{Local: p, Remote: p}
		if err := m.Forward(ctx, f); err != nil {
			log.Printf("skip    localhost:%d: %v", p, err)
			continue
		}
		log.Printf("forward http://localhost:%d -> %s:%d", p, host, p)
	}
}

func init() {
	watchCmd.Flags().DurationVar(&watchInterval, "interval", 2*time.Second, "how often to check the host for ports")
	watchCmd.Flags().IntVar(&watchMinPort, "min-port", 1024, "ignore ports below this number")
}
