package invoke

import (
	"context"

	"github.com/containernetworking/cni/pkg/types"
)

func delegateCommon(delegatePlugin string, exec Exec) (string, Exec, error) {
	_ = "STUB: not implemented"
	return "", *new(Exec), nil
}

func DelegateAdd(ctx context.Context, delegatePlugin string, netconf []byte, exec Exec) (types.Result, error) {
	_ = "STUB: not implemented"
	return *new(types.Result), nil
}

func DelegateCheck(ctx context.Context, delegatePlugin string, netconf []byte, exec Exec) error {
	_ = "STUB: not implemented"
	return nil
}

func delegateNoResult(ctx context.Context, delegatePlugin string, netconf []byte, exec Exec, verb string) error {
	_ = "STUB: not implemented"
	return nil
}

func DelegateDel(ctx context.Context, delegatePlugin string, netconf []byte, exec Exec) error {
	_ = "STUB: not implemented"
	return nil
}

func DelegateStatus(ctx context.Context, delegatePlugin string, netconf []byte, exec Exec) error {
	_ = "STUB: not implemented"
	return nil
}

func DelegateGC(ctx context.Context, delegatePlugin string, netconf []byte, exec Exec) error {
	_ = "STUB: not implemented"
	return nil
}

func delegateArgs(action string) *DelegateArgs { _ = "STUB: not implemented"; return nil }
