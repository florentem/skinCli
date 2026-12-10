package api

import (
	"context"
	"net/http"
	"net/url"
	"sort"
	"time"

	"github.com/florentem/skinCli/internal/model"
)

type labyNameRecord struct {
	Name      string  `json:"name"`
	ChangedAt *string `json:"changed_at"`
	Accurate  bool    `json:"accurate"`
}

func (c *Client) fetchNameHistory(ctx context.Context, uuid string) ([]model.NameEntry, string) {
	endpoint := "https://laby.net/api/v3/user/" + url.PathEscape(uuid) + "/names"
	var records []labyNameRecord
	status, err := c.getJSON(ctx, endpoint, &records)
	if err != nil {
		if status == http.StatusForbidden || status == http.StatusNotFound {
			return nil, "name history is hidden or unavailable"
		}
		return nil, "name history is temporarily unavailable"
	}
	if len(records) == 0 {
		return nil, "name history is hidden or unavailable"
	}

	entries := make([]model.NameEntry, 0, len(records))
	for _, rec := range records {
		entry := model.NameEntry{
			Name:     rec.Name,
			Accurate: rec.Accurate,
		}
		if rec.ChangedAt != nil && *rec.ChangedAt != "" {
			if t, ok := parseTimestamp(*rec.ChangedAt); ok {
				entry.ChangedAt = &t
			}
		}
		entries = append(entries, entry)
	}

	// Sort newest first; initial name (nil ChangedAt) goes last.
	sort.SliceStable(entries, func(i, j int) bool {
		ti, tj := entries[i].ChangedAt, entries[j].ChangedAt
		if ti == nil && tj == nil {
			return false
		}
		if ti == nil {
			return false
		}
		if tj == nil {
			return true
		}
		return ti.After(*tj)
	})

	return entries, ""
}

func parseTimestamp(s string) (time.Time, bool) {
	layouts := []string{time.RFC3339Nano, time.RFC3339}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Local(), true
		}
	}
	return time.Time{}, false
}
