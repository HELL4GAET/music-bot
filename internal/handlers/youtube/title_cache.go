package youtube

import (
	"log"
	"strings"
)

func (h *Handler) setTrackTitle(trackID string, title string) {
	trackID = strings.TrimSpace(trackID)
	title = cleanTrackTitle(title)
	if trackID == "" || title == "" {
		return
	}
	if err := h.titleCache.Set(h.ctx, trackID, title); err != nil {
		log.Printf("cache set title track_id=%s err=%v", trackID, err)
	}
}

func (h *Handler) getTrackTitle(trackID string) string {
	trackID = strings.TrimSpace(trackID)
	if trackID == "" {
		return ""
	}
	title, ok, err := h.titleCache.Get(h.ctx, trackID)
	if err != nil {
		log.Printf("cache get title track_id=%s err=%v", trackID, err)
		return ""
	}
	if !ok {
		return ""
	}
	return cleanTrackTitle(title)
}

func cleanTrackTitle(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return ""
	}
	title = durationPrefixRE.ReplaceAllString(title, "")
	return strings.TrimSpace(title)
}
