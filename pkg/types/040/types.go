package types040

import (
	"io"
	"net"

	"github.com/containernetworking/cni/pkg/types"
	types020 "github.com/containernetworking/cni/pkg/types/020"
	convert "github.com/containernetworking/cni/pkg/types/internal"
)

const ImplementedSpecVersion string = "0.4.0"

var supportedVersions = []string{"0.3.0", "0.3.1", ImplementedSpecVersion}

func init() {

	convert.RegisterConverter("0.1.0", supportedVersions, convertFrom02x)
	convert.RegisterConverter("0.2.0", supportedVersions, convertFrom02x)
	convert.RegisterConverter("0.3.0", supportedVersions, convertInternal)
	convert.RegisterConverter("0.3.1", supportedVersions, convertInternal)

	convert.RegisterConverter("0.4.0", []string{"0.3.0", "0.3.1"}, convertInternal)
	convert.RegisterConverter("0.4.0", []string{"0.1.0", "0.2.0"}, convertTo02x)
	convert.RegisterConverter("0.3.1", []string{"0.1.0", "0.2.0"}, convertTo02x)
	convert.RegisterConverter("0.3.0", []string{"0.1.0", "0.2.0"}, convertTo02x)

	convert.RegisterCreator(supportedVersions, NewResult)
}

func NewResult(data []byte) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func GetResult(r types.Result) (*Result, error) { _ = "STUB: not implemented"; return nil, nil }

func NewResultFromResult(result types.Result) (*Result, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type Result struct {
	CNIVersion string         `json:"cniVersion,omitempty"`
	Interfaces []*Interface   `json:"interfaces,omitempty"`
	IPs        []*IPConfig    `json:"ips,omitempty"`
	Routes     []*types.Route `json:"routes,omitempty"`
	DNS        types.DNS      `json:"dns,omitempty"`
}

func convert020IPConfig(from *types020.IPConfig, ipVersion string) *IPConfig {
	_ = "STUB: not implemented"
	return nil
}

func convertFrom02x(from types.Result, toVersion string) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func convertInternal(from types.Result, toVersion string) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func convertTo02x(from types.Result, toVersion string) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func (r *Result) Version() string { _ = "STUB: not implemented"; return "" }

func (r *Result) GetAsVersion(version string) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func (r *Result) Print() error { _ = "STUB: not implemented"; return nil }

func (r *Result) PrintTo(writer io.Writer) error { _ = "STUB: not implemented"; return nil }

type Interface struct {
	Name    string `json:"name"`
	Mac     string `json:"mac,omitempty"`
	Sandbox string `json:"sandbox,omitempty"`
}

func (i *Interface) String() string { _ = "STUB: not implemented"; return "" }

func (i *Interface) Copy() *Interface { _ = "STUB: not implemented"; return nil }

func Int(v int) *int { _ = "STUB: not implemented"; return nil }

type IPConfig struct {
	Version string

	Interface *int
	Address   net.IPNet
	Gateway   net.IP
}

func (i *IPConfig) String() string { _ = "STUB: not implemented"; return "" }

func (i *IPConfig) Copy() *IPConfig { _ = "STUB: not implemented"; return nil }

type ipConfig struct {
	Version   string      `json:"version"`
	Interface *int        `json:"interface,omitempty"`
	Address   types.IPNet `json:"address"`
	Gateway   net.IP      `json:"gateway,omitempty"`
}

func (c *IPConfig) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (c *IPConfig) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }
