package main

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:          "beam",
	Short:        "Send clipboard images and forward ports to a remote host over SSH",
	SilenceUsage: true,
}

func init() {
	rootCmd.AddCommand(clipCmd, fwdCmd, watchCmd)
}
