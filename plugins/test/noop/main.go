package main

import (
	"github.com/containernetworking/cni/pkg/skel"
	"github.com/containernetworking/cni/pkg/types"
	"github.com/containernetworking/cni/pkg/version"
)

type NetConf struct {
	types.PluginConf
	DebugFile  string `json:"debugFile"`
	CommandLog string `json:"commandLog"`
}

func loadConf(bytes []byte) (*NetConf, error) { _ = "STUB: not implemented"; return nil, nil }

func parseExtraArgs(args string) (map[string]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func getConfig(stdinData []byte, args string) (string, *NetConf, error) {
	_ = "STUB: not implemented"
	return "", nil, nil
}

func debugBehavior(args *skel.CmdArgs, command string) error { _ = "STUB: not implemented"; return nil }

func debugGetSupportedVersions(stdinData []byte) []string { _ = "STUB: not implemented"; return nil }

func cmdAdd(args *skel.CmdArgs) error { _ = "STUB: not implemented"; return nil }

func cmdCheck(args *skel.CmdArgs) error { _ = "STUB: not implemented"; return nil }

func cmdDel(args *skel.CmdArgs) error { _ = "STUB: not implemented"; return nil }

func cmdGC(args *skel.CmdArgs) error { _ = "STUB: not implemented"; return nil }

func cmdStatus(args *skel.CmdArgs) error { _ = "STUB: not implemented"; return nil }

func saveStdin() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func main() {

	stdinData, err := saveStdin()
	if err != nil {
		panic("test setup error: unable to read stdin: " + err.Error())
	}

	supportedVersions := debugGetSupportedVersions(stdinData)
	skel.PluginMainFuncs(skel.CNIFuncs{
		Add:    cmdAdd,
		Check:  cmdCheck,
		Del:    cmdDel,
		GC:     cmdGC,
		Status: cmdStatus,
	}, version.PluginSupports(supportedVersions...), "CNI noop plugin v0.7.0")
}
