package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	defaultDataDir   = "/data"
	manifestFileName = "manifest.json"
	mediaSubdirName  = "media"
)

var (
	dataDir      string
	manifestPath string
	mediaBasePath string
	dayStore     = make(map[string]DayEntry)
	storeMu      sync.RWMutex
)

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func ensureStorageDirs() error {
	if err := os.MkdirAll(mediaBasePath, 0o775); err != nil {
		return err
	}
	return os.MkdirAll(dataDir, 0o775)
}

func loadManifest() error {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var days []DayEntry
	if err := json.Unmarshal(raw, &days); err != nil {
		return err
	}

	storeMu.Lock()
	defer storeMu.Unlock()
	for _, day := range days {
		if day.ID == "" {
			continue
		}
		if day.Media == nil {
			day.Media = []MediaItem{}
		}
		dayStore[day.ID] = day
	}
	return nil
}

// reloadManifestFromDisk replaces in-memory state from PVC so multi-replica
// ListDays sees soft-hides / creates written by another pod.
func reloadManifestFromDisk() error {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var days []DayEntry
	if err := json.Unmarshal(raw, &days); err != nil {
		return err
	}

	next := make(map[string]DayEntry, len(days))
	for _, day := range days {
		if day.ID == "" {
			continue
		}
		if day.Media == nil {
			day.Media = []MediaItem{}
		}
		next[day.ID] = day
	}

	storeMu.Lock()
	dayStore = next
	storeMu.Unlock()
	return nil
}

var (
	persistMu sync.Mutex
)

func persistManifest() error {
	persistMu.Lock()
	defer persistMu.Unlock()

	storeMu.RLock()
	days := make([]DayEntry, 0, len(dayStore))
	for _, day := range dayStore {
		days = append(days, day)
	}
	storeMu.RUnlock()

	payload, err := json.MarshalIndent(days, "", "  ")
	if err != nil {
		return err
	}

	tmpPath := manifestPath + ".tmp." + fmt.Sprintf("%d", time.Now().UnixNano())
	if err := os.WriteFile(tmpPath, payload, 0o664); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, manifestPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func mediaFilePath(mediaID, ext string) string {
	return filepath.Join(mediaBasePath, mediaID+ext)
}

func removeMediaFile(mediaID, ext string) {
	_ = os.Remove(mediaFilePath(mediaID, ext))
}

func Initialize() error {
	dataDir = envOrDefault("SURFING_DATA_DIR", defaultDataDir)
	mediaBasePath = filepath.Join(dataDir, mediaSubdirName)
	manifestPath = filepath.Join(dataDir, manifestFileName)

	initObjectStore()

	if err := ensureStorageDirs(); err != nil {
		return err
	}

	if err := loadManifest(); err != nil {
		log.Warnf("Storage: could not load manifest %s: %v", manifestPath, err)
	}

	if err := loadSpaces(); err != nil {
		log.Warnf("Storage: could not load spaces: %v", err)
	}

	if err := ensureDefaultSpaces(); err != nil {
		log.Warnf("Storage: ensure default spaces failed: %v", err)
	}

	if err := loadShares(); err != nil {
		log.Warnf("Storage: could not load shares: %v", err)
	}

	if err := initAuth(); err != nil {
		return err
	}

	if err := initActivityStore(dataDir); err != nil {
		log.Warnf("Storage: activity store: %v", err)
	}

	preloadDir := envOrDefault("SURFING_PRELOAD_DIR", filepath.Join(dataDir, "preload"))
	if seeded, err := PreloadDaysFromDir(preloadDir); err != nil {
		log.Warnf("Storage: preload from %s failed: %v", preloadDir, err)
	} else if seeded > 0 {
		log.Infof("Storage: preloaded %d media file(s) from %s", seeded, preloadDir)
		_ = ensureDefaultSpaces()
	}

	log.Infof(
		"Storage: ready data_dir=%s media=%s manifest=%s days=%d spaces=%d",
		dataDir,
		mediaBasePath,
		manifestPath,
		dayCount(),
		spaceCount(),
	)
	// Drop leftover multi-GB originals when derived/ already serves the gallery.
	reclaimScaledOriginals()
	// Pod restarts drop in-flight ffmpeg workers; re-queue anything still pending/running.
	resumePendingTranscodes()
	return nil
}

func spaceCount() int {
	spaceMu.RLock()
	defer spaceMu.RUnlock()
	return len(spaceStore)
}

func dayCount() int {
	storeMu.RLock()
	defer storeMu.RUnlock()
	return len(dayStore)
}
