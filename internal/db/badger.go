package db

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/dgraph-io/badger/v4"
)

var (
	instance *badger.DB
	once     sync.Once
)

func Open() (*badger.DB, error) {
	var err error
	once.Do(func() {
		appdata := os.Getenv("APPDATA")
		dir := filepath.Join(appdata, "IDLB", "db")
		_ = os.MkdirAll(dir, 0755)

		opts := badger.DefaultOptions(dir).WithLogger(nil)
		db, e := badger.Open(opts)
		if e != nil {
			err = e
			return
		}
		instance = db
	})
	return instance, err
}

func DB() *badger.DB {
	return instance
}

func Close() error {
	if instance != nil {
		defer func() { instance = nil; once = sync.Once{} }()
		return instance.Close()
	}
	return nil
}
