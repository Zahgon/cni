package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

var delCmd = &cobra.Command{
	Use:   "del <network-name> <netns>",
	Short: "Delete network interface from a network namespace",
	Long: `Delete network interface from a network namespace.
This command will remove the network interface from the specified network namespace.`,
	Args: cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		netconf, rt, err := setupRuntimeConfig(cmd, args)
		if err != nil {
			return err
		}

		cninet := getCNIConfig()
		return cninet.DelNetworkList(context.TODO(), netconf, rt)
	},
}

func init() {
	rootCmd.AddCommand(delCmd)
}
