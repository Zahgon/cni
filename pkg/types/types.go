package types

import (
	"io"
	"net"
)

type IPNet net.IPNet

func ParseCIDR(s string) (*net.IPNet, error) { _ = "STUB: not implemented"; return nil, nil }

func (n IPNet) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (n *IPNet) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

type NetConf = PluginConf

type PluginConf struct {
	CNIVersion string `json:"cniVersion,omitempty"`

	Name         string          `json:"name,omitempty"`
	Type         string          `json:"type,omitempty"`
	Capabilities map[string]bool `json:"capabilities,omitempty"`
	IPAM         IPAM            `json:"ipam,omitempty"`
	DNS          DNS             `json:"dns,omitempty"`

	RawPrevResult map[string]interface{} `json:"prevResult,omitempty"`
	PrevResult    Result                 `json:"-"`

	ValidAttachments []GCAttachment `json:"cni.dev/valid-attachments,omitempty"`
}

type GCAttachment struct {
	ContainerID string `json:"containerID"`
	IfName      string `json:"ifname"`
}

func (n *PluginConf) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

type IPAM struct {
	Type string `json:"type,omitempty"`
}

func (i *IPAM) IsEmpty() bool { _ = "STUB: not implemented"; return false }

type NetConfList struct {
	CNIVersion string `json:"cniVersion,omitempty"`

	Name         string        `json:"name,omitempty"`
	DisableCheck bool          `json:"disableCheck,omitempty"`
	DisableGC    bool          `json:"disableGC,omitempty"`
	Plugins      []*PluginConf `json:"plugins,omitempty"`
}

type Result interface {
	Version() string

	GetAsVersion(version string) (Result, error)

	Print() error

	PrintTo(writer io.Writer) error
}

func PrintResult(result Result, version string) error { _ = "STUB: not implemented"; return nil }

type DNS struct {
	Nameservers []string `json:"nameservers,omitempty"`
	Domain      string   `json:"domain,omitempty"`
	Search      []string `json:"search,omitempty"`
	Options     []string `json:"options,omitempty"`
}

func (d *DNS) IsEmpty() bool { _ = "STUB: not implemented"; return false }

func (d *DNS) Copy() *DNS { _ = "STUB: not implemented"; return nil }

type Route struct {
	Dst      net.IPNet
	GW       net.IP
	MTU      int
	AdvMSS   int
	Priority int
	Table    *int
	Scope    *int
}

func (r *Route) String() string { _ = "STUB: not implemented"; return "" }

func (r *Route) Copy() *Route { _ = "STUB: not implemented"; return nil }

const (
	ErrUnknown uint = iota
	ErrIncompatibleCNIVersion
	ErrUnsupportedField
	ErrUnknownContainer
	ErrInvalidEnvironmentVariables
	ErrIOFailure
	ErrDecodingFailure
	ErrInvalidNetworkConfig
	ErrInvalidNetNS
	ErrTryAgainLater       uint = 11
	ErrPluginNotAvailable  uint = 50
	ErrLimitedConnectivity uint = 51
	ErrInternal            uint = 999
)

type Error struct {
	Code    uint   `json:"code"`
	Msg     string `json:"msg"`
	Details string `json:"details,omitempty"`
}

func NewError(code uint, msg, details string) *Error { _ = "STUB: not implemented"; return nil }

func (e *Error) Error() string { _ = "STUB: not implemented"; return "" }

func (e *Error) Print() error { _ = "STUB: not implemented"; return nil }

type route struct {
	Dst      IPNet  `json:"dst"`
	GW       net.IP `json:"gw,omitempty"`
	MTU      int    `json:"mtu,omitempty"`
	AdvMSS   int    `json:"advmss,omitempty"`
	Priority int    `json:"priority,omitempty"`
	Table    *int   `json:"table,omitempty"`
	Scope    *int   `json:"scope,omitempty"`
}

func (r *Route) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (r Route) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func prettyPrint(obj interface{}) error { _ = "STUB: not implemented"; return nil }
