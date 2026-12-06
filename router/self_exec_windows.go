//go:build windows

package router

import "errors"

func execSelfBinary(exePath string) error {
	return errors.New("in-place exec restart is not supported on windows")
}
