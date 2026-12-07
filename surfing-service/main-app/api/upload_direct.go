package api

import (
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PresignMediaUpload reserves a draft MediaItem in the album index and returns a
// short-lived R2 PUT URL. Browser uploads bytes direct to CDN — cluster only keeps the index.
// POST /days/:id/media/presign  JSON: { filename, content_type, size? }
func PresignMediaUpload(c *gin.Context) {
	dayID := c.Param("id")
	if !mediaObjectStore.Enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":   "direct upload unavailable (object store not configured)",
			"fallback": "multipart",
		})
		return
	}

	var req struct {
		Filename    string `json:"filename"`
		ContentType string `json:"content_type"`
		Size        int64  `json:"size"`
		Caption     string `json:"caption"`
		Kind        string `json:"kind"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
		return
	}
	filename := strings.TrimSpace(req.Filename)
	if filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "filename required"})
		return
	}
	contentType := strings.TrimSpace(req.ContentType)
	mediaType, ext := detectMediaTypeFromName(filename, contentType)
	if mediaType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported file type (photos and videos only)"})
		return
	}
	if contentType == "" {
		contentType = mimeFromExt(ext, mediaType)
	}
	limit := uploadLimitForMediaType(mediaType)
	if req.Size > limit {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{
			"error":      "file exceeds upload limit",
			"limit_mb":   limit >> 20,
			"size":       req.Size,
			"media_type": mediaType,
			"hint":       "large camera video should be scaled in-browser before PUT; retry after refresh if FE is old",
		})
		return
	}

	storeMu.Lock()
	day, ok := dayStore[dayID]
	if !ok {
		storeMu.Unlock()
		c.JSON(http.StatusNotFound, gin.H{"error": "day not found"})
		return
	}
	if dup := findDuplicateFilenameLocked(day, filename); dup != nil {
		storeMu.Unlock()
		c.JSON(http.StatusConflict, gin.H{
			"error":            "filename already exists in this album",
			"code":             "duplicate_filename",
			"filename":         filename,
			"existing_media_id": dup.ID,
			"hint":             "rename the file, delete the existing item, or upload a different clip",
		})
		return
	}

	mediaID := uuid.NewString()
	key := mediaDraftObjectKey(dayID, mediaID, ext)
	item := MediaItem{
		ID:                 mediaID,
		Filename:           filename,
		MediaType:          mediaType,
		Kind:               strings.TrimSpace(req.Kind),
		Caption:            strings.TrimSpace(req.Caption),
		URL:                mediaObjectStore.PublicURL(key), // may 404 until PUT completes
		CreatedAt:          time.Now().UTC(),
		Published:          false,
		Origin:             "r2-draft",
		ObjectKey:          key,
		NotesVisibility:    "public",
		DownloadVisibility: "public",
	}
	if item.Kind == "" {
		if mediaType == "video" {
			item.Kind = KindVideo
		} else {
			item.Kind = KindPhoto
		}
	}
	normalizeMediaKind(&item)
	day.Media = append(day.Media, item)
	dayStore[dayID] = day
	storeMu.Unlock()

	if err := persistManifest(); err != nil {
		log.Warnf("PresignMediaUpload: persist failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not persist draft index"})
		return
	}

	ctx := c.Request.Context()
	expiry := 20 * time.Minute
	if req.Size > (500 << 20) {
		expiry = 2 * time.Hour
	}
	putURL, err := mediaObjectStore.PresignPut(ctx, key, contentType, expiry)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not mint upload URL: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"media":         item,
		"upload_url":    putURL,
		"upload_method": "PUT",
		"headers": gin.H{
			"Content-Type": contentType,
		},
		"object_key": key,
		"public_url": item.URL,
		"expires_in": int(expiry.Seconds()),
		"mode":       "direct-r2-draft",
	})
}

// CompleteMediaUpload confirms bytes landed on R2 for a draft item.
// POST /days/:id/media/:mediaId/complete
func CompleteMediaUpload(c *gin.Context) {
	dayID := c.Param("id")
	mediaID := c.Param("mediaId")

	storeMu.Lock()
	day, idx, ok := findMediaLocked(dayID, mediaID)
	if !ok || idx < 0 {
		storeMu.Unlock()
		c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
		return
	}
	item := day.Media[idx]
	key := item.ObjectKey
	if key == "" {
		ext := normalizeExt(filepath.Ext(item.Filename))
		key = mediaDraftObjectKey(dayID, mediaID, ext)
	}
	storeMu.Unlock()

	ctx := c.Request.Context()
	size, exists, err := mediaObjectStore.Head(ctx, key)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not verify upload"})
		return
	}
	if !exists {
		c.JSON(http.StatusConflict, gin.H{"error": "object not found on CDN yet — retry complete shortly"})
		return
	}

	storeMu.Lock()
	day, idx, ok = findMediaLocked(dayID, mediaID)
	if !ok || idx < 0 {
		storeMu.Unlock()
		c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
		return
	}
	item = day.Media[idx]
	item.ObjectKey = key
	if item.NotesVisibility == "" {
		item.NotesVisibility = "public"
	}
	if item.DownloadVisibility == "" {
		item.DownloadVisibility = "public"
	}

	// Default: promote draft → public CDN original on complete (uploads are public).
	if autoPublishEnabled() {
		ext := normalizeExt(filepath.Ext(item.Filename))
		ct := mimeFromExt(ext, item.MediaType)
		storeMu.Unlock()
		pubKey, publicURL, promErr := promoteDraftObject(dayID, mediaID, ext, ct)
		storeMu.Lock()
		day, idx, ok = findMediaLocked(dayID, mediaID)
		if !ok || idx < 0 {
			storeMu.Unlock()
			c.JSON(http.StatusNotFound, gin.H{"error": "media not found after promote"})
			return
		}
		item = day.Media[idx]
		item.ObjectKey = key
		if item.NotesVisibility == "" {
			item.NotesVisibility = "public"
		}
		if item.DownloadVisibility == "" {
			item.DownloadVisibility = "public"
		}
		if promErr != nil {
			log.Warnf("CompleteMediaUpload: auto-publish promote failed day=%s media=%s: %v — leaving draft", dayID, mediaID, promErr)
			item.Origin = "r2-draft"
			item.Published = false
			if pub := mediaObjectStore.PublicURL(key); pub != "" {
				item.URL = pub
			}
		} else {
			item.ObjectKey = pubKey
			item.Origin = "r2"
			item.Published = true
			if publicURL != "" {
				item.URL = publicURL
			}
		}
	} else {
		item.Origin = "r2-draft"
		item.Published = false
		if pub := mediaObjectStore.PublicURL(key); pub != "" {
			item.URL = pub
		}
	}

	day.Media[idx] = item
	day.Published = dayPublished(day)
	dayStore[dayID] = day
	storeMu.Unlock()

	if err := persistManifest(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not persist"})
		return
	}

	// Oversized camera video: scale on the server after CDN land (async ffmpeg → derived/).
	enqueueServerTranscode(dayID, mediaID, size, item.MediaType)

	c.JSON(http.StatusOK, gin.H{
		"media":     item,
		"size":      size,
		"ready":     true,
		"published": item.Published,
	})
}

// findDuplicateFilenameLocked returns an existing item whose filename matches
// case-insensitively (caller must hold storeMu). Hidden items still count — delete
// them first if a re-upload is intentional.
func findDuplicateFilenameLocked(day DayEntry, filename string) *MediaItem {
	name := strings.TrimSpace(filename)
	if name == "" {
		return nil
	}
	for i := range day.Media {
		if strings.EqualFold(strings.TrimSpace(day.Media[i].Filename), name) {
			return &day.Media[i]
		}
	}
	return nil
}

func detectMediaTypeFromName(filename, contentType string) (mediaType, ext string) {
	ext = normalizeExt(filepath.Ext(filename))
	ct := strings.ToLower(contentType)
	switch {
	case strings.HasPrefix(ct, "image/"):
		return "image", extOr(ext, ".jpg")
	case strings.HasPrefix(ct, "video/"):
		return "video", extOr(ext, ".mp4")
	}
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".heic", ".heif":
		return "image", ext
	case ".mp4", ".mov", ".m4v", ".webm", ".avi", ".mkv":
		return "video", ext
	}
	return "", ext
}

func extOr(ext, fallback string) string {
	if ext == "" || ext == "." {
		return fallback
	}
	return ext
}
