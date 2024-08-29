package db

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCacheLevelDB(t *testing.T) {
	dbDir, err := os.MkdirTemp("", "leveldb")
	require.NoError(t, err, "MkdirTemp failed")

	dbSrc, err := NewGoLevelDB("leveldb", dbDir)
	require.NoError(t, err, "NewGoLevelDB failed")

	dbImp, err := NewCacheDB(dbSrc, 100)
	require.NoError(t, err, "NewCacheDB failed")

	err = dbImp.Close()
	require.NoError(t, err, "Close failed")
}

func newTestLevelCacheDB() (*CacheDB, error) {
	dbDir, err := os.MkdirTemp("", "leveldb")
	if err != nil {
		return nil, err
	}
	dbSrc, err := NewGoLevelDB("leveldb", dbDir)
	if err != nil {
		return nil, err
	}

	c, err := NewCacheDB(dbSrc, 100)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func TestCacheLevelDBSetSync(t *testing.T) {
	dbImp, err := newTestLevelCacheDB()
	require.NoError(t, err, "newTestLevelCacheDB")

	testQuery := []struct {
		key   []byte
		value []byte
	}{
		{key: []byte("1"), value: []byte("value-1")},
		{key: []byte("a"), value: []byte("value-a")},
		{key: []byte("1-a"), value: []byte("value-1-a")},
	}

	for i, query := range testQuery {
		err = dbImp.SetSync(query.key, query.value)
		require.NoError(t, err)

		value, err := dbImp.Get(query.key)
		require.NoError(t, err)

		assert.Equal(t, query.value, value, fmt.Sprintf("No.%v", i))
	}

	err = dbImp.Close()
	require.NoError(t, err, "Close db")

}

func TestCacheLevelDBSetAsync(t *testing.T) {
	dbImp, err := newTestLevelCacheDB()
	require.NoError(t, err, "newTestLevelCacheDB")

	testQuery := []struct {
		key   []byte
		value []byte
	}{
		{key: []byte("1"), value: []byte("value-1")},
		{key: []byte("a"), value: []byte("value-a")},
		{key: []byte("1-a"), value: []byte("value-1-a")},
	}

	for i, query := range testQuery {
		err = dbImp.Set(query.key, query.value)
		require.NoError(t, err, fmt.Sprintf("No.%v set", i))

		time.Sleep(100 * time.Millisecond) // notice!!! Wait to setting

		value, err := dbImp.Get(query.key)
		require.NoError(t, err, fmt.Sprintf("No.%v get", i))
		assert.Equal(t, query.value, value, fmt.Sprintf("No.%v", i))
	}

	err = dbImp.Close()
	require.NoError(t, err, "Close db")
}

func TestCacheLevelDBNewBatch(t *testing.T) {
	dbImp, err := newTestLevelCacheDB()
	require.NoError(t, err, "newTestLevelCacheDB failed")

	b := dbImp.NewBatch()
	err = b.Close()
	require.NoError(t, err, "NewBatch failed")

	err = dbImp.Close()
	require.NoError(t, err, "Close db")
}

func TestCacheLevelDBBatchWriteSync(t *testing.T) {
	dbImp, err := newTestLevelCacheDB()
	require.NoError(t, err, "newTestLevelCacheDB failed")

	testQuery := []struct {
		key   []byte
		value []byte
	}{
		{key: []byte("1"), value: []byte("value-1")},
		{key: []byte("a"), value: []byte("value-a")},
		{key: []byte("1-a"), value: []byte("value-1-a")},
	}

	// Bactch write sync
	b := dbImp.NewBatch()
	for i, query := range testQuery {
		err = b.Set(query.key, query.value)
		require.NoError(t, err, fmt.Sprintf("No.%v", i))
	}
	err = b.WriteSync()
	require.NoError(t, err, "WriteSync failed")

	// Search
	for i, query := range testQuery {
		value, err := dbImp.Get(query.key)
		require.NoError(t, err, fmt.Sprintf("No.%v get", i))

		assert.Equal(t, query.value, value, fmt.Sprintf("No.%v", i))
	}

	err = dbImp.Close()
	require.NoError(t, err, "Close db")
}

func TestCacheLevelDBBatchWriteAsync(t *testing.T) {
	dbImp, err := newTestLevelCacheDB()
	require.NoError(t, err, "newTestLevelCacheDB failed")

	testQuery := []struct {
		key   []byte
		value []byte
	}{
		{key: []byte("1"), value: []byte("value-1")},
		{key: []byte("a"), value: []byte("value-a")},
		{key: []byte("1-a"), value: []byte("value-1-a")},
	}

	// Bactch write sync
	b := dbImp.NewBatch()
	for i, query := range testQuery {
		err = b.Set(query.key, query.value)
		require.NoError(t, err, fmt.Sprintf("No.%v", i))
	}
	err = b.Write()
	require.NoError(t, err, "WriteSync failed")

	// Wait to writing
	time.Sleep(100 * time.Millisecond)

	// Search
	for i, query := range testQuery {
		value, err := dbImp.Get(query.key)
		require.NoError(t, err, fmt.Sprintf("No.%v get", i))

		assert.Equal(t, query.value, value, fmt.Sprintf("No.%v", i))
	}

	err = dbImp.Close()
	require.NoError(t, err, "Close db")
}
