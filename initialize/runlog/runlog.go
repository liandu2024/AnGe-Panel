package runlog

import (
	"os"
	"path/filepath"
	"sun-panel/global"
	"sun-panel/lib/cmn"

	"go.uber.org/zap"
)

func InitRunlog(runmode string, filePath string) (*zap.SugaredLogger, error) {
	var level zap.AtomicLevel
	if runmode == "debug" {
		level = zap.NewAtomicLevelAt(zap.DebugLevel)
	} else {
		level = global.LoggerLevel
	}

	if !global.LogToFile {
		return cmn.InitLoggerWithOptions("", level, false), nil
	}

	runtimePath := "./runtime/runlog"
	if err := os.MkdirAll(runtimePath, 0755); err != nil {
		return nil, err
	}

	logger := cmn.InitLoggerWithOptions(filepath.Join(runtimePath, filePath), level, true)
	return logger, nil
}
