package main

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/lwlee2608/beam/internal/clipboard"
	"github.com/lwlee2608/beam/internal/ssh"
	"github.com/lwlee2608/beam/internal/viewer"
)

var clipNoOpen bool

var clipCmd = &cobra.Command{
	Use:   "clip <host>",
	Short: "Send the clipboard image to the host and put its remote path in the clipboard",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		img, err := clipboard.ReadPNG(ctx)
		if err != nil {
			return err
		}
		path := fmt.Sprintf("/tmp/beam-%d.png", time.Now().UnixNano())
		if err := ssh.Upload(ctx, args[0], path, img); err != nil {
			return err
		}
		if err := clipboard.WriteText(ctx, path); err != nil {
			return err
		}
		fmt.Println(path)
		if !clipNoOpen {
			if err := viewer.OpenPNG(img); err != nil {
				fmt.Fprintf(os.Stderr, "open image: %v\n", err)
			}
		}
		return nil
	},
}

func init() {
	clipCmd.Flags().BoolVar(&clipNoOpen, "no-open", false, "do not open the image on the local machine")
}
