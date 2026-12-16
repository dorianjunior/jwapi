package helpers

import (
	"path/filepath"

	"github.com/dgraph-io/badger/v3"
)

var db *badger.DB

func DBInit(dir string) error {
	path := filepath.Join(dir, "db")
	if err := Mkdir(path); err != nil {
		return err
	}
	opts := badger.DefaultOptions(path).WithLogger(nil).WithSyncWrites(true).WithBlockCacheSize(16 << 20)
	var err error
	db, err = badger.Open(opts)
	return err
}
func DBClose() error { return db.Close() }

func Get(key string) []byte {
	var value []byte
	_ = db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte(key))
		if err != nil {
			return err
		}
		value, err = item.ValueCopy(nil)
		return err
	})
	return value
}

func Set(key string, value []byte) error {
	return db.Update(func(txn *badger.Txn) error { return txn.Set([]byte(key), value) })
}
