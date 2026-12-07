package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	spacesFileName     = "spaces.json"
	defaultDanSpaceID  = "space-dasm"
	defaultDanUsername = "dasm"
)

var (
	spaceStore = make(map[string]AlbumSpace)
	spaceMu    sync.RWMutex
)

func spacesPath() string {
	return filepath.Join(dataDir, spacesFileName)
}

func stableSpaceID(ownerUsername string) string {
	sum := sha256.Sum256([]byte("surfing-space:" + strings.ToLower(strings.TrimSpace(ownerUsername))))
	return "space-" + hex.EncodeToString(sum[:8])
}

func loadSpaces() error {
	raw, err := os.ReadFile(spacesPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var list []AlbumSpace
	if err := json.Unmarshal(raw, &list); err != nil {
		return err
	}
	spaceMu.Lock()
	defer spaceMu.Unlock()
	spaceStore = make(map[string]AlbumSpace, len(list))
	for _, s := range list {
		if s.ID == "" {
			continue
		}
		spaceStore[s.ID] = s
	}
	return nil
}

func persistSpaces() error {
	spaceMu.RLock()
	list := make([]AlbumSpace, 0, len(spaceStore))
	for _, s := range spaceStore {
		list = append(list, s)
	}
	spaceMu.RUnlock()

	payload, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := spacesPath() + ".tmp." + fmt.Sprintf("%d", time.Now().UnixNano())
	if err := os.WriteFile(tmp, payload, 0o664); err != nil {
		return err
	}
	if err := os.Rename(tmp, spacesPath()); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// ensureDefaultSpaces migrates legacy albums into Dan's space and seeds that card.
func ensureDefaultSpaces() error {
	spaceMu.Lock()
	_, hasDan := spaceStore[defaultDanSpaceID]
	if !hasDan {
		// Prefer fixed id for dasm so docs/scripts stay stable.
		for _, s := range spaceStore {
			if strings.EqualFold(s.OwnerUsername, defaultDanUsername) {
				hasDan = true
				break
			}
		}
	}
	if !hasDan {
		spaceStore[defaultDanSpaceID] = AlbumSpace{
			ID:            defaultDanSpaceID,
			Title:         "Dan's Albums",
			OwnerUsername: defaultDanUsername,
			DisplayName:   "Dan",
			CreatedAt:     time.Now().UTC(),
		}
	}
	spaceMu.Unlock()

	storeMu.Lock()
	changed := false
	for id, day := range dayStore {
		if strings.TrimSpace(day.SpaceID) == "" {
			day.SpaceID = defaultDanSpaceID
			dayStore[id] = day
			changed = true
		}
	}
	storeMu.Unlock()

	if err := persistSpaces(); err != nil {
		return err
	}
	if changed {
		return persistManifest()
	}
	return nil
}

func getSpace(id string) (AlbumSpace, bool) {
	spaceMu.RLock()
	defer spaceMu.RUnlock()
	s, ok := spaceStore[id]
	return s, ok
}

func spaceByOwner(username string) (AlbumSpace, bool) {
	uname := strings.ToLower(strings.TrimSpace(username))
	if uname == "" {
		return AlbumSpace{}, false
	}
	spaceMu.RLock()
	defer spaceMu.RUnlock()
	for _, s := range spaceStore {
		if strings.ToLower(strings.TrimSpace(s.OwnerUsername)) == uname {
			return s, true
		}
	}
	return AlbumSpace{}, false
}

func albumCountForSpace(spaceID string) int {
	storeMu.RLock()
	defer storeMu.RUnlock()
	n := 0
	for _, d := range dayStore {
		if d.SpaceID == spaceID {
			n++
		}
	}
	return n
}

func canManageSpace(u AuthUser, space AlbumSpace) bool {
	if u.IsAdmin {
		return true
	}
	uname := strings.ToLower(strings.TrimSpace(u.PreferredUsername))
	return uname != "" && uname == strings.ToLower(strings.TrimSpace(space.OwnerUsername))
}

func canManageSpaceID(u AuthUser, spaceID string) bool {
	if u.IsAdmin {
		return true
	}
	space, ok := getSpace(spaceID)
	if !ok {
		return false
	}
	return canManageSpace(u, space)
}

func projectSpace(s AlbumSpace, u AuthUser, authed bool) AlbumSpace {
	s.AlbumCount = albumCountForSpace(s.ID)
	s.CanManage = authed && canManageSpace(u, s)
	return s
}

func ListSpaces(c *gin.Context) {
	u, authed := currentUser(c)
	spaceMu.RLock()
	list := make([]AlbumSpace, 0, len(spaceStore))
	for _, s := range spaceStore {
		list = append(list, projectSpace(s, u, authed))
	}
	spaceMu.RUnlock()

	// Stable-ish order: Dan first, then by display name / title.
	for i := 0; i < len(list); i++ {
		for j := i + 1; j < len(list); j++ {
			ai, aj := list[i], list[j]
			pi, pj := 1, 1
			if ai.ID == defaultDanSpaceID || strings.EqualFold(ai.OwnerUsername, defaultDanUsername) {
				pi = 0
			}
			if aj.ID == defaultDanSpaceID || strings.EqualFold(aj.OwnerUsername, defaultDanUsername) {
				pj = 0
			}
			if pi > pj || (pi == pj && strings.ToLower(ai.DisplayName) > strings.ToLower(aj.DisplayName)) {
				list[i], list[j] = list[j], list[i]
			}
		}
	}
	c.JSON(http.StatusOK, list)
}

func CreateSpace(c *gin.Context) {
	var req struct {
		Title         string `json:"title"`
		OwnerUsername string `json:"owner_username"`
		DisplayName   string `json:"display_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
		return
	}
	owner := strings.ToLower(strings.TrimSpace(req.OwnerUsername))
	if owner == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "owner_username is required"})
		return
	}
	display := strings.TrimSpace(req.DisplayName)
	if display == "" {
		display = capitalizeWord(owner)
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = display + "'s Albums"
	}
	if _, exists := spaceByOwner(owner); exists {
		c.JSON(http.StatusConflict, gin.H{"error": "a space already exists for that owner"})
		return
	}

	id := stableSpaceID(owner)
	if owner == defaultDanUsername {
		id = defaultDanSpaceID
	}
	space := AlbumSpace{
		ID:            id,
		Title:         title,
		OwnerUsername: owner,
		DisplayName:   display,
		CreatedAt:     time.Now().UTC(),
	}
	spaceMu.Lock()
	if _, ok := spaceStore[id]; ok {
		spaceMu.Unlock()
		c.JSON(http.StatusConflict, gin.H{"error": "space id already exists"})
		return
	}
	spaceStore[id] = space
	spaceMu.Unlock()

	if err := persistSpaces(); err != nil {
		log.Warnf("CreateSpace: persist failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to persist space"})
		return
	}
	u, _ := currentUser(c)
	c.JSON(http.StatusCreated, projectSpace(space, u, true))
}

func PatchSpace(c *gin.Context) {
	id := c.Param("id")
	space, ok := getSpace(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "space not found"})
		return
	}
	var req struct {
		Title         *string `json:"title"`
		OwnerUsername *string `json:"owner_username"`
		DisplayName   *string `json:"display_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
		return
	}
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "title cannot be empty"})
			return
		}
		space.Title = t
	}
	if req.DisplayName != nil {
		d := strings.TrimSpace(*req.DisplayName)
		if d == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "display_name cannot be empty"})
			return
		}
		space.DisplayName = d
	}
	if req.OwnerUsername != nil {
		o := strings.ToLower(strings.TrimSpace(*req.OwnerUsername))
		if o == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "owner_username cannot be empty"})
			return
		}
		if existing, exists := spaceByOwner(o); exists && existing.ID != space.ID {
			c.JSON(http.StatusConflict, gin.H{"error": "another space already uses that owner"})
			return
		}
		space.OwnerUsername = o
	}
	spaceMu.Lock()
	spaceStore[id] = space
	spaceMu.Unlock()
	if err := persistSpaces(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to persist space"})
		return
	}
	u, _ := currentUser(c)
	c.JSON(http.StatusOK, projectSpace(space, u, true))
}

func DeleteSpace(c *gin.Context) {
	id := c.Param("id")
	if id == defaultDanSpaceID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot delete Dan's default space"})
		return
	}
	if _, ok := getSpace(id); !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "space not found"})
		return
	}
	if albumCountForSpace(id) > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "space still has albums — delete or move them first"})
		return
	}
	spaceMu.Lock()
	delete(spaceStore, id)
	spaceMu.Unlock()
	if err := persistSpaces(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to persist spaces"})
		return
	}
	c.Status(http.StatusNoContent)
}

func ListSpaceDays(c *gin.Context) {
	spaceID := c.Param("id")
	if _, ok := getSpace(spaceID); !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "space not found"})
		return
	}
	if err := reloadManifestFromDisk(); err != nil {
		log.Warnf("ListSpaceDays: reload failed: %v", err)
	}

	owner := isOwner(c)
	group := false
	u, ok := currentUser(c)
	if ok {
		group = hasGroupRole(u)
	}
	// Space managers see owner projections inside their space.
	manage := ok && canManageSpaceID(u, spaceID)

	storeMu.RLock()
	defer storeMu.RUnlock()

	days := make([]DayEntry, 0)
	for _, day := range dayStore {
		if day.SpaceID != spaceID {
			continue
		}
		if day.TagPolicy == "" {
			day.TagPolicy = "public"
		}
		day.Media = projectMediaFor(day.Media, owner || manage, group)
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
	c.JSON(http.StatusOK, sortDayEntries(days))
}

func capitalizeWord(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	r := []rune(strings.ToLower(s))
	r[0] = []rune(strings.ToUpper(string(r[0])))[0]
	return string(r)
}

func sortDayEntries(days []DayEntry) []DayEntry {
	out := append([]DayEntry(nil), days...)
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Date > out[i].Date || (out[j].Date == out[i].Date && out[j].CreatedAt.After(out[i].CreatedAt)) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}
