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
	if _, err := f.Write(img); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	if err := exec.Command(opener, f.Name()).Start(); err != nil {
		return fmt.Errorf("%s: %w", opener, err)
	}
	return nil
}
