package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/wukgdu/ariago/internal/aria2"
)

func TestEditAddForm(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	task := &Task{
		GID: "g", Name: "file.iso", Status: "paused", Dir: "/data",
		Sources: []string{"https://a.example/file.iso", "https://b.example/file.iso"},
	}
	opts := map[string]string{
		"dir":                       "/other",
		"out":                       "custom.bin",
		"split":                     "8",
		"max-connection-per-server": "6",
		"min-split-size":            "4194304",
		"max-download-limit":        "5242880",
		"referer":                   "https://ref.example/",
		"user-agent":                "UA",
		"header":                    "X-Test: 1\nCookie: a=b\n",
		"all-proxy":                 "http://127.0.0.1:7890/",
		"all-proxy-user":            "pu",
		"all-proxy-passwd":          "pp",
		"http-user":                 "hu",
		"http-passwd":               "hp",
		"ftp-user":                  "fu",
		"ftp-passwd":                "fp",
		"pause":                     "true",
	}

	f := a.editAddForm(task, opts)
	if f.URLs != "https://a.example/file.iso\nhttps://b.example/file.iso" || !f.Mirror {
		t.Errorf("URLs = %q mirror = %v", f.URLs, f.Mirror)
	}
	if f.Dir != "/other" || f.Out != "custom.bin" || f.Split != 8 || f.MaxConn != 6 {
		t.Errorf("dir/out/split/maxconn = %q/%q/%d/%d", f.Dir, f.Out, f.Split, f.MaxConn)
	}
	if f.MinSplit != "4M" || f.Speed != "5M" {
		t.Errorf("min split/speed = %q/%q", f.MinSplit, f.Speed)
	}
	if f.Referer != "https://ref.example/" || f.UserAgent != "UA" || f.Cookie != "a=b" {
		t.Errorf("referer/ua/cookie = %q/%q/%q", f.Referer, f.UserAgent, f.Cookie)
	}
	if f.Proxy != "http://127.0.0.1:7890/" || f.ProxyUser != "pu" || f.ProxyPass != "pp" {
		t.Errorf("proxy = %q/%q/%q", f.Proxy, f.ProxyUser, f.ProxyPass)
	}
	if f.User != "hu" || f.Pass != "hp" || f.FTPUser != "fu" || f.FTPPass != "fp" {
		t.Errorf("credentials = %q/%q/%q/%q", f.User, f.Pass, f.FTPUser, f.FTPPass)
	}
	if !f.StartPaused || !f.Advanced {
		t.Errorf("startPaused = %v advanced = %v", f.StartPaused, f.Advanced)
	}

	noOpts := a.editAddForm(&Task{GID: "g", Name: "x", Dir: "/data", Sources: []string{"https://x"}}, nil)
	if noOpts.Dir != "/data" {
		t.Errorf("dir without options = %q, want the task folder", noOpts.Dir)
	}
}

func TestEditAndResumeSequence(t *testing.T) {
	var mu sync.Mutex
	var events []string
	removed := false
	var gotOpts map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var one struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(body, &one); err == nil && one.Method != "" {
			mu.Lock()
			switch one.Method {
			case "aria2.tellStatus":
				status := "active"
				if removed {
					status = "removed"
				}
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{"status":"` + status + `"}}`))
			case "aria2.getOption":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{"dir":"/data","out":"file.iso"}}`))
			case "aria2.remove":
				events = append(events, "remove")
				removed = true
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"old"}`))
			case "aria2.addUri":
				events = append(events, "add")
				if len(one.Params) > 2 {
					_ = json.Unmarshal(one.Params[2], &gotOpts)
				}
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"new-gid"}`))
			case "aria2.removeDownloadResult":
				events = append(events, "forget")
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			default:
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			}
			mu.Unlock()
			return
		}
		_, _ = w.Write([]byte(`[
			{"jsonrpc":"2.0","id":"active","result":[]},
			{"jsonrpc":"2.0","id":"waiting","result":[]},
			{"jsonrpc":"2.0","id":"stopped","result":[]}
		]`))
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(u.Port())
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.setRPC(nil, aria2.NewClient("127.0.0.1", port, "secret"), "1.37.0")
	a.hist.Record(HistoryEntry{GID: "old", Name: "file.iso", Status: "active"})

	opts := map[string]any{"dir": "/data", "out": "file.iso", "continue": "true", "auto-file-renaming": "false"}
	a.editAndResume("old", []string{"https://example.com/file.iso"}, opts)

	mu.Lock()
	defer mu.Unlock()
	if len(events) < 2 || events[0] != "remove" || events[1] != "add" {
		t.Fatalf("events = %v, want the old task stopped before the new one", events)
	}
	if gotOpts["out"] != "file.iso" || gotOpts["continue"] != "true" || gotOpts["auto-file-renaming"] != "false" {
		t.Fatalf("add options = %v, want resume in place", gotOpts)
	}
	if entries := a.hist.Entries(); len(entries) != 0 {
		t.Fatalf("history still has %d entries", len(entries))
	}
}

func TestEditRollsBackOnFailure(t *testing.T) {
	var mu sync.Mutex
	removed := false
	adds := 0
	var addOpts []map[string]any
	var events []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var one struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(body, &one); err == nil && one.Method != "" {
			mu.Lock()
			defer mu.Unlock()
			switch one.Method {
			case "aria2.tellStatus":
				status := "active"
				if removed {
					status = "removed"
				}
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{"status":"` + status + `"}}`))
			case "aria2.getOption":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{
					"dir":"/data","out":"file.iso","all-proxy":"http://old:7890/",
					"http-user":"u","split":"4"
				}}`))
			case "aria2.remove":
				events = append(events, "remove")
				removed = true
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"old"}`))
			case "aria2.addUri":
				events = append(events, "add")
				adds++
				var o map[string]any
				if len(one.Params) > 2 {
					_ = json.Unmarshal(one.Params[2], &o)
				}
				addOpts = append(addOpts, o)
				if adds == 1 {
					_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","error":{"code":1,"message":"bad option"}}`))
				} else {
					_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"restored"}`))
				}
			case "aria2.removeDownloadResult":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			default:
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			}
			return
		}
		_, _ = w.Write([]byte(`[
			{"jsonrpc":"2.0","id":"active","result":[]},
			{"jsonrpc":"2.0","id":"waiting","result":[]},
			{"jsonrpc":"2.0","id":"stopped","result":[]}
		]`))
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(u.Port())
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.setRPC(nil, aria2.NewClient("127.0.0.1", port, "secret"), "1.37.0")

	opts := map[string]any{
		"dir": "/data", "out": "file.iso", "continue": "true",
		"auto-file-renaming": "false", "all-proxy": "not a proxy",
	}
	a.editAndResume("old", []string{"https://example.com/file.iso"}, opts)

	mu.Lock()
	defer mu.Unlock()
	if adds != 2 {
		t.Fatalf("adds = %d, want the failed edit and the rollback", adds)
	}
	if len(events) < 3 || events[0] != "remove" || events[1] != "add" || events[2] != "add" {
		t.Fatalf("events = %v, want remove then two adds", events)
	}
	restored := addOpts[1]
	for k, want := range map[string]any{
		"out":       "file.iso",
		"continue":  "true",
		"all-proxy": "http://old:7890/",
		"http-user": "u",
		"split":     "4",
		"pause":     "false",
	} {
		if restored[k] != want {
			t.Errorf("restored %s = %v, want %v", k, restored[k], want)
		}
	}
}

func TestEditKeepsLinkWhenRollbackFails(t *testing.T) {
	var mu sync.Mutex
	removed := false

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var one struct {
			Method string `json:"method"`
		}
		if err := json.Unmarshal(body, &one); err == nil && one.Method != "" {
			mu.Lock()
			defer mu.Unlock()
			switch one.Method {
			case "aria2.tellStatus":
				status := "active"
				if removed {
					status = "removed"
				}
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{
					"gid":"old","status":"` + status + `","dir":"/data",
					"totalLength":"100","completedLength":"50",
					"files":[{"index":"1","path":"/data/file.iso","length":"100","completedLength":"50",
						"uris":[{"uri":"https://example.com/file.iso","status":"used"}]}]
				}}`))
			case "aria2.getOption":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{"dir":"/data","out":"file.iso"}}`))
			case "aria2.remove":
				removed = true
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"old"}`))
			case "aria2.addUri":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","error":{"code":1,"message":"bad option"}}`))
			default:
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			}
			return
		}
		_, _ = w.Write([]byte(`[
			{"jsonrpc":"2.0","id":"active","result":[]},
			{"jsonrpc":"2.0","id":"waiting","result":[]},
			{"jsonrpc":"2.0","id":"stopped","result":[]}
		]`))
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(u.Port())
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.setRPC(nil, aria2.NewClient("127.0.0.1", port, "secret"), "1.37.0")

	opts := map[string]any{"dir": "/data", "out": "file.iso", "all-proxy": "not a proxy"}
	a.editAndResume("old", []string{"https://example.com/file.iso"}, opts)

	entries := a.hist.Entries()
	if len(entries) != 1 {
		t.Fatalf("history has %d entries, want the link kept", len(entries))
	}
	e := entries[0]
	if e.Status != "error" || len(e.URIs) != 1 || e.URIs[0] != "https://example.com/file.iso" {
		t.Fatalf("history entry = %+v, want a failed task with its link", e)
	}
}

func TestEditAfterCompletionKeepsTask(t *testing.T) {
	var mu sync.Mutex
	removed := make(chan string, 1)
	var addOpts map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var one struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(body, &one); err == nil && one.Method != "" {
			mu.Lock()
			defer mu.Unlock()
			switch one.Method {
			case "aria2.tellStatus":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{
					"gid":"old","status":"complete","dir":"/data","totalLength":"100","completedLength":"100",
					"files":[{"index":"1","path":"/data/file.iso","length":"100","completedLength":"100",
						"uris":[{"uri":"https://example.com/file.iso","status":"used"}]}]
				}}`))
			case "aria2.getOption":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{"dir":"/data","out":"file.iso"}}`))
			case "aria2.addUri":
				if len(one.Params) > 2 {
					_ = json.Unmarshal(one.Params[2], &addOpts)
				}
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"new-gid"}`))
			case "aria2.removeDownloadResult":
				removed <- "called"
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			default:
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			}
			return
		}
		_, _ = w.Write([]byte(`[
			{"jsonrpc":"2.0","id":"active","result":[]},
			{"jsonrpc":"2.0","id":"waiting","result":[]},
			{"jsonrpc":"2.0","id":"stopped","result":[]}
		]`))
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(u.Port())
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.setRPC(nil, aria2.NewClient("127.0.0.1", port, "secret"), "1.37.0")
	a.hist.Record(HistoryEntry{GID: "old", Name: "file.iso", Status: "complete"})

	opts := map[string]any{"dir": "/data", "out": "file.iso", "continue": "true"}
	a.editAndResume("old", []string{"https://example.com/file.iso"}, opts)

	mu.Lock()
	got := addOpts
	mu.Unlock()
	if got["continue"] != "false" || got["auto-file-renaming"] != "true" {
		t.Fatalf("add options = %v, want a copy of the finished file", got)
	}
	select {
	case <-removed:
		t.Fatal("editing a finished task removed the old result")
	case <-time.After(200 * time.Millisecond):
	}
	if entries := a.hist.Entries(); len(entries) != 1 || entries[0].GID != "old" {
		t.Fatalf("history = %+v, want the finished task kept", entries)
	}
}

func TestRecordEditRecovery(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	urls := []string{"https://example.com/file.iso"}
	st := aria2.Status{
		GID: "old", Dir: "/data", TotalLength: "100", CompletedLength: "50",
		Files: []aria2.File{{
			Path: "/data/file.iso", Length: "100", CompletedLength: "50",
			URIs: []aria2.URI{{URI: "https://example.com/file.iso"}},
		}},
	}
	a.recordEditRecovery("old", st, urls)

	entries := a.hist.Entries()
	if len(entries) != 1 {
		t.Fatalf("history has %d entries, want the recovery record", len(entries))
	}
	e := entries[0]
	if e.GID != "old" || e.Status != "error" || len(e.URIs) != 1 || e.URIs[0] != urls[0] {
		t.Fatalf("recovery entry = %+v", e)
	}
	if e.ErrorMessage == "" {
		t.Fatal("recovery entry has no explanation")
	}
}

func TestEditKeepsQueuePosition(t *testing.T) {
	var mu sync.Mutex
	var position json.RawMessage
	removed := false

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var one struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(body, &one); err == nil && one.Method != "" {
			mu.Lock()
			defer mu.Unlock()
			switch one.Method {
			case "aria2.tellStatus":
				status := "paused"
				if removed {
					status = "removed"
				}
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{"status":"` + status + `"}}`))
			case "aria2.tellWaiting":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":[
					{"gid":"a","status":"waiting"},{"gid":"b","status":"waiting"},{"gid":"old","status":"paused"}
				]}`))
			case "aria2.getOption":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{"dir":"/data","out":"file.iso"}}`))
			case "aria2.remove":
				removed = true
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"old"}`))
			case "aria2.addUri":
				if len(one.Params) > 3 {
					position = json.RawMessage(one.Params[3])
				}
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"new-gid"}`))
			default:
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			}
			return
		}
		_, _ = w.Write([]byte(`[
			{"jsonrpc":"2.0","id":"active","result":[]},
			{"jsonrpc":"2.0","id":"waiting","result":[]},
			{"jsonrpc":"2.0","id":"stopped","result":[]}
		]`))
	}))
	defer srv.Close()

	u, _ := url.Parse(srv.URL)
	port, _ := strconv.Atoi(u.Port())
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.setRPC(nil, aria2.NewClient("127.0.0.1", port, "secret"), "1.37.0")

	opts := map[string]any{"dir": "/data", "out": "file.iso", "continue": "true"}
	a.editAndResume("old", []string{"https://example.com/file.iso"}, opts)

	mu.Lock()
	defer mu.Unlock()
	if string(position) != "2" {
		t.Fatalf("position = %s, want the old waiting index 2", position)
	}
}

func TestEditWaitTimeoutRestoresOldTask(t *testing.T) {
	oldTimeout := editReleaseTimeout
	editReleaseTimeout = 50 * time.Millisecond
	defer func() { editReleaseTimeout = oldTimeout }()

	var mu sync.Mutex
	adds := 0
	var addOpts []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var one struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(body, &one); err == nil && one.Method != "" {
			mu.Lock()
			defer mu.Unlock()
			switch one.Method {
			case "aria2.tellStatus":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{"gid":"old","status":"active","dir":"/data"}}`))
			case "aria2.getOption":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{"dir":"/data","out":"file.iso","all-proxy":"http://old:7890/"}}`))
			case "aria2.remove":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"old"}`))
			case "aria2.addUri":
				adds++
				var o map[string]any
				if len(one.Params) > 2 {
					_ = json.Unmarshal(one.Params[2], &o)
				}
				addOpts = append(addOpts, o)
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"restored"}`))
			case "aria2.removeDownloadResult":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			default:
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			}
			return
		}
		_, _ = w.Write([]byte(`[
			{"jsonrpc":"2.0","id":"active","result":[]},
			{"jsonrpc":"2.0","id":"waiting","result":[]},
			{"jsonrpc":"2.0","id":"stopped","result":[]}
		]`))
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	port, _ := strconv.Atoi(u.Port())
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.setRPC(nil, aria2.NewClient("127.0.0.1", port, "secret"), "1.37.0")

	opts := map[string]any{"dir": "/data", "out": "file.iso", "continue": "true", "auto-file-renaming": "false", "all-proxy": "bad"}
	a.editAndResume("old", []string{"https://example.com/file.iso"}, opts)

	mu.Lock()
	defer mu.Unlock()
	if adds != 1 {
		t.Fatalf("adds = %d, want only the rollback add", adds)
	}
	if addOpts[0]["all-proxy"] != "http://old:7890/" || addOpts[0]["out"] != "file.iso" {
		t.Fatalf("rollback options = %v, want restored old task", addOpts[0])
	}
}
