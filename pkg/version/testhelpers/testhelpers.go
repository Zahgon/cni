package testhelpers

import (
	"os/exec"
)

func run(cmd *exec.Cmd) error { _ = "STUB: not implemented"; return nil }

func goBuildEnviron() []string { _ = "STUB: not implemented"; return nil }

func buildGoProgram(modPath, outputFilePath string) error { _ = "STUB: not implemented"; return nil }

func modInit(path, name string) error { _ = "STUB: not implemented"; return nil }

func addLibcni(path, gitRef string) error { _ = "STUB: not implemented"; return nil }

func modTidy(path string) error { _ = "STUB: not implemented"; return nil }

func BuildAt(programSource []byte, gitRef string, outputFilePath string) error {
	_ = "STUB: not implemented"
	return nil
}
