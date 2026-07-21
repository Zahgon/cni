package types100

import (
	"io"
	"net"

	"github.com/containernetworking/cni/pkg/types"
	types040 "github.com/containernetworking/cni/pkg/types/040"
	convert "github.com/containernetworking/cni/pkg/types/internal"
)

const ImplementedSpecVersion string = "1.1.0"

var supportedVersions = []string{"1.0.0", "1.1.0"}

func init() {

	convert.RegisterConverter("0.1.0", supportedVersions, convertFrom02x)
	convert.RegisterConverter("0.2.0", supportedVersions, convertFrom02x)
	convert.RegisterConverter("0.3.0", supportedVersions, convertFrom04x)
	convert.RegisterConverter("0.3.1", supportedVersions, convertFrom04x)
	convert.RegisterConverter("0.4.0", supportedVersions, convertFrom04x)
	convert.RegisterConverter("1.0.0", []string{"1.1.0"}, convertFrom100)

	convert.RegisterConverter("1.0.0", []string{"0.3.0", "0.3.1", "0.4.0"}, convertTo04x)
	convert.RegisterConverter("1.0.0", []string{"0.1.0", "0.2.0"}, convertTo02x)
	convert.RegisterConverter("1.1.0", []string{"0.3.0", "0.3.1", "0.4.0"}, convertTo04x)
	convert.RegisterConverter("1.1.0", []string{"0.1.0", "0.2.0"}, convertTo02x)
	convert.RegisterConverter("1.1.0", []string{"1.0.0"}, convertFrom100)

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

func (r *Result) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

//nolint:all

func convertFrom100(from types.Result, toVersion string) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func convertFrom02x(from types.Result, toVersion string) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func convertIPConfigFrom040(from *types040.IPConfig) *IPConfig {
	_ = "STUB: not implemented"
	return nil
}

func convertInterfaceFrom040(from *types040.Interface) *Interface {
	_ = "STUB: not implemented"
	return nil
}

func convertFrom04x(from types.Result, toVersion string) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func convertIPConfigTo040(from *IPConfig) *types040.IPConfig { _ = "STUB: not implemented"; return nil }

func convertInterfaceTo040(from *Interface) *types040.Interface {
	_ = "STUB: not implemented"
	return nil
}

func convertTo04x(from types.Result, toVersion string) (types.Result, error) {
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
	Name       string `json:"name"`
	Mac        string `json:"mac,omitempty"`
	Mtu        int    `json:"mtu,omitempty"`
	Sandbox    string `json:"sandbox,omitempty"`
	SocketPath string `json:"socketPath,omitempty"`
	PciID      string `json:"pciID,omitempty"`
}

func (i *Interface) String() string { _ = "STUB: not implemented"; return "" }

func (i *Interface) Copy() *Interface { _ = "STUB: not implemented"; return nil }

func Int(v int) *int { _ = "STUB: not implemented"; return nil }

type IPConfig struct {
	Interface *int
	Address   net.IPNet
	Gateway   net.IP
}

func (i *IPConfig) String() string { _ = "STUB: not implemented"; return "" }

func (i *IPConfig) Copy() *IPConfig { _ = "STUB: not implemented"; return nil }

type ipConfig struct {
	Interface *int        `json:"interface,omitempty"`
	Address   types.IPNet `json:"address"`
	Gateway   net.IP      `json:"gateway,omitempty"`
}

func (c *IPConfig) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (c *IPConfig) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }
