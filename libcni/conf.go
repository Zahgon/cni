package libcni

type NotFoundError struct {
	Dir  string
	Name string
}

func (e NotFoundError) Error() string { _ = "STUB: not implemented"; return "" }

type NoConfigsFoundError struct {
	Dir string
}

func (e NoConfigsFoundError) Error() string { _ = "STUB: not implemented"; return "" }

func NetworkPluginConfFromBytes(pluginConfBytes []byte) (*PluginConfig, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NetworkPluginConfsFromFiles(networkConfPath, networkName string) ([]*PluginConfig, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NetworkConfFromBytes(confBytes []byte) (*NetworkConfigList, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NetworkConfFromFile(filename string) (*NetworkConfigList, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func ConfFromBytes(bytes []byte) (*NetworkConfig, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func ConfFromFile(filename string) (*NetworkConfig, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func ConfListFromBytes(bytes []byte) (*NetworkConfigList, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func ConfListFromFile(filename string) (*NetworkConfigList, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func ConfFiles(dir string, extensions []string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func LoadConf(dir, name string) (*NetworkConfig, error) { _ = "STUB: not implemented"; return nil, nil }

func LoadConfList(dir, name string) (*NetworkConfigList, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func LoadNetworkConf(dir, name string) (*NetworkConfigList, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func InjectConf(original *PluginConfig, newValues map[string]interface{}) (*PluginConfig, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func ConfListFromConf(original *PluginConfig) (*NetworkConfigList, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
