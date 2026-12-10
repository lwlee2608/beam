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
		if watchInterval <= 0 {
			return fmt.Errorf("--interval must be positive, got %s", watchInterval)
		}
		host := args[0]
		ctx := cmd.Context()
		m, err := ssh.StartMaster(ctx, host)
		if err != nil {
			return err
		}
		defer m.Close()

		fmt.Printf("watch %s for ports >= %d, Ctrl+C to stop\n", host, watchMinPort)
		w := &watcher{m: m, host: host, active: map[int]bool{}, skipped: map[int]bool{}}
		tick := time.NewTicker(watchInterval)
		defer tick.Stop()
		for {
			if current, err := listening(ctx, m); err != nil {
				if ctx.Err() == nil {
					log.Printf("list ports: %v", err)
				}
			} else {
				w.sync(ctx, current)
			}
			select {
			case <-ctx.Done():
				return nil
			case <-m.Done():
				if ctx.Err() != nil {
					return nil
				}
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

type watcher struct {
	m       *ssh.Master
	host    string
	active  map[int]bool
	skipped map[int]bool
}

func (w *watcher) sync(ctx context.Context, current map[int]bool) {
	added, removed := ports.Diff(w.active, current)
	for _, p := range removed {
		if err := w.m.Cancel(ctx, ports.Forward{Local: p, Remote: p}); err != nil {
			log.Printf("cancel  localhost:%d: %v", p, err)
			continue
		}
		delete(w.active, p)
		log.Printf("closed  localhost:%d", p)
	}
	for _, p := range added {
		if err := w.m.Forward(ctx, ports.Forward{Local: p, Remote: p}); err != nil {
			if !w.skipped[p] {
				log.Printf("skip    localhost:%d: %v", p, err)
			}
			w.skipped[p] = true
			continue
		}
		delete(w.skipped, p)
		w.active[p] = true
		log.Printf("forward http://localhost:%d -> %s:%d", p, w.host, p)
	}
	for p := range w.skipped {
		if !current[p] {
			delete(w.skipped, p)
		}
	}
}

func init() {
	watchCmd.Flags().DurationVar(&watchInterval, "interval", 2*time.Second, "how often to check the host for ports")
	watchCmd.Flags().IntVar(&watchMinPort, "min-port", 1024, "ignore ports below this number")
}
