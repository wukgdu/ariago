package app

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// HistoryEntry is a finished download kept by the app across restarts.
type HistoryEntry struct {
	GID          string    `json:"gid"`
	Name         string    `json:"name"`
	Dir          string    `json:"dir"`
	URIs         []string  `json:"uris"`
	Total        int64     `json:"total"`
	NumPieces    int       `json:"numPieces,omitempty"`
	Bitfield     string    `json:"bitfield,omitempty"`
	Status       string    `json:"status"` // complete, error
	ErrorCode    int       `json:"errorCode,omitempty"`
	ErrorMessage string    `json:"errorMessage,omitempty"`
	AddedAt      time.Time `json:"addedAt"`
	FinishedAt   time.Time `json:"finishedAt"`
}

type historyFile struct {
	Version int            `json:"version"`
	Entries []HistoryEntry `json:"entries"`
}

// History keeps the last finished downloads in a JSON file.
type History struct {
	mu      sync.Mutex
	path    string
	limit   int
	entries []HistoryEntry
	byGID   map[string]int
}

// LoadHistory reads path, or starts an empty history when it is missing.
func LoadHistory(path string, limit int) *History {
	if limit < 50 {
		limit = 500
	}
	h := &History{path: path, limit: limit, byGID: map[string]int{}}
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			h.backupBroken(path)
		}
		return h
	}
	var f historyFile
	if err := json.Unmarshal(data, &f); err != nil {
		h.backupBroken(path)
		return h
	}
	for _, e := range f.Entries {
		if e.GID == "" {
			continue
		}
		if _, ok := h.byGID[e.GID]; ok {
			continue
		}
		h.byGID[e.GID] = len(h.entries)
		h.entries = append(h.entries, e)
	}
	h.trim()
	return h
}

// backupBroken keeps a history file that cannot be read from being
// overwritten by the next save.
func (h *History) backupBroken(path string) {
	bad := path + ".bad"
	_ = os.Remove(bad)
	if err := os.Rename(path, bad); err != nil {
		log.Printf("history: backup %s: %v", path, err)
		return
	}
	log.Printf("history: unreadable history backed up to %s", bad)
}

// Record adds or updates a finished download. It writes the file at once:
// completions are rare.
func (h *History) Record(e HistoryEntry) {
	if e.GID == "" || (e.Status != "complete" && e.Status != "error") {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if i, ok := h.byGID[e.GID]; ok {
		// Keep the earlier timestamps, but refresh details.
		if h.entries[i].AddedAt.IsZero() {
			h.entries[i].AddedAt = e.AddedAt
		}
		h.entries[i].Name = e.Name
		h.entries[i].Dir = e.Dir
		h.entries[i].URIs = e.URIs
		h.entries[i].Total = e.Total
		h.entries[i].NumPieces = e.NumPieces
		h.entries[i].Bitfield = e.Bitfield
		h.entries[i].Status = e.Status
		h.entries[i].ErrorCode = e.ErrorCode
		h.entries[i].ErrorMessage = e.ErrorMessage
		h.entries[i].FinishedAt = e.FinishedAt
	} else {
		h.byGID[e.GID] = len(h.entries)
		h.entries = append(h.entries, e)
	}
	h.trim()
	h.saveLocked()
}

// Entries returns a copy, newest first.
func (h *History) Entries() []HistoryEntry {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]HistoryEntry, len(h.entries))
	copy(out, h.entries)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].FinishedAt.After(out[j].FinishedAt)
	})
	return out
}

// SetLimit applies a new retention limit to the stored entries.
func (h *History) SetLimit(limit int) {
	if limit < 50 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.limit = limit
	h.trim()
	h.saveLocked()
}

// Remove forgets one entry.
func (h *History) Remove(gid string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	i, ok := h.byGID[gid]
	if !ok {
		return
	}
	h.entries = append(h.entries[:i], h.entries[i+1:]...)
	h.reindex()
	h.saveLocked()
}

// Clear forgets every entry.
func (h *History) Clear() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.entries = nil
	h.byGID = map[string]int{}
	h.saveLocked()
}

// Save writes the history file.
func (h *History) Save() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.saveLocked()
}

func (h *History) saveLocked() {
	if h.path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(h.path), 0o755); err != nil {
		return
	}
	data, err := json.MarshalIndent(historyFile{Version: 1, Entries: h.entries}, "", "  ")
	if err != nil {
		return
	}
	tmp := h.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, h.path)
}

func (h *History) trim() {
	if len(h.entries) <= h.limit {
		return
	}
	sort.SliceStable(h.entries, func(i, j int) bool {
		if h.entries[i].FinishedAt.Equal(h.entries[j].FinishedAt) {
			return false
		}
		return h.entries[i].FinishedAt.Before(h.entries[j].FinishedAt)
	})
	excess := len(h.entries) - h.limit
	h.entries = append([]HistoryEntry(nil), h.entries[excess:]...)
	h.reindex()
}

func (h *History) reindex() {
	h.byGID = make(map[string]int, len(h.entries))
	for i, e := range h.entries {
		h.byGID[e.GID] = i
	}
}
