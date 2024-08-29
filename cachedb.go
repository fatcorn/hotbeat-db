package db

import (
	"log/slog"
	"sync"
)

const (
	DefaultCacheSize = 1000
)

type CacheDB struct {
	cacheSize int

	dbHandler DB            // leveldb,pebbledb
	cacheCh   chan *cache   // cache data and slowly wirte to disk
	quit      chan struct{} // quit channel

	wg *sync.WaitGroup // control batch goroutine
}

func NewCacheDB(dbHandler DB, cacheSize int) (*CacheDB, error) {
	// only use buffered channel
	if cacheSize == 0 {
		cacheSize = DefaultCacheSize
	}
	c := &CacheDB{
		cacheSize: cacheSize,
		dbHandler: dbHandler,
		cacheCh:   make(chan *cache, cacheSize),
		quit:      make(chan struct{}),
		wg:        &sync.WaitGroup{},
	}
	go c.loop()

	return c, nil
}

func (c *CacheDB) loop() {
	for {
		select {
		case <-c.quit:
			return

		case cacheData := <-c.cacheCh:
			if cacheData == nil {
				continue
			}

			// write to disk
			err := c.dbHandler.SetSync(cacheData.Key, cacheData.Value)
			if err != nil {
				slog.Error("SetSync failed", "key", cacheData.Key, "value", cacheData.Value)
			}
		}
	}
}

// Get implements DB.
func (c *CacheDB) Get(key []byte) ([]byte, error) {
	return c.dbHandler.Get(key)
}

// Has implements DB.
func (c *CacheDB) Has(key []byte) (bool, error) {
	return c.dbHandler.Has(key)
}

// Set implements DB.
func (c *CacheDB) Set(key []byte, value []byte) error {
	// write to buffered channel, and avoid too much goroutine
	c.cacheCh <- newCache(key, value)
	return nil
}

// SetSync implements DB.
func (c *CacheDB) SetSync(key []byte, value []byte) error {
	return c.dbHandler.SetSync(key, value)
}

// Delete implements DB.
func (c *CacheDB) Delete(key []byte) error {
	return c.dbHandler.Delete(key)
}

// DeleteSync implements DB.
func (c *CacheDB) DeleteSync(key []byte) error {
	return c.dbHandler.DeleteSync(key)
}

// Iterator implements DB.
func (c *CacheDB) Iterator(start, end []byte) (Iterator, error) {
	return c.dbHandler.Iterator(start, end)
}

// ReverseIterator implements DB.
func (c *CacheDB) ReverseIterator(start, end []byte) (Iterator, error) {
	return c.dbHandler.ReverseIterator(start, end)
}

// Close implements DB.
func (c *CacheDB) Close() error {
	c.quit <- struct{}{}

	close(c.cacheCh)
	close(c.quit)

	c.wg.Wait() // Check batch goroutine done

	return c.dbHandler.Close()
}

// NewBatch implements DB.
func (c *CacheDB) NewBatch() Batch {
	return newCacheDBBatch(c, c.wg)
}

// Print implements DB.
func (c *CacheDB) Print() error {
	return c.dbHandler.Print()
}

// Stats implements DB.
func (c *CacheDB) Stats() map[string]string {
	return c.dbHandler.Stats()
}

// Compact implements DB.
func (c *CacheDB) Compact(start, end []byte) error {
	return c.dbHandler.Compact(start, end)
}

// cache
type cache struct {
	Key   []byte
	Value []byte
}

func newCache(key, value []byte) *cache {
	return &cache{Key: key, Value: value}
}
