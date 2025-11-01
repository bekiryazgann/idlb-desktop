package file

import (
	"fmt"
	"os"
	"path/filepath"
)

func DeleteFile(path string) error {
	if path == "" {
		return fmt.Errorf("path empty")
	}

	if len(path) < 8 || filepath.VolumeName(path) == path {
		return fmt.Errorf("path seems unsafe: %s", path)
	}

	err := OverwriteAndRemove(path)
	if err != nil {
		return err
	}
	return os.RemoveAll(path)
}

func OverwriteAndRemove(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}
	size := info.Size()

	buf := make([]byte, 65536) // zeros
	var written int64 = 0
	for written < size {
		toWrite := size - written
		if toWrite > int64(len(buf)) {
			toWrite = int64(len(buf))
		}
		n, err := f.Write(buf[:toWrite])
		if err != nil {
			return err
		}
		written += int64(n)
	}

	f.Sync()
	f.Close()
	return os.Remove(path)
}
