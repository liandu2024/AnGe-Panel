package cmn

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRotatingFileWriter(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "runlog", "running.log")
	w, err := newRotatingFileWriter(logPath, 64)
	if err != nil {
		t.Fatalf("newRotatingFileWriter: %v", err)
	}
	defer func() {
		if w.file != nil {
			_ = w.file.Close()
		}
	}()

	chunk := strings.Repeat("A", 40) + "\n"
	if _, err := w.Write([]byte(chunk)); err != nil {
		t.Fatalf("write #1: %v", err)
	}
	if _, err := w.Write([]byte(chunk)); err != nil {
		t.Fatalf("write #2: %v", err)
	}
	if err := w.Sync(); err != nil {
		t.Fatalf("sync: %v", err)
	}

	curInfo, err := os.Stat(logPath)
	if err != nil {
		t.Fatalf("stat current log: %v", err)
	}
	bakInfo, err := os.Stat(logPath + ".1")
	if err != nil {
		t.Fatalf("expected rotated backup log .1 to exist: %v", err)
	}
	if curInfo.Size() != int64(len(chunk)) || bakInfo.Size() != int64(len(chunk)) {
		t.Fatalf("unexpected sizes after rotate: cur=%d bak=%d want=%d", curInfo.Size(), bakInfo.Size(), len(chunk))
	}
}
