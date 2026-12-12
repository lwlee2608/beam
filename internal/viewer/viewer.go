package viewer

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

func OpenPNG(img []byte) error {
	f, err := os.CreateTemp("", "beam-*.png")
	if err != nil {
		return err
	}
	_, err = f.Write(img)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(f.Name())
		return err
	}
	if runtime.GOOS == "darwin" {
		return openMac(f.Name())
	}
	cmd := exec.Command("xdg-open", f.Name())
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("xdg-open: %w", err)
	}
	return nil
}

// open alone can leave Preview behind other windows, so activate it explicitly.
func openMac(path string) error {
	for _, args := range [][]string{
		{"open", "-a", "Preview", path},
		{"osascript", "-e", `activate application "Preview"`},
	} {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", args[0], err)
		}
	}
	return nil
}
