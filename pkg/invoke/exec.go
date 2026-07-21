package invoke

import (
	"context"
	"os"

	"github.com/containernetworking/cni/pkg/types"
	"github.com/containernetworking/cni/pkg/version"
)

type Exec interface {
	ExecPlugin(ctx context.Context, pluginPath string, stdinData []byte, environ []string) ([]byte, error)
	FindInPath(plugin string, paths []string) (string, error)
	Decode(jsonBytes []byte) (version.PluginInfo, error)
}

func fixupResultVersion(netconf, result []byte) (string, []byte, error) {
	_ = "STUB: not implemented"
	return "", nil, nil
}

func ExecPluginWithResult(ctx context.Context, pluginPath string, netconf []byte, args CNIArgs, exec Exec) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func ExecPluginWithoutResult(ctx context.Context, pluginPath string, netconf []byte, args CNIArgs, exec Exec) error {
	_ = "STUB: not implemented"
	return nil
}

func GetVersionInfo(ctx context.Context, pluginPath string, exec Exec) (version.PluginInfo, error) {
	_ = "STUB: not implemented"
	return *new(version.PluginInfo), nil
}

type DefaultExec struct {
	*RawExec
	version.PluginDecoder
}

var _ Exec = &DefaultExec{}

var defaultExec = &DefaultExec{
	RawExec: &RawExec{Stderr: os.Stderr},
}
