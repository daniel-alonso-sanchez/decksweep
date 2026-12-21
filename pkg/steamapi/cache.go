package steamapi

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// TitleCache defines thread-safe storage for resolved AppID names.
type TitleCache interface {
	Get(appID string) (string, bool)
	Set(appID string, name string) error
	Save() error
}

// JSONTitleCache is a file-backed cache of Steam game titles.
type JSONTitleCache struct {
	mu       sync.RWMutex
	filePath string
	titles   map[string]string
}

// NewJSONTitleCache initializes a cache from the specified filePath.
func NewJSONTitleCache(filePath string) (*JSONTitleCache, error) {
	c := &JSONTitleCache{
		filePath: filePath,
		titles:   make(map[string]string),
	}

	if err := c.load(); err != nil {
		// If file does not exist yet, it's fine; return empty cache
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load title cache: %w", err)
		}
	}

	return c, nil
}

func (c *JSONTitleCache) load() error {
	data, err := os.ReadFile(c.filePath)
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	return json.Unmarshal(data, &c.titles)
}

// Get retrieves an AppID's cached title.
func (c *JSONTitleCache) Get(appID string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	name, found := c.titles[appID]
	return name, found
}

// Set stores a title for an AppID in memory.
func (c *JSONTitleCache) Set(appID string, name string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.titles[appID] = name
	return nil
}

// Save writes the in-memory cache to the JSON file on disk atomically.
func (c *JSONTitleCache) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	data, err := json.MarshalIndent(c.titles, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal title cache: %w", err)
	}

	dir := filepath.Dir(c.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create cache dir: %w", err)
	}

	tmpFile, err := os.CreateTemp(dir, "appnames_*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpName := tmpFile.Name()

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("failed to write tmp cache file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("failed to close tmp cache file: %w", err)
	}

	if err := os.Rename(tmpName, c.filePath); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("failed to commit cache file: %w", err)
	}

	return nil
}
