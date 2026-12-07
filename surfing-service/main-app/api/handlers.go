package api

import (
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gabriel-vasile/mimetype"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"surfing-service/logutil"
)

var (
	componentName       = "surfing-api"
	log                 = logutil.InitLogger(componentName)
	maxUploadBytes      int64 = 500 << 20  // 500 MiB photos / default
	maxVideoUploadBytes int64 = 5120 << 20 // 5 GiB camera originals (.MOV); FE scales when possible
)

func init() {
	if raw := strings.TrimSpace(os.Getenv("SURFING_MAX_UPLOAD_MB")); raw != "" {
		if mb, err := strconv.ParseInt(raw, 10, 64); err == nil && mb > 0 {
			maxUploadBytes = mb << 20
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SURFING_MAX_VIDEO_UPLOAD_MB")); raw != "" {
		if mb, err := strconv.ParseInt(raw, 10, 64); err == nil && mb > 0 {
			maxVideoUploadBytes = mb << 20
		}
	}
	if maxVideoUploadBytes < maxUploadBytes {
		maxVideoUploadBytes = maxUploadBytes
	}
}

func uploadLimitForMediaType(mediaType string) int64 {
	if strings.EqualFold(strings.TrimSpace(mediaType), "video") {
		return maxVideoUploadBytes
	}
	return maxUploadBytes
}

// autoPublishEnabled: uploads become public CDN originals by default.
// Set SURFING_AUTO_PUBLISH=false to keep draft-first (manual Publish).
func autoPublishEnabled() bool {
	raw := strings.TrimSpace(os.Getenv("SURFING_AUTO_PUBLISH"))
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

func IsAlive(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "alive"})
}

func ListDays(c *gin.Context) {
	if err := reloadManifestFromDisk(); err != nil {
		log.Warnf("ListDays: reload manifest failed: %v", err)
	}

	u, authed := currentUser(c)
	group := authed && hasGroupRole(u)
	siteAdmin := isOwner(c)

	storeMu.RLock()
	defer storeMu.RUnlock()

	days := make([]DayEntry, 0, len(dayStore))
	for _, day := range dayStore {
		if day.TagPolicy == "" {
			day.TagPolicy = "public"
		}
		manage := siteAdmin || (authed && canManageSpaceID(u, day.SpaceID))
		day.Media = projectMediaFor(day.Media, manage, group)
		for i := range day.Media {
			if day.Media[i].CanDownload {
				day.Media[i].DownloadPath = "/days/" + day.ID + "/media/" + day.Media[i].ID + "/download"
			}
		}
		if day.DatePrecision == "" {
			day.DatePrecision = "day"
		}
		day.Published = dayPublished(DayEntry{Media: day.Media})
		days = append(days, day)
	}
	c.JSON(http.StatusOK, days)
}

func CreateDay(c *gin.Context) {
	var req struct {
		Title    string `json:"title"`
		Date     string `json:"date"`
		Location string `json:"location"`
		SpaceID  string `json:"space_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
		return
	}

	spaceID := strings.TrimSpace(req.SpaceID)
	u, authed := currentUser(c)
	if spaceID == "" {
		if authed && !u.IsAdmin {
			if mine, ok := spaceByOwner(u.PreferredUsername); ok {
				spaceID = mine.ID
			}
		}
		if spaceID == "" {
			spaceID = defaultDanSpaceID
		}
	}
	space, ok := getSpace(spaceID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "space not found"})
		return
	}
	if !oidcBypass(c) {
		if !authed {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "sign in required"})
			return
		}
		if !canManageSpace(u, space) {
			c.JSON(http.StatusForbidden, gin.H{"error": "not allowed to create albums in this space"})
			return
		}
	}

	date := strings.TrimSpace(req.Date)
	if date == "" {
		date = time.Now().UTC().Format("2006-01-02")
	}

	id := uuid.NewString()
	day := DayEntry{
		ID:        id,
		Title:     title,
		Date:      date,
		Location:  strings.TrimSpace(req.Location),
		SpaceID:   spaceID,
		CreatedAt: time.Now().UTC(),
		Media:     []MediaItem{},
	}

	storeMu.Lock()
	dayStore[id] = day
	storeMu.Unlock()

	if err := persistManifest(); err != nil {
		log.Warnf("CreateDay: failed to persist manifest: %v", err)
	}

	c.JSON(http.StatusCreated, day)
}

func DeleteDay(c *gin.Context) {
	id := c.Param("id")

	storeMu.Lock()
	day, ok := dayStore[id]
	if !ok {
		storeMu.Unlock()
		c.JSON(http.StatusNotFound, gin.H{"error": "day not found"})
		return
	}

	for _, item := range day.Media {
		removeMediaFile(item.ID, filepath.Ext(item.Filename))
		deleteMediaObject(id, item.ID, filepath.Ext(item.Filename))
	}
	delete(dayStore, id)
	storeMu.Unlock()

	if err := persistManifest(); err != nil {
		log.Warnf("DeleteDay: failed to persist manifest: %v", err)
	}

	c.Status(http.StatusNoContent)
}

func UploadMedia(c *gin.Context) {
	dayID := c.Param("id")

	storeMu.RLock()
	_, ok := dayStore[dayID]
	storeMu.RUnlock()
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "day not found"})
		return
	}

	// Allow video ceiling on the wire; reject oversize after type sniff.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxVideoUploadBytes)

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not read file"})
		return
	}

	mediaType, ext := detectMediaType(data, header.Filename)
	if mediaType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported file type (photos and videos only)"})
		return
	}
	if int64(len(data)) > uploadLimitForMediaType(mediaType) {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file exceeds upload limit"})
		return
	}

	storeMu.Lock()
	if day, ok := dayStore[dayID]; ok {
		if dup := findDuplicateFilenameLocked(day, header.Filename); dup != nil {
			storeMu.Unlock()
			c.JSON(http.StatusConflict, gin.H{
				"error":             "filename already exists in this album",
				"code":              "duplicate_filename",
				"filename":          header.Filename,
				"existing_media_id": dup.ID,
				"hint":              "rename the file, delete the existing item, or upload a different clip",
			})
			return
		}
	}
	storeMu.Unlock()

	mediaID := uuid.NewString()
	targetPath := mediaFilePath(mediaID, ext)
	if err := os.WriteFile(targetPath, data, 0o664); err != nil {
		log.Errorf("UploadMedia: failed to write %s: %v", targetPath, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to store file"})
		return
	}

	// Default: dual-write public CDN original on multipart upload.
	// SURFING_AUTO_PUBLISH=false keeps PVC draft-only until Publish.
	serveURL := "/serve?id=" + mediaID
	item := MediaItem{
		ID:                 mediaID,
		Filename:           header.Filename,
		MediaType:          mediaType,
		Kind:               strings.TrimSpace(c.PostForm("kind")),
		Caption:            strings.TrimSpace(c.PostForm("caption")),
		Notes:              strings.TrimSpace(c.PostForm("notes")),
		URL:                serveURL,
		CreatedAt:          time.Now().UTC(),
		Published:          false,
		Origin:             "pvc",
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

	if autoPublishEnabled() && mediaObjectStore.Enabled() {
		key, publicURL, err := putMediaObject(dayID, mediaID, ext, mimeFromExt(ext, mediaType), data)
		if err != nil {
			log.Errorf("UploadMedia: auto-publish put failed: %v", err)
			_ = os.Remove(targetPath)
			c.JSON(http.StatusBadGateway, gin.H{"error": "failed to store file on CDN origin"})
			return
		}
		if publicURL != "" {
			item.URL = publicURL
			item.Published = true
			item.Origin = "r2"
			item.ObjectKey = key
		}
	}

	storeMu.Lock()
	day := dayStore[dayID]
	day.Media = append(day.Media, item)
	day.Published = dayPublished(day)
	dayStore[dayID] = day
	storeMu.Unlock()

	if err := persistManifest(); err != nil {
		log.Warnf("UploadMedia: failed to persist manifest: %v", err)
	}

	c.JSON(http.StatusCreated, item)
}

func DeleteMedia(c *gin.Context) {
	dayID := c.Param("id")
	mediaID := c.Param("mediaId")

	storeMu.Lock()
	day, ok := dayStore[dayID]
	if !ok {
		storeMu.Unlock()
		c.JSON(http.StatusNotFound, gin.H{"error": "day not found"})
		return
	}

	found := -1
	for i, item := range day.Media {
		if item.ID == mediaID {
			found = i
			break
		}
	}
	if found < 0 {
		storeMu.Unlock()
		c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
		return
	}

	item := day.Media[found]
	day.Media = append(day.Media[:found], day.Media[found+1:]...)
	day.Published = dayPublished(day)
	dayStore[dayID] = day
	storeMu.Unlock()

	// Hard delete: drop local draft bytes and CDN draft/original objects.
	purgeMediaBytes(dayID, item)

	if err := persistManifest(); err != nil {
		log.Warnf("DeleteMedia: failed to persist manifest: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not persist delete"})
		return
	}

	c.Status(http.StatusNoContent)
}

// UpdateMedia patches caption, notes, kind, and/or external_url (soft metadata only).
func UpdateMedia(c *gin.Context) {
	dayID := c.Param("id")
	mediaID := c.Param("mediaId")

	var req struct {
		Caption            *string  `json:"caption"`
		Notes              *string  `json:"notes"`
		Kind               *string  `json:"kind"`
		ExternalURL        *string  `json:"external_url"`
		NotesVisibility    *string  `json:"notes_visibility"`
		DownloadVisibility *string  `json:"download_visibility"`
		DurationSec        *float64 `json:"duration_sec"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
		return
	}

	storeMu.Lock()
	day, ok := dayStore[dayID]
	if !ok {
		storeMu.Unlock()
		c.JSON(http.StatusNotFound, gin.H{"error": "day not found"})
		return
	}

	found := -1
	for i, item := range day.Media {
		if item.ID == mediaID {
			found = i
			break
		}
	}
	if found < 0 {
		storeMu.Unlock()
		c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
		return
	}

	item := day.Media[found]
	if req.Caption != nil {
		item.Caption = strings.TrimSpace(*req.Caption)
	}
	if req.Notes != nil {
		item.Notes = strings.TrimSpace(*req.Notes)
	}
	if req.Kind != nil {
		item.Kind = strings.TrimSpace(*req.Kind)
	}
	if req.ExternalURL != nil {
		item.ExternalURL = strings.TrimSpace(*req.ExternalURL)
	}
	if req.NotesVisibility != nil {
		v := strings.ToLower(strings.TrimSpace(*req.NotesVisibility))
		switch v {
		case "public", "private", "group":
			item.NotesVisibility = v
		default:
			storeMu.Unlock()
			c.JSON(http.StatusBadRequest, gin.H{"error": "notes_visibility must be public|private|group"})
			return
		}
	}
	if req.DownloadVisibility != nil {
		v := strings.ToLower(strings.TrimSpace(*req.DownloadVisibility))
		switch v {
		case "public", "private", "group":
			item.DownloadVisibility = v
		default:
			storeMu.Unlock()
			c.JSON(http.StatusBadRequest, gin.H{"error": "download_visibility must be public|private|group"})
			return
		}
	}
	if req.DurationSec != nil {
		d := *req.DurationSec
		if d < 0 {
			d = 0
		}
		// Cap absurd values (e.g. bad metadata)
		if d > 86400*4 {
			d = 86400 * 4
		}
		item.DurationSec = d
	}
	normalizeMediaKind(&item)
	day.Media[found] = item
	dayStore[dayID] = day
	storeMu.Unlock()

	if err := persistManifest(); err != nil {
		log.Warnf("UpdateMedia: failed to persist manifest: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not persist media update"})
		return
	}

	owner := isOwner(c)
	group := false
	if u, ok := currentUser(c); ok {
		group = hasGroupRole(u)
	}
	projected := projectMediaFor([]MediaItem{item}, owner, group)
	resp := projected[0]
	if resp.CanDownload {
		resp.DownloadPath = "/days/" + dayID + "/media/" + resp.ID + "/download"
	}
	c.JSON(http.StatusOK, resp)
}

// AddMediaLink creates a link-only "other" item (Garmin / iPhone / activity shares).
func AddMediaLink(c *gin.Context) {
	dayID := c.Param("id")

	var req struct {
		Title       string `json:"title"`
		URL         string `json:"url"`
		Notes       string `json:"notes"`
		Caption     string `json:"caption"`
		Kind        string `json:"kind"`
		SourceLabel string `json:"source_label"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
		return
	}

	link := strings.TrimSpace(req.URL)
	if link == "" || !(strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://")) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url must be http(s)"})
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = strings.TrimSpace(req.Caption)
	}
	if title == "" {
		title = "Shared activity"
	}
	caption := strings.TrimSpace(req.Caption)
	if caption == "" {
		caption = title
	}
	if label := strings.TrimSpace(req.SourceLabel); label != "" && caption == title {
		caption = label + " · " + title
	}

	item := MediaItem{
		ID:                 uuid.NewString(),
		Filename:           title,
		MediaType:          "other",
		Kind:               KindOther,
		Caption:            caption,
		Notes:              strings.TrimSpace(req.Notes),
		URL:                link,
		ExternalURL:        link,
		CreatedAt:          time.Now().UTC(),
		Published:          true,
		Origin:             "link",
		NotesVisibility:    "public",
		DownloadVisibility: "public",
	}
	if k := strings.TrimSpace(req.Kind); k != "" {
		item.Kind = k
	}
	normalizeMediaKind(&item)

	storeMu.Lock()
	day, ok := dayStore[dayID]
	if !ok {
		storeMu.Unlock()
		c.JSON(http.StatusNotFound, gin.H{"error": "day not found"})
		return
	}
	day.Media = append(day.Media, item)
	day.Published = dayPublished(day)
	dayStore[dayID] = day
	storeMu.Unlock()

	if err := persistManifest(); err != nil {
		log.Warnf("AddMediaLink: failed to persist manifest: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not persist link"})
		return
	}

	c.JSON(http.StatusCreated, item)
}

func ServeMedia(c *gin.Context) {
	mediaID := c.Query("id")
	if mediaID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	var filename string
	var itemURL string
	storeMu.RLock()
	for _, day := range dayStore {
		for _, item := range day.Media {
			if item.ID == mediaID {
				filename = item.Filename
				itemURL = item.URL
				break
			}
		}
		if filename != "" {
			break
		}
	}
	storeMu.RUnlock()

	if filename == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
		return
	}

	// CDN / R2 public URLs: redirect so browsers hit the edge, not basement PVC.
	if strings.HasPrefix(itemURL, "http://") || strings.HasPrefix(itemURL, "https://") {
		c.Redirect(http.StatusFound, itemURL)
		return
	}

	ext := filepath.Ext(filename)
	path := mediaFilePath(mediaID, ext)
	if _, err := os.Stat(path); err != nil {
		// Uploaded/imported files may use a different extension case (.jpg vs .JPG).
		alt := mediaFilePath(mediaID, strings.ToLower(ext))
		if _, err2 := os.Stat(alt); err2 != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		path = alt
	}

	contentType := mime.TypeByExtension(filepath.Ext(filename))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.Header("Content-Type", contentType)
	if c.Query("download") == "1" || c.Query("download") == "true" {
		c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	}
	c.File(path)
}

func detectMediaType(data []byte, filename string) (string, string) {
	ext := strings.ToLower(filepath.Ext(filename))
	mtype := mimetype.Detect(data)

	switch {
	case strings.HasPrefix(mtype.String(), "image/"):
		if ext == "" {
			ext = extFromMime(mtype.Extension())
		}
		return "image", normalizeExt(ext)
	case strings.HasPrefix(mtype.String(), "video/"):
		if ext == "" {
			ext = extFromMime(mtype.Extension())
		}
		return "video", normalizeExt(ext)
	default:
		switch ext {
		case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".heic", ".heif":
			return "image", ext
		case ".mp4", ".mov", ".m4v", ".webm", ".avi", ".mkv":
			return "video", ext
		default:
			return "", ""
		}
	}
}

func extFromMime(ext string) string {
	if ext == "" {
		return ".bin"
	}
	if !strings.HasPrefix(ext, ".") {
		return "." + ext
	}
	return ext
}

func mimeFromExt(ext, mediaType string) string {
	if ct := mime.TypeByExtension(ext); ct != "" {
		return ct
	}
	switch mediaType {
	case "image":
		return "image/jpeg"
	case "video":
		return "video/mp4"
	default:
		return "application/octet-stream"
	}
}

func normalizeExt(ext string) string {
	if ext == "" {
		return ".bin"
	}
	if !strings.HasPrefix(ext, ".") {
		return "." + ext
	}
	return ext
}
