package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"hwcloud/internal/config"
	"hwcloud/internal/fsutil"
)

type growTaskStatusCacheEntry struct {
	Date  string            `json:"date"`
	At    time.Time         `json:"at"`
	Tasks []trackedGrowTask `json:"tasks"`
}

var (
	growTaskStatusCacheMu     sync.Mutex
	growTaskStatusCache       map[string]growTaskStatusCacheEntry
	growTaskStatusCacheLoaded bool
	growTaskStatusLocation    = time.FixedZone("Asia/Shanghai", 8*60*60)
)

func growTaskStatusCachePath() string {
	return filepath.Join(config.Root(), "state", "grow_task_status_cache.json")
}

func loadGrowTaskStatusCacheLocked() {
	if growTaskStatusCacheLoaded {
		return
	}
	growTaskStatusCacheLoaded = true
	growTaskStatusCache = map[string]growTaskStatusCacheEntry{}
	data, err := os.ReadFile(growTaskStatusCachePath())
	if err != nil {
		return
	}
	var cache map[string]growTaskStatusCacheEntry
	if json.Unmarshal(data, &cache) == nil && cache != nil {
		growTaskStatusCache = cache
	}
}

func cachedGrowTaskStatus(id string) (growTaskStatusCacheEntry, bool) {
	growTaskStatusCacheMu.Lock()
	defer growTaskStatusCacheMu.Unlock()
	loadGrowTaskStatusCacheLocked()

	entry, ok := growTaskStatusCache[id]
	if !ok || entry.Date != time.Now().In(growTaskStatusLocation).Format("2006-01-02") {
		return growTaskStatusCacheEntry{}, false
	}
	return entry, true
}

func storeGrowTaskStatus(id string, tasks []trackedGrowTask) error {
	growTaskStatusCacheMu.Lock()
	defer growTaskStatusCacheMu.Unlock()
	loadGrowTaskStatusCacheLocked()

	now := time.Now().In(growTaskStatusLocation)
	growTaskStatusCache[id] = growTaskStatusCacheEntry{
		Date:  now.Format("2006-01-02"),
		At:    now,
		Tasks: tasks,
	}
	data, err := json.MarshalIndent(growTaskStatusCache, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(growTaskStatusCachePath(), data, 0o600)
}
