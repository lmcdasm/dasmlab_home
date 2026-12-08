package api

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	transcodeMu       sync.Mutex
	transcodeRunning  = map[string]bool{}
	transcodeSem      = make(chan struct{}, 1) // one heavy ffmpeg job at a time
	transcodeMinBytes = int64(400) << 20       // skip already-gallery-sized clips
)

func init() {
	if raw := strings.TrimSpace(os.Getenv("SURFING_TRANSCODE_MIN_MB")); raw != "" {
		if mb, err := strconv.ParseInt(raw, 10, 64); err == nil && mb > 0 {
			transcodeMinBytes = mb << 20
		}
	}
}

func autoTranscodeEnabled() bool {
	raw := strings.TrimSpace(os.Getenv("SURFING_AUTO_TRANSCODE"))
	if raw == "" {
		return true
	}
	switch strings.ToLower(raw) {
	case "0", "false", "no", "off":
		return false
	default:
		return true
	}
}

func ffmpegAvailable() bool {
	_, err := exec.LookPath("ffmpeg")
	return err == nil
}

func mediaDerivedObjectKey(dayID, mediaID string) string {
	return mediaObjectKeyPrefixed(dayID, mediaID, ".mp4", "derived")
}

func mediaJobKey(dayID, mediaID string) string {
	return dayID + "/" + mediaID
}

// enqueueServerTranscode scales oversized CDN videos after upload (async).
// Gallery keeps the camera original until derived lands, then switches URL and
// deletes the multi-GB original from R2 (storage reclaim).
// force=true bypasses SURFING_AUTO_TRANSCODE and the min-size gate (manual /transcode).
func enqueueServerTranscode(dayID, mediaID string, size int64, mediaType string) {
	enqueueServerTranscodeOpts(dayID, mediaID, size, mediaType, false)
}

func enqueueServerTranscodeOpts(dayID, mediaID string, size int64, mediaType string, force bool) {
	if !mediaObjectStore.Enabled() {
		return
	}
	if !force && !autoTranscodeEnabled() {
		return
	}
	if !strings.EqualFold(strings.TrimSpace(mediaType), "video") {
		return
	}
	// Camera .MOV (often HEVC) plays black in Chrome — always derive H.264 even when small.
	storeMu.RLock()
	day, idx, ok := findMediaLocked(dayID, mediaID)
	ext := ""
	if ok && idx >= 0 {
		ext = strings.ToLower(filepath.Ext(day.Media[idx].Filename))
		if ext == "" {
			ext = strings.ToLower(filepath.Ext(day.Media[idx].ObjectKey))
		}
	}
	storeMu.RUnlock()
	cameraMov := ext == ".mov" || ext == ".m4v"
	if !force && !cameraMov && size > 0 && size < transcodeMinBytes {
		return
	}
	if !ffmpegAvailable() {
		log.Warnf("Transcode: ffmpeg not installed — cannot scale day=%s media=%s", dayID, mediaID)
		return
	}

	key := mediaJobKey(dayID, mediaID)
	transcodeMu.Lock()
	if transcodeRunning[key] {
		transcodeMu.Unlock()
		return
	}
	transcodeRunning[key] = true
	transcodeMu.Unlock()

	setTranscodeStatus(dayID, mediaID, "pending")
	go func() {
		defer func() {
			transcodeMu.Lock()
			delete(transcodeRunning, key)
			transcodeMu.Unlock()
		}()
		transcodeSem <- struct{}{}
		defer func() { <-transcodeSem }()
		if err := runServerTranscode(dayID, mediaID); err != nil {
			log.Warnf("Transcode: failed day=%s media=%s: %v", dayID, mediaID, err)
			setTranscodeStatus(dayID, mediaID, "failed")
			return
		}
	}()
}

func setTranscodeStatus(dayID, mediaID, status string) {
	storeMu.Lock()
	day, idx, ok := findMediaLocked(dayID, mediaID)
	if !ok || idx < 0 {
		storeMu.Unlock()
		return
	}
	day.Media[idx].TranscodeStatus = status
	dayStore[dayID] = day
	storeMu.Unlock()
	// Never persist while holding storeMu — persistManifest takes RLock (deadlock).
	if err := persistManifest(); err != nil {
		log.Warnf("Transcode: persist status=%s day=%s media=%s: %v", status, dayID, mediaID, err)
	}
}

func runServerTranscode(dayID, mediaID string) error {
	storeMu.RLock()
	day, idx, ok := findMediaLocked(dayID, mediaID)
	if !ok || idx < 0 {
		storeMu.RUnlock()
		return fmt.Errorf("media not found")
	}
	item := day.Media[idx]
	storeMu.RUnlock()

	srcKey := strings.TrimSpace(item.ObjectKey)
	if srcKey == "" {
		ext := normalizeExt(filepath.Ext(item.Filename))
		srcKey = mediaObjectKey(dayID, mediaID, ext)
	}
	if strings.Contains(srcKey, "/derived/") {
		setTranscodeStatus(dayID, mediaID, "done")
		return nil
	}

	setTranscodeStatus(dayID, mediaID, "running")

	tmpDir := filepath.Join(dataDir, "tmp", "transcode", mediaID)
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "source"+normalizeExt(filepath.Ext(item.Filename)))
	if inPath == filepath.Join(tmpDir, "source") {
		inPath = filepath.Join(tmpDir, "source.bin")
	}
	outPath := filepath.Join(tmpDir, "derived.mp4")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Hour)
	defer cancel()

	log.Infof("Transcode: downloading %s", srcKey)
	if err := mediaObjectStore.DownloadToFile(ctx, srcKey, inPath); err != nil {
		return fmt.Errorf("download: %w", err)
	}

	maxH := 1280
	if raw := strings.TrimSpace(os.Getenv("SURFING_TRANSCODE_MAX_HEIGHT")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 360 {
			maxH = n
		}
	}
	scaleFilter := fmt.Sprintf("scale='min(%d,iw)':-2", maxH)
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-y",
		"-i", inPath,
		"-vf", scaleFilter,
		"-c:v", "libx264",
		"-preset", "veryfast",
		"-crf", "23",
		"-c:a", "aac",
		"-b:a", "128k",
		"-movflags", "+faststart",
		outPath,
	)
	cmd.Stdout = nil
	out, err := cmd.CombinedOutput()
	if err != nil {
		tail := string(out)
		if len(tail) > 800 {
			tail = tail[len(tail)-800:]
		}
		return fmt.Errorf("ffmpeg: %w (%s)", err, tail)
	}

	derivedKey := mediaDerivedObjectKey(dayID, mediaID)
	log.Infof("Transcode: uploading derived %s", derivedKey)
	if err := mediaObjectStore.PutFile(ctx, derivedKey, outPath, "video/mp4"); err != nil {
		return fmt.Errorf("upload derived: %w", err)
	}
	publicURL := mediaObjectStore.PublicURL(derivedKey)
	if publicURL == "" {
		return fmt.Errorf("empty public URL for derived key")
	}

	storeMu.Lock()
	day, idx, ok = findMediaLocked(dayID, mediaID)
	if !ok || idx < 0 {
		storeMu.Unlock()
		return fmt.Errorf("media disappeared during transcode")
	}
	m := day.Media[idx]
	// Drop pointer to the camera original — bytes are deleted from R2 below.
	dropKeys := uniqueNonEmpty(srcKey, m.OriginalKey, m.ObjectKey)
	m.OriginalKey = ""
	m.ObjectKey = derivedKey
	m.URL = publicURL
	m.Origin = "r2"
	m.Published = true
	m.TranscodeStatus = "done"
	m.Filename = strings.TrimSuffix(m.Filename, filepath.Ext(m.Filename)) + ".mp4"
	day.Media[idx] = m
	day.Published = dayPublished(day)
	dayStore[dayID] = day
	storeMu.Unlock()

	if err := persistManifest(); err != nil {
		return err
	}

	// Reclaim R2: keep only derived/ for gallery + download.
	for _, key := range dropKeys {
		if key == "" || key == derivedKey || strings.Contains(key, "/derived/") {
			continue
		}
		delCtx, delCancel := context.WithTimeout(context.Background(), 2*time.Minute)
		if err := mediaObjectStore.Delete(delCtx, key); err != nil {
			log.Warnf("Transcode: reclaim delete %s failed: %v", key, err)
		} else {
			log.Infof("Transcode: reclaimed R2 object %s", key)
		}
		delCancel()
	}

	log.Infof("Transcode: done day=%s media=%s derived=%s (original removed)", dayID, mediaID, derivedKey)
	return nil
}

func uniqueNonEmpty(keys ...string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	return out
}

// reclaimScaledOriginals deletes leftover camera originals when gallery already
// points at derived/ (legacy rows that kept both objects).
func reclaimScaledOriginals() {
	if !mediaObjectStore.Enabled() {
		return
	}
	storeMu.RLock()
	type drop struct {
		dayID, mediaID, key string
	}
	var drops []drop
	for dayID, day := range dayStore {
		for _, m := range day.Media {
			if !strings.Contains(m.URL, "/derived/") && !strings.Contains(m.ObjectKey, "/derived/") {
				continue
			}
			for _, key := range uniqueNonEmpty(m.OriginalKey) {
				if strings.Contains(key, "/derived/") {
					continue
				}
				drops = append(drops, drop{dayID: dayID, mediaID: m.ID, key: key})
			}
		}
	}
	storeMu.RUnlock()
	if len(drops) == 0 {
		return
	}
	log.Infof("Transcode: reclaiming %d leftover original object(s)", len(drops))
	for _, d := range drops {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		err := mediaObjectStore.Delete(ctx, d.key)
		cancel()
		if err != nil {
			log.Warnf("Transcode: reclaim %s failed: %v", d.key, err)
			continue
		}
		storeMu.Lock()
		day, idx, ok := findMediaLocked(d.dayID, d.mediaID)
		if ok && idx >= 0 && day.Media[idx].OriginalKey == d.key {
			day.Media[idx].OriginalKey = ""
			dayStore[d.dayID] = day
		}
		storeMu.Unlock()
		log.Infof("Transcode: reclaimed leftover original %s", d.key)
	}
	_ = persistManifest()
}

// resumePendingTranscodes re-arms jobs left pending/running after a pod restart.
func resumePendingTranscodes() {
	if !mediaObjectStore.Enabled() || !ffmpegAvailable() {
		return
	}
	storeMu.RLock()
	type job struct {
		dayID, mediaID, mediaType string
	}
	var jobs []job
	for dayID, day := range dayStore {
		for _, m := range day.Media {
			st := strings.ToLower(strings.TrimSpace(m.TranscodeStatus))
			if st != "pending" && st != "running" {
				continue
			}
			if !strings.EqualFold(m.MediaType, "video") {
				continue
			}
			if strings.Contains(m.ObjectKey, "/derived/") || strings.Contains(m.URL, "/derived/") {
				continue
			}
			jobs = append(jobs, job{dayID: dayID, mediaID: m.ID, mediaType: m.MediaType})
		}
	}
	storeMu.RUnlock()
	if len(jobs) == 0 {
		return
	}
	log.Infof("Transcode: resuming %d job(s) after restart", len(jobs))
	for _, j := range jobs {
		// size=0 + force skips the min-size gate; download uses ObjectKey from manifest.
		enqueueServerTranscodeOpts(j.dayID, j.mediaID, 0, j.mediaType, true)
	}
}

// TranscodeMedia runs (or re-queues) server-side scale for one clip.
func TranscodeMedia(c *gin.Context) {
	dayID := c.Param("id")
	mediaID := c.Param("mediaId")
	if !mediaObjectStore.Enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "object store not configured"})
		return
	}
	if !ffmpegAvailable() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ffmpeg not available in surfing-service image"})
		return
	}
	storeMu.RLock()
	day, idx, ok := findMediaLocked(dayID, mediaID)
	var item MediaItem
	if ok && idx >= 0 {
		item = day.Media[idx]
	}
	storeMu.RUnlock()
	if !ok || idx < 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
		return
	}
	if !strings.EqualFold(item.MediaType, "video") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only video media can be transcoded"})
		return
	}
	size, _, _ := mediaObjectStore.Head(c.Request.Context(), item.ObjectKey)
	// Manual re-queue: always run (HEVC/ProRes .MOV often plays black in Chrome even when small).
	enqueueServerTranscodeOpts(dayID, mediaID, size, item.MediaType, true)
	c.JSON(http.StatusAccepted, gin.H{
		"status":  "queued",
		"day_id":  dayID,
		"media":   mediaID,
		"message": "Server ffmpeg job queued — gallery URL switches to derived/ when done.",
	})
}
