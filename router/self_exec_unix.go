//go:build !windows

package router

import (
	"os"
	"syscall"
)

func execSelfBinary(exePath string) error {
	args := append([]string(nil), os.Args...)
	if len(args) == 0 {
		args = []string{exePath}
	} else {
		args[0] = exePath
	}
	return syscall.Exec(exePath, args, os.Environ())
}
