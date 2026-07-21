package invoke

import (
	"context"
	"io"
)

type RawExec struct {
	Stderr io.Writer
}

func (e *RawExec) ExecPlugin(ctx context.Context, pluginPath string, stdinData []byte, environ []string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (e *RawExec) pluginErr(err error, stdout, stderr []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (e *RawExec) FindInPath(plugin string, paths []string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
