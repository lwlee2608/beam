package main

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/lwlee2608/beam/internal/clipboard"
	"github.com/lwlee2608/beam/internal/ssh"
)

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
		return nil
	},
}
