package ssh

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/lwlee2608/beam/internal/ports"
)

var batchOpts = []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=10"}

func Upload(ctx context.Context, host, remotePath string, data []byte) error {
	args := slices.Concat(batchOpts, []string{"-o", "ControlMaster=no", "--", host, fmt.Sprintf("umask 077 && cat > '%s'", remotePath)})
	cmd := exec.CommandContext(ctx, "ssh", args...)
	cmd.Stdin = bytes.NewReader(data)
	return run(cmd)
}

type Master struct {
	host string
	dir  string
	sock string
	cmd  *exec.Cmd
	done chan struct{}
}

func StartMaster(ctx context.Context, host string) (*Master, error) {
	dir, err := os.MkdirTemp("", "beam-")
	if err != nil {
		return nil, err
	}
	m := &Master{host: host, dir: dir, sock: filepath.Join(dir, "ctl"), done: make(chan struct{})}
	m.cmd = exec.Command("ssh", "-M", "-N", "-S", m.sock,
		"-o", "ControlPersist=no",
		"-o", "ServerAliveInterval=15",
		"-o", "ServerAliveCountMax=3",
		"--", host)
	m.cmd.Stdin, m.cmd.Stdout, m.cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := m.cmd.Start(); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	go func() {
		m.cmd.Wait()
		close(m.done)
	}()

	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-m.done:
			m.Close()
			return nil, fmt.Errorf("ssh to %s failed", host)
		case <-ctx.Done():
			m.Close()
			return nil, ctx.Err()
		case <-tick.C:
			if _, err := m.ssh(ctx, "-O", "check", "--", host); err == nil {
				return m, nil
			}
		}
	}
}

func (m *Master) Done() <-chan struct{} {
	return m.done
}

func (m *Master) Close() {
	m.cmd.Process.Signal(syscall.SIGTERM)
	<-m.done
	os.RemoveAll(m.dir)
}

func (m *Master) Forward(ctx context.Context, f ports.Forward) error {
	_, err := m.ssh(ctx, "-O", "forward", "-L", spec(f), "--", m.host)
	return err
}

func (m *Master) Cancel(ctx context.Context, f ports.Forward) error {
	_, err := m.ssh(ctx, "-O", "cancel", "-L", spec(f), "--", m.host)
	return err
}

func (m *Master) Run(ctx context.Context, remoteCmd string) ([]byte, error) {
	return m.ssh(ctx, "--", m.host, remoteCmd)
}

func (m *Master) ssh(ctx context.Context, args ...string) ([]byte, error) {
	var stdout bytes.Buffer
	cmd := exec.CommandContext(ctx, "ssh", slices.Concat([]string{"-S", m.sock, "-o", "ControlMaster=no"}, batchOpts, args)...)
	cmd.Stdout = &stdout
	if err := run(cmd); err != nil {
		return nil, err
	}
	return stdout.Bytes(), nil
}

func spec(f ports.Forward) string {
	return fmt.Sprintf("localhost:%d:localhost:%d", f.Local, f.Remote)
}

func run(cmd *exec.Cmd) error {
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
		return err
	}
	return nil
}
