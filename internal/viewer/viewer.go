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
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	cmd := exec.Command(opener, f.Name())
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%s: %w", opener, err)
	}
	return nil
}
