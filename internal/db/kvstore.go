package db

import (
	"fmt"

	"github.com/dgraph-io/badger/v4"
)

func GetKv(key string) string {
	fullKey := []byte(fmt.Sprintf("kv:%s", key))
	var out []byte

	err := instance.View(func(txn *badger.Txn) error {
		item, e := txn.Get(fullKey)
		if e != nil {
			return e
		}
		val, e := item.ValueCopy(nil)
		if e != nil {
			return e
		}
		out = val
		return nil
	})

	if err == badger.ErrKeyNotFound {
		return ""
	}
	return string(out)
}

func SetKv(key, value string) error {
	fullKey := []byte(fmt.Sprintf("kv:%s", key))
	return instance.Update(func(txn *badger.Txn) error {
		return txn.Set(fullKey, []byte(value))
	})
}
