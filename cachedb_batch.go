package db

import (
	"log/slog"
	"sync"
)

type cacheDBBatch struct {
	db    *CacheDB
	batch Batch
	wg    *sync.WaitGroup
}

var _ Batch = (*cacheDBBatch)(nil)

func newCacheDBBatch(db *CacheDB, wg *sync.WaitGroup) *cacheDBBatch {
	return &cacheDBBatch{
		db:    db,
		batch: db.dbHandler.NewBatch(),
		wg:    wg,
	}
}

// Set implements Batch.
func (b *cacheDBBatch) Set(key, value []byte) error {
	if b.batch == nil {
		return errBatchClosed
	}
	return b.batch.Set(key, value)
}

// Delete implements Batch.
func (b *cacheDBBatch) Delete(key []byte) error {
	if b.batch == nil {
		return errBatchClosed
	}

	return b.batch.Delete(key)
}

// Write implements Batch.
func (b *cacheDBBatch) Write() error {
	// add goroutine
	b.wg.Add(1)

	go func() {
		defer func() {
			b.wg.Done() // release goroutine
			b.close()   // close batch
		}()

		// check bacth working
		if b.batch == nil {
			slog.Error("CacheDB Batch Write", "err", errBatchClosed)
			return
		}

		// Write sync with database batch
		err := b.batch.WriteSync()
		if err != nil {
			slog.Error("CacheDB Batch Write", "err", err)
		}
	}()

	return nil
}

// WriteSync implements Batch.
func (b *cacheDBBatch) WriteSync() error {
	if b.batch == nil {
		return errBatchClosed
	}

	// Write sync with database batch
	err := b.batch.WriteSync()
	if err != nil {
		return err
	}
	return b.close()
}

// Close implements Batch.
// Writing data with goroutine, so should not close batch manually.
func (b *cacheDBBatch) Close() error {
	return nil
}

func (b *cacheDBBatch) close() error {
	if b.batch != nil {
		b.batch.Close()
		b.batch = nil
	}
	return nil
}
