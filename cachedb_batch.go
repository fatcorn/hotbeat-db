package db

import "log/slog"

type cacheDBBatch struct {
	db    *CacheDB
	batch Batch
}

var _ Batch = (*cacheDBBatch)(nil)

func newCacheDBBatch(db *CacheDB) *cacheDBBatch {
	return &cacheDBBatch{
		db:    db,
		batch: db.dbHandler.NewBatch(),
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
	// TODO: Reduce goroutine number. Context?
	go func() {
		err := b.WriteSync()
		if err != nil {
			slog.Error("Async Batch error", "err", err)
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
