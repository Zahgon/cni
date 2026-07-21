package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status <network-name> <netns>",
	Short: "Get status of network interfaces",
	Long: `Get status of network interfaces.
This command will retrieve the status of network interfaces in the specified network namespace.`,
	Args: cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		netconf, _, err := setupRuntimeConfig(cmd, args)
		if err != nil {
			return err
		}

		cninet := getCNIConfig()
		return cninet.GetStatusNetworkList(context.TODO(), netconf)
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
