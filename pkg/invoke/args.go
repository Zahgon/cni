package invoke

type CNIArgs interface {
	AsEnv() []string
}

type inherited struct{}

var inheritArgsFromEnv inherited

func (*inherited) AsEnv() []string { _ = "STUB: not implemented"; return nil }

func ArgsFromEnv() CNIArgs { _ = "STUB: not implemented"; return *new(CNIArgs) }

type Args struct {
	Command       string
	ContainerID   string
	NetNS         string
	PluginArgs    [][2]string
	PluginArgsStr string
	IfName        string
	Path          string
}

var _ CNIArgs = &Args{}

func (args *Args) AsEnv() []string { _ = "STUB: not implemented"; return nil }

func stringify(pluginArgs [][2]string) string { _ = "STUB: not implemented"; return "" }

var _ CNIArgs = &DelegateArgs{}

type DelegateArgs struct {
	Command string
}

func (d *DelegateArgs) AsEnv() []string { _ = "STUB: not implemented"; return nil }

func dedupEnv(env []string) []string { _ = "STUB: not implemented"; return nil }
