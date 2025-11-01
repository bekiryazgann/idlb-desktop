package db

import (
	"bytes"

	"github.com/dgraph-io/badger/v4"
)

func AddProgramPath(path string) error {
	key := []byte("program_paths:" + path)
	return instance.Update(func(txn *badger.Txn) error {
		return txn.Set(key, []byte("1"))
	})
}

func GetProgramPaths() []string {
	var paths []string
	prefix := []byte("program_paths:")

	instance.View(func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			item := it.Item()
			k := item.Key()
			// Key'den "program_paths:" kısmını çıkar
			path := bytes.TrimPrefix(k, prefix)
			paths = append(paths, string(path))
		}
		return nil
	})
	return paths
}
