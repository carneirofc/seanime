package filecache

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/goccy/go-json"
	"github.com/samber/lo"
)

// CacheStore represents a single-process, file-based, key/value cache store.
//
// Values are kept as the JSON they were stored with, so a read decodes one entry and a save
// copies bytes instead of encoding the whole bucket again.
type CacheStore struct {
	filePath string
	mu       sync.Mutex
	data     map[string]*cacheItem // Items are never modified once stored
	version  uint64                // Incremented on every change to data

	saveMu       sync.Mutex // Held while writing the file, acquired before mu
	savedVersion uint64     // Version of data the file holds
}

// Bucket represents a cache bucket with a name and TTL.
type Bucket struct {
	name string
	ttl  time.Duration
}

type PermanentBucket struct {
	name string
}

func NewBucket(name string, ttl time.Duration) Bucket {
	return Bucket{name: name, ttl: ttl}
}

func (b *Bucket) Name() string {
	return b.name
}

func NewPermanentBucket(name string) PermanentBucket {
	return PermanentBucket{name: name}
}

func (b *PermanentBucket) Name() string {
	return b.name
}

// Cacher represents a single-process, file-based, key/value cache.
type Cacher struct {
	dir    string
	stores map[string]*CacheStore
	mu     sync.Mutex
}

type cacheItem struct {
	Value      json.RawMessage `json:"value"`
	Expiration *time.Time      `json:"expiration,omitempty"`
	UpdatedAt  *time.Time      `json:"updated_at,omitempty"`
}

func (i *cacheItem) expired() bool {
	return i.Expiration != nil && time.Now().After(*i.Expiration)
}

// NewCacher creates a new instance of Cacher.
func NewCacher(dir string) (*Cacher, error) {
	// Check if the directory exists
	_, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(dir, os.ModePerm); err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	return &Cacher{
		stores: make(map[string]*CacheStore),
		dir:    dir,
	}, nil
}

// Close closes all the cache stores.
func (c *Cacher) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, store := range c.stores {
		if err := store.saveToFile(); err != nil {
			return err
		}
	}
	return nil
}

func (c *Cacher) Clear() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stores = make(map[string]*CacheStore)
	return nil
}

// getStore returns a cache store for the given bucket name and TTL.
func (c *Cacher) getStore(name string) (*CacheStore, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	store, ok := c.stores[name]
	if !ok {
		store = &CacheStore{
			filePath: filepath.Join(c.dir, name+".cache"),
			data:     make(map[string]*cacheItem),
		}
		if err := store.loadFromFile(); err != nil {
			return nil, err
		}
		c.stores[name] = store
	}
	return store, nil
}

// Set sets the value for the given key in the given bucket.
func (c *Cacher) Set(bucket Bucket, key string, value interface{}) error {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return err
	}
	var expiration *time.Time
	if bucket.ttl > 0 {
		expiration = lo.ToPtr(time.Now().Add(bucket.ttl))
	}
	return store.set(key, value, &cacheItem{Expiration: expiration})
}

func Range[T any](c *Cacher, bucket Bucket, f func(key string, value T) bool) error {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return err
	}
	store.mu.Lock()
	err = func() error {
		defer store.mu.Unlock()
		for key, item := range store.data {
			if item.expired() {
				store.remove(key)
				continue
			}
			var out T
			if err := json.Unmarshal(item.Value, &out); err != nil {
				return err
			}
			if !f(key, out) {
				break
			}
		}
		return nil
	}()
	if err != nil {
		return err
	}

	return store.saveToFile()
}

// Get retrieves the value for the given key from the given bucket.
func (c *Cacher) Get(bucket Bucket, key string, out interface{}) (bool, error) {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return false, err
	}
	store.mu.Lock()
	item, ok := store.data[key]
	expired := ok && item.expired()
	if expired {
		store.remove(key)
	}
	store.mu.Unlock()
	if expired {
		_ = store.saveToFile() // Ignore errors here
	}
	if !ok || expired {
		return false, nil
	}
	return true, json.Unmarshal(item.Value, out)
}

func GetAll[T any](c *Cacher, bucket Bucket) (map[string]T, error) {
	data := make(map[string]T)
	err := Range(c, bucket, func(key string, value T) bool {
		data[key] = value
		return true
	})
	if err != nil {
		return nil, err
	}

	return data, nil
}

// Delete deletes the value for the given key from the given bucket.
func (c *Cacher) Delete(bucket Bucket, key string) error {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return err
	}
	store.mu.Lock()
	store.remove(key)
	store.mu.Unlock()
	return store.saveToFile()
}

func DeleteIf[T any](c *Cacher, bucket Bucket, cond func(key string, value T) bool) error {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return err
	}
	store.mu.Lock()
	err = func() error {
		defer store.mu.Unlock()
		for key, item := range store.data {
			var out T
			if err := json.Unmarshal(item.Value, &out); err != nil {
				return err
			}
			if cond(key, out) {
				store.remove(key)
			}
		}
		return nil
	}()
	if err != nil {
		return err
	}

	return store.saveToFile()
}

// Empty empties the given bucket.
func (c *Cacher) Empty(bucket Bucket) error {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return err
	}
	store.mu.Lock()
	store.data = make(map[string]*cacheItem)
	store.version++
	store.mu.Unlock()
	return store.saveToFile()
}

// Remove removes the given bucket.
func (c *Cacher) Remove(bucketName string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.stores[bucketName]; ok {
		delete(c.stores, bucketName)
	}

	_ = os.Remove(filepath.Join(c.dir, bucketName+".cache"))

	return nil
}

//////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// SetPerm sets the value for the given key in the permanent bucket (no expiration).
func (c *Cacher) SetPerm(bucket PermanentBucket, key string, value interface{}) error {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return err
	}
	return store.set(key, value, &cacheItem{UpdatedAt: new(time.Now())}) // No expiration
}

// GetPerm retrieves the value for the given key from the permanent bucket (ignores expiration).
func (c *Cacher) GetPerm(bucket PermanentBucket, key string, out interface{}) (bool, error) {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return false, err
	}
	item, ok := store.get(key)
	if !ok {
		return false, nil
	}
	return true, json.Unmarshal(item.Value, out)
}

// GetPermFresh retrieves the value for the given key only when it exists and was
// last written within maxAge. It returns found=false for a missing entry or one
// older than maxAge (a maxAge <= 0 disables the age check, matching GetPerm).
// This lets callers serve a recent permanent entry without contacting the source.
func (c *Cacher) GetPermFresh(bucket PermanentBucket, key string, out interface{}, maxAge time.Duration) (bool, error) {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return false, err
	}
	item, ok := store.get(key)
	if !ok {
		return false, nil
	}
	if maxAge > 0 {
		if item.UpdatedAt == nil || time.Since(*item.UpdatedAt) > maxAge {
			return false, nil
		}
	}
	return true, json.Unmarshal(item.Value, out)
}

// DeletePerm deletes the value for the given key from the permanent bucket.
func (c *Cacher) DeletePerm(bucket PermanentBucket, key string) error {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return err
	}
	store.mu.Lock()
	store.remove(key)
	store.mu.Unlock()
	return store.saveToFile()
}

// CountPerm returns how many entries the permanent bucket holds.
//
// Callers enforcing a size limit used to load and unmarshal the whole bucket with GetAll just to
// take its length, on every write.
func (c *Cacher) CountPerm(bucket PermanentBucket) (int, error) {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return 0, err
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	return len(store.data), nil
}

// DeletePermOldest deletes the oldest value from the permanent bucket.
func (c *Cacher) DeletePermOldest(bucket PermanentBucket) error {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return err
	}
	store.mu.Lock()
	oldestKey := ""
	oldestTime := time.Now()
	for key, item := range store.data {
		updatedAt := time.Time{} // Default to 0 time
		if item.UpdatedAt != nil {
			updatedAt = *item.UpdatedAt
		}
		if updatedAt.Before(oldestTime) {
			oldestKey = key
			oldestTime = updatedAt
		}
	}
	store.remove(oldestKey)
	store.mu.Unlock()
	return store.saveToFile()
}

// EmptyPerm empties the permanent bucket.
func (c *Cacher) EmptyPerm(bucket PermanentBucket) error {
	store, err := c.getStore(bucket.name)
	if err != nil {
		return err
	}
	store.mu.Lock()
	store.data = make(map[string]*cacheItem)
	store.version++
	store.mu.Unlock()
	return store.saveToFile()
}

// RemovePerm calls Remove.
func (c *Cacher) RemovePerm(bucketName string) error {
	return c.Remove(bucketName)
}

//////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func (cs *CacheStore) loadFromFile() error {
	file, err := os.Open(cs.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // File does not exist, so nothing to load
		}
		return fmt.Errorf("filecache: failed to open cache file: %w", err)
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(&cs.data); err != nil {
		// If decode fails (empty or corrupted file), initialize with empty data
		cs.data = make(map[string]*cacheItem)
		return nil
	}

	for key, item := range cs.data {
		if item == nil {
			delete(cs.data, key)
		} else if len(item.Value) == 0 {
			item.Value = json.RawMessage("null")
		}
	}

	return nil
}

// get returns the item stored under key.
func (cs *CacheStore) get(key string) (*cacheItem, bool) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	item, ok := cs.data[key]
	return item, ok
}

// set encodes value into item, stores it under key and saves the file.
func (cs *CacheStore) set(key string, value interface{}, item *cacheItem) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("filecache: failed to encode cache data: %w", err)
	}
	item.Value = encoded

	cs.mu.Lock()
	cs.data[key] = item
	cs.version++
	cs.mu.Unlock()
	return cs.saveToFile()
}

// remove deletes key from the store. The caller holds mu and saves the file afterwards.
func (cs *CacheStore) remove(key string) {
	if _, ok := cs.data[key]; ok {
		delete(cs.data, key)
		cs.version++
	}
}

// saveToFile writes the store to its file and returns once the changes made before the call are
// on disk. It does nothing when the file is up to date, which includes the case where a
// concurrent call already wrote them. The caller must not hold mu.
func (cs *CacheStore) saveToFile() error {
	cs.saveMu.Lock()
	defer cs.saveMu.Unlock()

	cs.mu.Lock()
	version := cs.version
	if version == cs.savedVersion {
		cs.mu.Unlock()
		return nil
	}
	data := maps.Clone(cs.data)
	cs.mu.Unlock()

	if err := writeCacheFile(cs.filePath, data); err != nil {
		return err
	}
	cs.savedVersion = version
	return nil
}

// writeCacheFile replaces the file at path in one step, so a crash or a full disk during the write
// leaves the previous cache instead of a truncated file that would be discarded on the next load.
func writeCacheFile(path string, data map[string]*cacheItem) (err error) {
	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("filecache: failed to create cache file: %w", err)
	}
	defer func() {
		if err != nil {
			_ = file.Close()
			_ = os.Remove(file.Name())
		}
	}()

	w := bufio.NewWriterSize(file, 64*1024)
	if err := encodeCacheItems(w, data); err != nil {
		return fmt.Errorf("filecache: failed to encode cache data: %w", err)
	}
	if err := w.Flush(); err != nil {
		return fmt.Errorf("filecache: failed to write cache file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("filecache: failed to write cache file: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("filecache: failed to replace cache file: %w", err)
	}
	return nil
}

// encodeCacheItems writes data as a JSON object of cacheItem, copying the values as they are.
func encodeCacheItems(w *bufio.Writer, data map[string]*cacheItem) error {
	// Write errors are sticky in bufio.Writer and reported by Flush.
	_ = w.WriteByte('{')
	first := true
	for key, item := range data {
		if !first {
			_ = w.WriteByte(',')
		}
		first = false

		encodedKey, err := json.Marshal(key)
		if err != nil {
			return err
		}
		_, _ = w.Write(encodedKey)
		_, _ = w.WriteString(`:{"value":`)
		_, _ = w.Write(item.Value)
		for _, field := range []struct {
			name string
			at   *time.Time
		}{{"expiration", item.Expiration}, {"updated_at", item.UpdatedAt}} {
			if field.at == nil {
				continue
			}
			encoded, err := json.Marshal(field.at)
			if err != nil {
				return err
			}
			_, _ = w.WriteString(`,"` + field.name + `":`)
			_, _ = w.Write(encoded)
		}
		_ = w.WriteByte('}')
	}
	_, _ = w.WriteString("}\n")
	return nil
}

//////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// RemoveAllBy removes all files in the cache directory that match the given filter.
func (c *Cacher) RemoveAllBy(filter func(filename string) bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return err
	}

	for _, e := range entries {
		if !e.IsDir() {
			if !strings.HasSuffix(e.Name(), ".cache") {
				continue
			}
			if filter(e.Name()) {
				if err := os.Remove(filepath.Join(c.dir, e.Name())); err != nil {
					return err
				}
				// Evict the matching in-memory store so stale entries aren't
				// served after the backing file is removed.
				delete(c.stores, strings.TrimSuffix(e.Name(), ".cache"))
			}
		}
	}
	return nil
}

//func (c *Cacher) RemoveAllBy(filter func(filename string) bool) error {
//	c.mu.Lock()
//	defer c.mu.Unlock()
//
//	err := filepath.WalkDir(c.dir, func(_ string, e os.DirEntry, err error) error {
//		if err != nil {
//			return err
//		}
//		if !e.IsDir() {
//			if !strings.HasSuffix(e.Name(), ".cache") {
//				return nil
//			}
//			if filter(e.Name()) {
//				_ = os.Remove(filepath.Join(c.dir, e.Name()))
//			}
//		}
//		return nil
//	})
//
//	c.stores = make(map[string]*CacheStore)
//	return err
//}

// ClearMediastreamVideoFiles clears all mediastream video file caches.
func (c *Cacher) ClearMediastreamVideoFiles() error {
	c.mu.Lock()

	// Remove the contents of the directory
	files, err := os.ReadDir(filepath.Join(c.dir, "videofiles"))
	if err != nil {
		c.mu.Unlock()
		return nil
	}
	for _, file := range files {
		_ = os.RemoveAll(filepath.Join(c.dir, "videofiles", file.Name()))
	}
	c.mu.Unlock()

	err = c.RemoveAllBy(func(filename string) bool {
		return strings.HasPrefix(filename, "mediastream")
	})

	c.mu.Lock()
	c.stores = make(map[string]*CacheStore)
	c.mu.Unlock()
	return err
}

// TrimMediastreamVideoFiles clears all mediastream video file caches if the number of files exceeds the given limit.
func (c *Cacher) TrimMediastreamVideoFiles() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Remove the contents of the "videofiles" cache directory
	files, err := os.ReadDir(filepath.Join(c.dir, "videofiles"))
	if err != nil {
		return nil
	}

	// If the number of files exceeds 10, remove all files
	if len(files) > 10 {
		for _, file := range files {
			_ = os.RemoveAll(filepath.Join(c.dir, "videofiles", file.Name()))
		}
	}

	c.stores = make(map[string]*CacheStore)
	return err
}

func (c *Cacher) GetMediastreamVideoFilesTotalSize() (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, err := os.Stat(filepath.Join(c.dir, "videofiles"))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}

	var totalSize int64
	err = filepath.Walk(filepath.Join(c.dir, "videofiles"), func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			totalSize += info.Size()
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("filecache: failed to walk the cache directory: %w", err)
	}

	return totalSize, nil
}

// GetTotalSize returns the total size of all files in the cache directory that match the given filter.
// The size is in bytes.
func (c *Cacher) GetTotalSize() (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var totalSize int64
	err := filepath.Walk(c.dir, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			totalSize += info.Size()
		}
		return nil
	})

	if err != nil {
		return 0, fmt.Errorf("filecache: failed to walk the cache directory: %w", err)
	}

	return totalSize, nil
}
