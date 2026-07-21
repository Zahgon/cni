package fakes

import "github.com/containernetworking/cni/pkg/version"

type VersionDecoder struct {
	DecodeCall struct {
		Received struct {
			JSONBytes []byte
		}
		Returns struct {
			PluginInfo version.PluginInfo
			Error      error
		}
	}
}

func (e *VersionDecoder) Decode(jsonData []byte) (version.PluginInfo, error) {
	_ = "STUB: not implemented"
	return *new(version.PluginInfo), nil
}
