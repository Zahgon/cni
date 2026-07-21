package utils

import (
	"regexp"

	"github.com/containernetworking/cni/pkg/types"
)

const (
	cniValidNameChars = `[a-zA-Z0-9][a-zA-Z0-9_.\-]`

	maxInterfaceNameLength = 15
)

var cniReg = regexp.MustCompile(`^` + cniValidNameChars + `*$`)

func ValidateContainerID(containerID string) *types.Error { _ = "STUB: not implemented"; return nil }

func ValidateNetworkName(networkName string) *types.Error { _ = "STUB: not implemented"; return nil }

func ValidateInterfaceName(ifName string) *types.Error { _ = "STUB: not implemented"; return nil }
