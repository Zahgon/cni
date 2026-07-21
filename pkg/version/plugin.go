package version

import (
	"io"
)

type PluginInfo interface {
	SupportedVersions() []string

	Encode(io.Writer) error
}

type pluginInfo struct {
	CNIVersion_        string   `json:"cniVersion"`
	SupportedVersions_ []string `json:"supportedVersions,omitempty"`
}

var _ PluginInfo = &pluginInfo{}

func (p *pluginInfo) Encode(w io.Writer) error { _ = "STUB: not implemented"; return nil }

func (p *pluginInfo) SupportedVersions() []string { _ = "STUB: not implemented"; return nil }

func PluginSupports(supportedVersions ...string) PluginInfo {
	_ = "STUB: not implemented"
	return *new(PluginInfo)
}

type PluginDecoder struct{}

func (*PluginDecoder) Decode(jsonBytes []byte) (PluginInfo, error) {
	_ = "STUB: not implemented"
	return *new(PluginInfo), nil
}

func ParseVersion(version string) (int, int, int, error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}

func GreaterThanOrEqualTo(version, otherVersion string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func GreaterThan(version, otherVersion string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}
