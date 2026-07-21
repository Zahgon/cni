package types020

import (
	"io"
	"net"

	"github.com/containernetworking/cni/pkg/types"
	convert "github.com/containernetworking/cni/pkg/types/internal"
)

const ImplementedSpecVersion string = "0.2.0"

var supportedVersions = []string{"", "0.1.0", ImplementedSpecVersion}

func init() {
	convert.RegisterConverter("0.1.0", []string{ImplementedSpecVersion}, convertFrom010)
	convert.RegisterConverter(ImplementedSpecVersion, []string{"0.1.0"}, convertTo010)

	convert.RegisterCreator(supportedVersions, NewResult)
}

func NewResult(data []byte) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func GetResult(r types.Result) (*Result, error) { _ = "STUB: not implemented"; return nil, nil }

func convertFrom010(from types.Result, toVersion string) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func convertTo010(from types.Result, toVersion string) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

type Result struct {
	CNIVersion string    `json:"cniVersion,omitempty"`
	IP4        *IPConfig `json:"ip4,omitempty"`
	IP6        *IPConfig `json:"ip6,omitempty"`
	DNS        types.DNS `json:"dns,omitempty"`
}

func (r *Result) Version() string { _ = "STUB: not implemented"; return "" }

func (r *Result) GetAsVersion(version string) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func (r *Result) Print() error { _ = "STUB: not implemented"; return nil }

func (r *Result) PrintTo(writer io.Writer) error { _ = "STUB: not implemented"; return nil }

type IPConfig struct {
	IP      net.IPNet
	Gateway net.IP
	Routes  []types.Route
}

func (i *IPConfig) Copy() *IPConfig { _ = "STUB: not implemented"; return nil }

type ipConfig struct {
	IP      types.IPNet   `json:"ip"`
	Gateway net.IP        `json:"gateway,omitempty"`
	Routes  []types.Route `json:"routes,omitempty"`
}

func (c *IPConfig) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (c *IPConfig) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }
