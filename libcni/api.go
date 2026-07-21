package libcni

import (
	"context"
	"fmt"

	"github.com/containernetworking/cni/pkg/invoke"
	"github.com/containernetworking/cni/pkg/types"
	"github.com/containernetworking/cni/pkg/version"
)

var (
	CacheDir = "/var/lib/cni"

	ErrorCheckNotSupp = fmt.Errorf("does not support the CHECK command")
)

const (
	CNICacheV1 = "cniCacheV1"
)

type RuntimeConf struct {
	ContainerID string
	NetNS       string
	IfName      string
	Args        [][2]string

	CapabilityArgs map[string]interface{}

	CacheDir string
}

type NetworkConfig = PluginConfig

type PluginConfig struct {
	Network *types.PluginConf
	Bytes   []byte
}

type NetworkConfigList struct {
	Name                   string
	CNIVersion             string
	DisableCheck           bool
	DisableGC              bool
	LoadOnlyInlinedPlugins bool
	Plugins                []*PluginConfig
	Bytes                  []byte
}

type NetworkAttachment struct {
	ContainerID    string
	Network        string
	IfName         string
	Config         []byte
	NetNS          string
	CniArgs        [][2]string
	CapabilityArgs map[string]interface{}
}

type GCArgs struct {
	ValidAttachments []types.GCAttachment
}

type CNI interface {
	AddNetworkList(ctx context.Context, net *NetworkConfigList, rt *RuntimeConf) (types.Result, error)
	CheckNetworkList(ctx context.Context, net *NetworkConfigList, rt *RuntimeConf) error
	DelNetworkList(ctx context.Context, net *NetworkConfigList, rt *RuntimeConf) error
	GetNetworkListCachedResult(net *NetworkConfigList, rt *RuntimeConf) (types.Result, error)
	GetNetworkListCachedConfig(net *NetworkConfigList, rt *RuntimeConf) ([]byte, *RuntimeConf, error)

	AddNetwork(ctx context.Context, net *PluginConfig, rt *RuntimeConf) (types.Result, error)
	CheckNetwork(ctx context.Context, net *PluginConfig, rt *RuntimeConf) error
	DelNetwork(ctx context.Context, net *PluginConfig, rt *RuntimeConf) error
	GetNetworkCachedResult(net *PluginConfig, rt *RuntimeConf) (types.Result, error)
	GetNetworkCachedConfig(net *PluginConfig, rt *RuntimeConf) ([]byte, *RuntimeConf, error)

	ValidateNetworkList(ctx context.Context, net *NetworkConfigList) ([]string, error)
	ValidateNetwork(ctx context.Context, net *PluginConfig) ([]string, error)

	GCNetworkList(ctx context.Context, net *NetworkConfigList, args *GCArgs) error
	GetStatusNetworkList(ctx context.Context, net *NetworkConfigList) error

	GetCachedAttachments(containerID string) ([]*NetworkAttachment, error)

	GetVersionInfo(ctx context.Context, pluginType string) (version.PluginInfo, error)
}

type CNIConfig struct {
	Path     []string
	exec     invoke.Exec
	cacheDir string
}

var _ CNI = &CNIConfig{}

func NewCNIConfig(path []string, exec invoke.Exec) *CNIConfig {
	_ = "STUB: not implemented"
	return nil
}

func NewCNIConfigWithCacheDir(path []string, cacheDir string, exec invoke.Exec) *CNIConfig {
	_ = "STUB: not implemented"
	return nil
}

func buildOneConfig(name, cniVersion string, orig *PluginConfig, prevResult types.Result, rt *RuntimeConf) (*PluginConfig, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func injectRuntimeConfig(orig *PluginConfig, rt *RuntimeConf) (*PluginConfig, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *CNIConfig) ensureExec() invoke.Exec { _ = "STUB: not implemented"; return *new(invoke.Exec) }

type cachedInfo struct {
	Kind           string                 `json:"kind"`
	ContainerID    string                 `json:"containerId"`
	Config         []byte                 `json:"config"`
	IfName         string                 `json:"ifName"`
	NetworkName    string                 `json:"networkName"`
	NetNS          string                 `json:"netns,omitempty"`
	CniArgs        [][2]string            `json:"cniArgs,omitempty"`
	CapabilityArgs map[string]interface{} `json:"capabilityArgs,omitempty"`
	RawResult      map[string]interface{} `json:"result,omitempty"`
	Result         types.Result           `json:"-"`
}

func (c *CNIConfig) getCacheDir(rt *RuntimeConf) string { _ = "STUB: not implemented"; return "" }

func (c *CNIConfig) getCacheFilePath(netName string, rt *RuntimeConf) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (c *CNIConfig) cacheAdd(result types.Result, config []byte, netName string, rt *RuntimeConf) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) cacheDel(netName string, rt *RuntimeConf) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) getCachedConfig(netName string, rt *RuntimeConf) ([]byte, *RuntimeConf, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (c *CNIConfig) getLegacyCachedResult(netName, cniVersion string, rt *RuntimeConf) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func (c *CNIConfig) getCachedResult(netName, cniVersion string, rt *RuntimeConf) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func (c *CNIConfig) GetNetworkListCachedResult(list *NetworkConfigList, rt *RuntimeConf) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func (c *CNIConfig) GetNetworkCachedResult(net *PluginConfig, rt *RuntimeConf) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func (c *CNIConfig) GetNetworkListCachedConfig(list *NetworkConfigList, rt *RuntimeConf) ([]byte, *RuntimeConf, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (c *CNIConfig) GetNetworkCachedConfig(net *PluginConfig, rt *RuntimeConf) ([]byte, *RuntimeConf, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (c *CNIConfig) GetCachedAttachments(containerID string) ([]*NetworkAttachment, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *CNIConfig) addNetwork(ctx context.Context, name, cniVersion string, net *PluginConfig, prevResult types.Result, rt *RuntimeConf) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func (c *CNIConfig) AddNetworkList(ctx context.Context, list *NetworkConfigList, rt *RuntimeConf) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func (c *CNIConfig) checkNetwork(ctx context.Context, name, cniVersion string, net *PluginConfig, prevResult types.Result, rt *RuntimeConf) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) CheckNetworkList(ctx context.Context, list *NetworkConfigList, rt *RuntimeConf) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) delNetwork(ctx context.Context, name, cniVersion string, net *PluginConfig, prevResult types.Result, rt *RuntimeConf) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) DelNetworkList(ctx context.Context, list *NetworkConfigList, rt *RuntimeConf) error {
	_ = "STUB: not implemented"
	return nil
}

func pluginDescription(net *types.PluginConf) string { _ = "STUB: not implemented"; return "" }

func (c *CNIConfig) AddNetwork(ctx context.Context, net *PluginConfig, rt *RuntimeConf) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func (c *CNIConfig) CheckNetwork(ctx context.Context, net *PluginConfig, rt *RuntimeConf) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) DelNetwork(ctx context.Context, net *PluginConfig, rt *RuntimeConf) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) ValidateNetworkList(ctx context.Context, list *NetworkConfigList) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *CNIConfig) ValidateNetwork(ctx context.Context, net *PluginConfig) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *CNIConfig) validatePlugin(ctx context.Context, pluginName, expectedVersion string) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) GetVersionInfo(ctx context.Context, pluginType string) (version.PluginInfo, error) {
	_ = "STUB: not implemented"
	return *new(version.PluginInfo), nil
}

func (c *CNIConfig) GCNetworkList(ctx context.Context, list *NetworkConfigList, args *GCArgs) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) gcNetwork(ctx context.Context, net *PluginConfig) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) GetStatusNetworkList(ctx context.Context, list *NetworkConfigList) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) getStatusNetwork(ctx context.Context, net *PluginConfig) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *CNIConfig) args(action string, rt *RuntimeConf) *invoke.Args {
	_ = "STUB: not implemented"
	return nil
}
