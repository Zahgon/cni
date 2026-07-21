package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

var gcCmd = &cobra.Command{
	Use:   "gc <network-name> <netns>",
	Short: "Garbage collect network interfaces",
	Long: `Garbage collect network interfaces.
This command will clean up unused network interfaces in the specified network namespace.`,
	Args: cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		netconf, _, err := setupRuntimeConfig(cmd, args)
		if err != nil {
			return err
		}

		cninet := getCNIConfig()

		return cninet.GCNetworkList(context.TODO(), netconf, nil)
	},
}

func init() {
	rootCmd.AddCommand(gcCmd)
}
