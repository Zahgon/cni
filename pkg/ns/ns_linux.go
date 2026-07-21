package ns

import (
	"github.com/vishvananda/netns"

	"github.com/containernetworking/cni/pkg/types"
)

func getCurrentNS() (netns.NsHandle, error) {
	_ = "STUB: not implemented"
	return *new(netns.NsHandle), nil
}

func CheckNetNS(nsPath string) (bool, *types.Error) { _ = "STUB: not implemented"; return false, nil }
