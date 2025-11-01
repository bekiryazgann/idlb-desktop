package file

import (
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CopyFilesToTemp creates a temp folder under C:\IDLB and copies the provided files (and files found in provided dirs)
// into that folder without preserving directory structure (flat). Returns temp folder path.
func CopyFilesToTemp(paths []string) (string, error) {
	if len(paths) == 0 {
		return "", fmt.Errorf("paths empty")
	}

	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return "", fmt.Errorf("APPDATA is empty")
	}

	baseTemp := filepath.Join(appdata, "idlb", "temp")
	// Ensure base exists
	if err := os.MkdirAll(baseTemp, 0o755); err != nil {
		return "", err
	}

	// unique suffix
	now := time.Now().Format("20060102-150405")
	rnd := make([]byte, 4)
	_, _ = rand.Read(rnd)
	tmpName := fmt.Sprintf("temp-%s-%x", now, rnd[:2])
	tmpRoot := filepath.Join(baseTemp, tmpName)

	if err := os.MkdirAll(tmpRoot, 0o700); err != nil {
		return "", err
	}

	copied := 0
	defer func() {
		// if nothing copied, remove temp to avoid litter
		if copied == 0 {
			_ = os.RemoveAll(tmpRoot)
		}
	}()

	for _, p := range paths {
		p = filepath.Clean(p)
		info, err := os.Stat(p)
		if err != nil {
			// cleanup and return error
			_ = os.RemoveAll(tmpRoot)
			return "", err
		}

		if info.IsDir() {
			// walk directory recursively and copy files (flattened)
			err = filepath.Walk(p, func(fp string, fi os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if fi.IsDir() {
					return nil
				}
				destName := uniqueNameFlat(tmpRoot, filepath.Base(fp))
				destPath := filepath.Join(tmpRoot, destName)
				if err := copyFile(fp, destPath); err != nil {
					return err
				}
				copied++
				return nil
			})
			if err != nil {
				_ = os.RemoveAll(tmpRoot)
				return "", err
			}
		} else {
			// single file: copy flattened
			destName := uniqueNameFlat(tmpRoot, filepath.Base(p))
			destPath := filepath.Join(tmpRoot, destName)
			if err := copyFile(p, destPath); err != nil {
				_ = os.RemoveAll(tmpRoot)
				return "", err
			}
			copied++
		}
	}

	// success
	return tmpRoot, nil
}

// copyFile copies src -> dst (creates parent dirs if needed). Permissions set to 0600.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		_ = out.Close()
	}()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	if fi, err := in.Stat(); err == nil {
		// try to set similar mode but keep it secure
		_ = out.Chmod(fi.Mode() & 0o600)
	}
	return out.Sync()
}

// uniqueNameFlat returns a filename that doesn't collide in destDir by appending -1, -2, ...
func uniqueNameFlat(destDir, name string) string {
	base := name
	ext := filepath.Ext(name)
	nameOnly := strings.TrimSuffix(base, ext)
	dest := filepath.Join(destDir, base)
	i := 1
	for {
		if _, err := os.Stat(dest); os.IsNotExist(err) {
			return filepath.Base(dest)
		}
		newName := fmt.Sprintf("%s-%d%s", nameOnly, i, ext)
		dest = filepath.Join(destDir, newName)
		i++
		if i > 10000 {
			// fallback unique name
			return filepath.Base(fmt.Sprintf("%s-%d%s", nameOnly, time.Now().Unix(), ext))
		}
	}
}
