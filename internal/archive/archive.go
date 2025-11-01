package archive

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	yekazip "github.com/yeka/zip"
)

func CreateZip(srcDir, password string) (string, error) {
	if password == "" {
		return "", fmt.Errorf("password empty")
	}
	if srcDir == "" {
		return "", fmt.Errorf("srcDir empty")
	}
	// %APPDATA%\idlb yolunu hazırla
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return "", fmt.Errorf("APPDATA is empty")
	}
	destDir := filepath.Join(appdata, "idlb", "archive")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir destDir: %w", err)
	}

	// Çıkış dosya adı
	ts := time.Now().Format("20060102-150405")
	destZip := filepath.Join(destDir, fmt.Sprintf("archive-%s.zip", ts))

	// ZIP oluştur
	out, err := os.OpenFile(destZip, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", fmt.Errorf("open dest: %w", err)
	}
	defer out.Close()

	zw := yekazip.NewWriter(out)
	defer func() {
		_ = zw.Close()
	}()

	srcDir = filepath.Clean(srcDir)
	rootInfo, err := os.Stat(srcDir)
	if err != nil {
		return "", fmt.Errorf("stat srcDir: %w", err)
	}
	if !rootInfo.IsDir() {
		return "", fmt.Errorf("srcDir is not a directory")
	}

	// Walk: dizin yapısını koruyarak her dosyayı şifreli ekle
	err = filepath.Walk(srcDir, func(path string, info os.FileInfo, wErr error) error {
		if wErr != nil {
			return wErr
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel) // ZIP içerisinde forward slash

		if info.IsDir() {
			// Klasör girdisi (opsiyonel ama iyi olur)
			if rel == "." {
				return nil
			}
			_, err := zw.Create(rel + "/")
			return err
		}

		// Dosya: şifreli entry aç
		wr, err := zw.Encrypt(rel, password, yekazip.AES256Encryption)
		if err != nil {
			return fmt.Errorf("encrypt header for %s: %w", rel, err)
		}

		// İçeriği kopyala
		in, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("open %s: %w", path, err)
		}
		defer in.Close()

		if _, err := io.Copy(wr, in); err != nil {
			return fmt.Errorf("copy %s: %w", path, err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	// ZIP'i kapat ve flush et
	if err := zw.Close(); err != nil {
		return "", fmt.Errorf("zip close: %w", err)
	}
	if err := out.Sync(); err != nil {
		return "", fmt.Errorf("sync: %w", err)
	}

	return destZip, nil
}
