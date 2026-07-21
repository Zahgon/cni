package debug

import (
	"github.com/containernetworking/cni/pkg/skel"
)

const EmptyReportResultMessage = "set debug.ReportResult and call debug.WriteDebug() before calling this plugin"

type Debug struct {
	ReportResult         string
	ReportError          string
	ReportErrorCode      uint
	ReportStderr         string
	ReportVersionSupport []string
	ExitWithCode         int

	Command string

	CmdArgs skel.CmdArgs
}

type CmdLogEntry struct {
	Command string
	CmdArgs skel.CmdArgs
}

type CmdLog []CmdLogEntry

func ReadDebug(debugFilePath string) (*Debug, error) { _ = "STUB: not implemented"; return nil, nil }

func (debug *Debug) WriteDebug(debugFilePath string) error { _ = "STUB: not implemented"; return nil }

func WriteCommandLog(path string, entry CmdLogEntry) error { _ = "STUB: not implemented"; return nil }

func ReadCommandLog(path string) (CmdLog, error) {
	_ = "STUB: not implemented"
	return *new(CmdLog), nil
}
