package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

var checkCmd = &cobra.Command{
	Use:   "check <network-name> <netns>",
	Short: "Check network interface in a network namespace",
	Long: `Check network interface in a network namespace.
This command will check if the network interface is properly configured in the specified network namespace.`,
	Args: cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		netconf, rt, err := setupRuntimeConfig(cmd, args)
		if err != nil {
			return err
		}

		cninet := getCNIConfig()
		return cninet.CheckNetworkList(context.TODO(), netconf, rt)
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
}
