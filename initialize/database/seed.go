package database

import (
	"io"
	"log"
	"os"
	"path/filepath"

	"sun-panel/lib/cmn"
)

// copyFile 使用同目录临时文件 + Sync + 原子重命名拷贝文件，避免中途失败留下半截损坏的目标文件
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".seed-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmp, in); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		// file
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		return copyFile(p, target)
	})
}

// EnsureSeedUploads copies <seedDir>/uploads to ./uploads when uploads is missing OR effectively empty.
// We treat a directory with only ".gitkeep" as empty. This avoids a common pitfall where
// systemd ExecStartPre creates uploads/ and prevents seeding.
func EnsureSeedUploads(seedDirs ...string) {
	seedBase := "seed"
	for _, d := range seedDirs {
		if d != "" {
			seedBase = d
			break
		}
	}
	seed := filepath.Join(seedBase, "uploads")
	if ok, _ := cmn.PathExists(seed); !ok {
		return
	}

	// If uploads doesn't exist, seed it.
	if ok, _ := cmn.PathExists("uploads"); !ok {
		if err := copyDir(seed, "uploads"); err != nil {
			log.Println("seed uploads copy failed:", err)
		}
		return
	}

	// uploads exists: if it's empty (or only .gitkeep), seed it.
	entries, err := os.ReadDir("uploads")
	if err != nil {
		return
	}
	meaningful := 0
	for _, e := range entries {
		name := e.Name()
		if name == ".gitkeep" {
			continue
		}
		meaningful++
		break
	}
	if meaningful == 0 {
		// Copy without deleting; just fill in.
		if err := copyDir(seed, "uploads"); err != nil {
			log.Println("seed uploads copy failed:", err)
		}
	}
}
