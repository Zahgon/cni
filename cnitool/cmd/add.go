package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <network-name> <netns>",
	Short: "Add network interface to a network namespace",
	Long: `Add network interface to a network namespace.
This command will create a new network interface and add it to the specified network namespace.`,
	Args: cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		netconf, rt, err := setupRuntimeConfig(cmd, args)
		if err != nil {
			return err
		}

		cninet := getCNIConfig()
		result, err := cninet.AddNetworkList(context.TODO(), netconf, rt)
		if err != nil {
			return err
		}

		if result != nil {
			_ = result.Print()
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
