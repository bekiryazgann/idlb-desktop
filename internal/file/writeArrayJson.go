package file

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// WriteArrayJSON yazılan veriyi JSON'a çevirir ve destPath'e atomik olarak yazar.
// arr: []string, []int, []struct{...} gibi herhangi bir slice olabilir.
// pretty: true ise indentli (insan okunur), false ise kompakt JSON yazar.
func WriteArrayJSON(arr any, destPath string, pretty bool) error {
	if arr == nil {
		return fmt.Errorf("arr is nil")
	}

	// JSON'a çevir
	var (
		data []byte
		err  error
	)
	if pretty {
		data, err = json.MarshalIndent(arr, "", "  ")
	} else {
		data, err = json.Marshal(arr)
	}
	if err != nil {
		return fmt.Errorf("json marshal: %w", err)
	}
	// sonda newline hoş olur
	data = append(data, '\n')

	// Dizinleri oluştur
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}

	// Atomik yazım: tmp -> rename
	tmp := destPath + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open tmp: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("write tmp: %w", err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("sync tmp: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("close tmp: %w", err)
	}

	if err := os.Rename(tmp, destPath); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("rename: %w", err)
	}
	return nil
}
