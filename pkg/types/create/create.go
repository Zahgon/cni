package create

import (
	"github.com/containernetworking/cni/pkg/types"
	_ "github.com/containernetworking/cni/pkg/types/020"
	_ "github.com/containernetworking/cni/pkg/types/040"
	_ "github.com/containernetworking/cni/pkg/types/100"
)

func DecodeVersion(jsonBytes []byte) (string, error) { _ = "STUB: not implemented"; return "", nil }

func Create(version string, bytes []byte) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func CreateFromBytes(bytes []byte) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}
