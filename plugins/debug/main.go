package main

import (
	"io"

	bv "github.com/containernetworking/plugins/pkg/utils/buildversion"

	"github.com/containernetworking/cni/pkg/skel"
	"github.com/containernetworking/cni/pkg/types"
	type100 "github.com/containernetworking/cni/pkg/types/100"
	"github.com/containernetworking/cni/pkg/version"
)

type NetConf struct {
	types.NetConf
	CNIOutput  string     `json:"cniOutput,omitempty"`
	AddHooks   [][]string `json:"addHooks,omitempty"`
	DelHooks   [][]string `json:"delHooks,omitempty"`
	CheckHooks [][]string `json:"checkHooks,omitempty"`
}

func main() {
	skel.PluginMain(cmdAdd, cmdCheck, cmdDel, version.All, bv.BuildString("none"))
}

func outputCmdArgs(fp io.Writer, args *skel.CmdArgs) { _ = "STUB: not implemented"; return }

func parseConf(data []byte) (*NetConf, error) { _ = "STUB: not implemented"; return nil, nil }

func getResult(netConf *NetConf) *type100.Result { _ = "STUB: not implemented"; return nil }

func executeHooks(netnsName string, hooks [][]string) { _ = "STUB: not implemented"; return }

func cmdAdd(args *skel.CmdArgs) error { _ = "STUB: not implemented"; return nil }

func cmdDel(args *skel.CmdArgs) error { _ = "STUB: not implemented"; return nil }

func cmdCheck(args *skel.CmdArgs) error { _ = "STUB: not implemented"; return nil }
