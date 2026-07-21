package legacy_examples

type ExampleRuntime struct {
	Example
	NetConfs []string
}

type exampleNetConfTemplate struct {
	conf   string
	result string
}

var netConfTemplates = map[string]exampleNetConfTemplate{
	"unversioned": {
		conf: `{
	"name": "default",
	"type": "noop",
	"debugFile": "%s"
}`,
		result: `{
	"ip4": {
		"ip": "1.2.3.30/24",
		"gateway": "1.2.3.1",
		"routes": [
			{
				"dst": "15.5.6.0/24",
				"gw": "15.5.6.8"
			}
		]
	},
	"ip6": {
		"ip": "abcd:1234:ffff::cdde/64",
		"gateway": "abcd:1234:ffff::1",
		"routes": [
			{
				"dst": "1111:dddd::/80",
				"gw": "1111:dddd::aaaa"
			}
		]
	},
	"dns":{}
}`,
	},
	"0.1.0": {
		conf: `{
	"cniVersion": "0.1.0",
	"name": "default",
	"type": "noop",
	"debugFile": "%s"
}`,
		result: `{
	"cniVersion": "0.1.0",
	"ip4": {
		"ip": "1.2.3.30/24",
		"gateway": "1.2.3.1",
		"routes": [
			{
				"dst": "15.5.6.0/24",
				"gw": "15.5.6.8"
			}
		]
	},
	"ip6": {
		"ip": "abcd:1234:ffff::cdde/64",
		"gateway": "abcd:1234:ffff::1",
		"routes": [
			{
				"dst": "1111:dddd::/80",
				"gw": "1111:dddd::aaaa"
			}
		]
	},
	"dns":{}
}`,
	},
}

func (e *ExampleRuntime) GenerateNetConf(name string) (*ExampleNetConf, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type ExampleNetConf struct {
	Config        string
	debugFilePath string
}

func (c *ExampleNetConf) Cleanup() { _ = "STUB: not implemented"; return }

var V010_Runtime = ExampleRuntime{
	NetConfs: []string{"unversioned", "0.1.0"},
	Example: Example{
		Name:          "example_invoker_v010",
		CNIRepoGitRef: "c0d34c69",
		PluginSource: `package main

import (
	"fmt"
	"io"
	"os"

	"github.com/containernetworking/cni/libcni"
)

func main(){
	code :=	exec()
	os.Exit(code)
}

func exec() int {
	confBytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Printf("could not read netconfig from stdin: %+v", err)
		return 1
	}

	netConf, err := libcni.ConfFromBytes(confBytes)
	if err != nil {
		fmt.Printf("could not parse netconfig: %+v", err)
		return 1
	}
	fmt.Printf("Parsed network configuration: %+v\n", netConf.Network)

	if len(os.Args) == 1 {
		fmt.Printf("Expect CNI plugin paths in argv")
		return 1
	}

	runtimeConf := &libcni.RuntimeConf{
		ContainerID: "some-container-id",
		NetNS:       "/some/netns/path",
		IfName:      "eth0",
	}

	cniConfig := &libcni.CNIConfig{Path: os.Args[1:]}

	result, err := cniConfig.AddNetwork(netConf, runtimeConf)
	if err != nil {
		fmt.Printf("AddNetwork failed: %+v", err)
		return 2
	}
	fmt.Printf("AddNetwork result: %+v", result)

	// Validate expected results
	const expectedIP4 string = "1.2.3.30/24"
	if result.IP4.IP.String() != expectedIP4 {
		fmt.Printf("Expected IPv4 address %q, got %q", expectedIP4, result.IP4.IP.String())
		return 3
	}
	const expectedIP6 string = "abcd:1234:ffff::cdde/64"
	if result.IP6.IP.String() != expectedIP6 {
		fmt.Printf("Expected IPv6 address %q, got %q", expectedIP6, result.IP6.IP.String())
		return 4
	}

	err = cniConfig.DelNetwork(netConf, runtimeConf)
	if err != nil {
		fmt.Printf("DelNetwork failed: %v", err)
		return 5
	}

	return 0
}
`,
	},
}
