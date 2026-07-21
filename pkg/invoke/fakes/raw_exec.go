package fakes

import "context"

type RawExec struct {
	ExecPluginCall struct {
		Received struct {
			PluginPath string
			StdinData  []byte
			Environ    []string
		}
		Returns struct {
			ResultBytes []byte
			Error       error
		}
	}
	FindInPathCall struct {
		Received struct {
			Plugin string
			Paths  []string
		}
		Returns struct {
			Path  string
			Error error
		}
	}
}

func (e *RawExec) ExecPlugin(ctx context.Context, pluginPath string, stdinData []byte, environ []string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (e *RawExec) FindInPath(plugin string, paths []string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
