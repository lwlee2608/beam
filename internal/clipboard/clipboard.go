package clipboard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

var ErrNoImage = errors.New("no image in clipboard")

type tools struct {
	readPNG   []string
	writeText []string
}

func detect() tools {
	switch {
	case runtime.GOOS == "darwin":
		return tools{
			readPNG:   []string{"pngpaste", "-"},
			writeText: []string{"pbcopy"},
		}
	case os.Getenv("WAYLAND_DISPLAY") != "":
		return tools{
			readPNG:   []string{"wl-paste", "--no-newline", "--type", "image/png"},
			writeText: []string{"wl-copy"},
		}
	default:
		return tools{
			readPNG:   []string{"xclip", "-selection", "clipboard", "-t", "image/png", "-o"},
			writeText: []string{"xclip", "-selection", "clipboard"},
		}
	}
}

func ReadPNG(ctx context.Context) ([]byte, error) {
	args := detect().readPNG
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("%s not found: install it to read the clipboard", args[0])
		}
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("%w: %s: %s", ErrNoImage, args[0], msg)
		}
		return nil, ErrNoImage
	}
	if stdout.Len() == 0 {
		return nil, ErrNoImage
	}
	return stdout.Bytes(), nil
}

func WriteText(ctx context.Context, text string) error {
	args := detect().writeText
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	return nil
}
