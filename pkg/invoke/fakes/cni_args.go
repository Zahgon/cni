package fakes

type CNIArgs struct {
	AsEnvCall struct {
		Returns struct {
			Env []string
		}
	}
}

func (a *CNIArgs) AsEnv() []string { _ = "STUB: not implemented"; return nil }
