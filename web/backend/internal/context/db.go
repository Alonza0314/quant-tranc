package context

import "fmt"

// DbIf is a key-value store of named buckets.
type DbIf interface {
	// Get returns nil, nil when the key does not exist
	Get(bucket, key string) ([]byte, error)
	Put(bucket, key string, value []byte) error
	Delete(bucket, key string) error
	// ForEach visits every key of the bucket in key order; value is only valid inside fn
	ForEach(bucket string, fn func(key string, value []byte) error) error
	Release() error
}

func newDb(dbType, dbPath string) (DbIf, error) {
	switch dbType {
	case "bbolt":
		return newBboltDb(dbPath)
	}
	return nil, fmt.Errorf("unsupported db type: %s", dbType)
}
