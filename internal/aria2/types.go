package aria2

import (
	"net/url"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// GlobalStat is aria2's global status.
type GlobalStat struct {
	DownloadSpeed   string `json:"downloadSpeed"`
	UploadSpeed     string `json:"uploadSpeed"`
	NumActive       string `json:"numActive"`
	NumWaiting      string `json:"numWaiting"`
	NumStopped      string `json:"numStopped"`
	NumStoppedTotal string `json:"numStoppedTotal"`
}

func (g GlobalStat) Down() int64      { return parseInt(g.DownloadSpeed) }
func (g GlobalStat) Up() int64        { return parseInt(g.UploadSpeed) }
func (g GlobalStat) ActiveCount() int { return int(parseInt(g.NumActive)) }
func (g GlobalStat) WaitingCount() int {
	return int(parseInt(g.NumWaiting))
}
func (g GlobalStat) StoppedCount() int {
	return int(parseInt(g.NumStopped))
}

// URI is one source of a file.
type URI struct {
	URI    string `json:"uri"`
	Status string `json:"status"` // used, waiting
}

// File is one file of a download.
type File struct {
	Index           string `json:"index"`
	Path            string `json:"path"`
	Length          string `json:"length"`
	CompletedLength string `json:"completedLength"`
	Selected        string `json:"selected"`
	URIs            []URI  `json:"uris"`
}

// Status is one download as aria2.tellStatus reports it.
type Status struct {
	GID             string   `json:"gid"`
	Status          string   `json:"status"` // active, waiting, paused, error, complete, removed
	TotalLength     string   `json:"totalLength"`
	CompletedLength string   `json:"completedLength"`
	UploadLength    string   `json:"uploadLength"`
	DownloadSpeed   string   `json:"downloadSpeed"`
	UploadSpeed     string   `json:"uploadSpeed"`
	Connections     string   `json:"connections"`
	NumSeeders      string   `json:"numSeeders"`
	Seeder          string   `json:"seeder"`
	PieceLength     string   `json:"pieceLength"`
	NumPieces       string   `json:"numPieces"`
	Bitfield        string   `json:"bitfield"`
	ErrorCode       string   `json:"errorCode"`
	ErrorMessage    string   `json:"errorMessage"`
	Dir             string   `json:"dir"`
	Files           []File   `json:"files"`
	Following       string   `json:"following"`
	FollowedBy      []string `json:"followedBy"`
	BelongsTo       string   `json:"belongsTo"`
	InfoHash        string   `json:"infoHash"`
}

func (s Status) Total() int64 {
	if n := parseInt(s.TotalLength); n > 0 {
		return n
	}
	var n int64
	for _, f := range s.Files {
		n += parseInt(f.Length)
	}
	return n
}

func (s Status) Completed() int64 {
	if n := parseInt(s.CompletedLength); n > 0 {
		return n
	}
	var n int64
	for _, f := range s.Files {
		n += parseInt(f.CompletedLength)
	}
	return n
}

func (s Status) Down() int64     { return parseInt(s.DownloadSpeed) }
func (s Status) Uploaded() int64 { return parseInt(s.UploadLength) }
func (s Status) Up() int64       { return parseInt(s.UploadSpeed) }
func (s Status) Error() int      { return int(parseInt(s.ErrorCode)) }
func (s Status) PieceCount() int { return int(parseInt(s.NumPieces)) }
func (s Status) PieceSize() int64 {
	return parseInt(s.PieceLength)
}
func (s Status) ConnectionCount() int {
	return int(parseInt(s.Connections))
}

// Name returns the download's display name: the first file's name, or the
// name the first source URL suggests.
func (s Status) Name() string {
	for _, f := range s.Files {
		if f.Path != "" {
			if base := filepath.Base(f.Path); base != "." && base != string(filepath.Separator) {
				return base
			}
		}
		for _, u := range f.URIs {
			if name := NameFromURI(u.URI); name != "" {
				return name
			}
		}
	}
	return s.GID
}

// Sources returns the download's source URLs.
func (s Status) Sources() []string {
	var out []string
	seen := map[string]bool{}
	for _, f := range s.Files {
		for _, u := range f.URIs {
			if u.URI != "" && !seen[u.URI] {
				seen[u.URI] = true
				out = append(out, u.URI)
			}
		}
	}
	return out
}

// Host returns the host of the first source, for the list's subtitle.
func (s Status) Host() string {
	for _, u := range s.Sources() {
		parsed, err := url.Parse(u)
		if err == nil && parsed.Host != "" {
			return parsed.Host
		}
	}
	return ""
}

// NameFromURI guesses a file name from a URL.
func NameFromURI(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	base := path.Base(u.Path)
	if base == "." || base == "/" {
		return ""
	}
	if name, err := url.PathUnescape(base); err == nil {
		base = name
	}
	return base
}

// Version is aria2's version reply.
type Version struct {
	Version         string   `json:"version"`
	EnabledFeatures []string `json:"enabledFeatures"`
}

// SessionInfo is aria2.getSessionInfo's reply.
type SessionInfo struct {
	SessionID string `json:"sessionId"`
}

func parseInt(s string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return n
}
