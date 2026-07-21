package version

import (
	"github.com/containernetworking/cni/pkg/types"
)

func Current() string { _ = "STUB: not implemented"; return "" }

var (
	Legacy = PluginSupports("0.1.0", "0.2.0")
	All    = PluginSupports("0.1.0", "0.2.0", "0.3.0", "0.3.1", "0.4.0", "1.0.0", "1.1.0")
)

func VersionsStartingFrom(minVer string) PluginInfo {
	_ = "STUB: not implemented"
	return *new(PluginInfo)
}

func NewResult(version string, resultBytes []byte) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func ParsePrevResult(conf *types.PluginConf) error { _ = "STUB: not implemented"; return nil }
