package version

type ErrorIncompatible struct {
	Config    string
	Supported []string
}

func (e *ErrorIncompatible) Details() string { _ = "STUB: not implemented"; return "" }

func (e *ErrorIncompatible) Error() string { _ = "STUB: not implemented"; return "" }

type Reconciler struct{}

func (r *Reconciler) Check(configVersion string, pluginInfo PluginInfo) *ErrorIncompatible {
	_ = "STUB: not implemented"
	return nil
}

func (*Reconciler) CheckRaw(configVersion string, supportedVersions []string) *ErrorIncompatible {
	_ = "STUB: not implemented"
	return nil
}
