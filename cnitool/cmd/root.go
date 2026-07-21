package cmd

import (
	"github.com/spf13/cobra"

	"github.com/containernetworking/cni/libcni"
)

const (
	EnvCNIPath        = "CNI_PATH"
	EnvNetDir         = "NETCONFPATH"
	EnvCapabilityArgs = "CAP_ARGS"
	EnvCNIArgs        = "CNI_ARGS"
	EnvCNIIfname      = "CNI_IFNAME"

	DefaultNetDir = "/etc/cni/net.d"
)

var (
	netName string
	netNS   string
	ifName  string

	rootCmd = &cobra.Command{
		Use:   "cnitool",
		Short: "CNI Tool for managing network interfaces in a network namespace",
		Long: `CNI Tool is a simple program that executes a CNI configuration.
It will add, check, remove, gc, or get status of an interface in an already-created network namespace.`,
	}
)

func Execute() error { _ = "STUB: not implemented"; return nil }

func init() {

	rootCmd.PersistentFlags().StringVarP(&ifName, "ifname", "i", "", "Interface name (defaults to env var CNI_IFNAME or 'eth0')")
}

func parseArgs(args string) ([][2]string, error) { _ = "STUB: not implemented"; return nil, nil }

func setupRuntimeConfig(cmd *cobra.Command, args []string) (*libcni.NetworkConfigList, *libcni.RuntimeConf, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func getCNIConfig() *libcni.CNIConfig { _ = "STUB: not implemented"; return nil }
