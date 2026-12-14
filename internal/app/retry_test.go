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

func TestRetryOptions(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())

	failed := &Task{
		Status: "error", Dir: "/data", Name: "file.iso",
		Files: []aria2.File{{Path: "/data/file.iso"}},
	}
	opts := retryOptions(cfg, failed)
	if opts["dir"] != "/data" {
		t.Errorf("dir = %v, want the old folder", opts["dir"])
	}
	if opts["out"] != "file.iso" || opts["auto-file-renaming"] != "false" {
		t.Errorf("failed task should resume its file: %v", opts)
	}

	done := &Task{Status: "complete", Name: "file.iso", Files: []aria2.File{{Path: "/data/file.iso"}}}
	if opts := retryOptions(cfg, done); opts["out"] != "file.iso" || opts["auto-file-renaming"] != "true" || opts["continue"] != "false" {
		t.Errorf("finished task should download a copy of its file: %v", opts)
	}

	multi := &Task{Status: "error", Name: "set", Files: []aria2.File{{Path: "/a"}, {Path: "/b"}}}
	if opts := retryOptions(cfg, multi); opts["out"] != nil {
		t.Errorf("multi-file task should not set out: %v", opts)
	}

	noDir := retryOptions(cfg, &Task{Status: "error", Name: "x.iso"})
	if noDir["dir"] != cfg.DownloadDir {
		t.Errorf("dir = %v, want the download folder", noDir["dir"])
	}
}

// TestRetryReplacesOldEntry checks that retrying adds the download again
// with resume options and drops the old stopped record.
func TestRetryReplacesOldEntry(t *testing.T) {
	var mu sync.Mutex
	var gotOpts map[string]any
	added := make(chan string, 1)
	removed := make(chan string, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var one struct {
			ID     string            `json:"id"`
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(body, &one); err == nil && one.Method != "" {
			switch one.Method {
			case "aria2.addUri":
				var opts map[string]any
				if len(one.Params) > 2 {
					_ = json.Unmarshal(one.Params[2], &opts)
				}
				mu.Lock()
				gotOpts = opts
				mu.Unlock()
				added <- "new-gid"
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"new-gid"}`))
			case "aria2.getOption":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{
					"http-user":"u","http-passwd":"p",
					"all-proxy":"http://127.0.0.1:7890/","all-proxy-user":"pu","all-proxy-passwd":"pp",
					"referer":"https://example.com/","user-agent":"UA","header":"Cookie: a=b\n",
					"split":"4","max-connection-per-server":"2","min-split-size":"2097152"
				}}`))
			case "aria2.removeDownloadResult":
				var gid string
				if len(one.Params) > 1 {
					_ = json.Unmarshal(one.Params[1], &gid)
				}
				removed <- gid
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			default:
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
			}
			return
		}
		// A poll's batch: report no downloads.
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
	client := aria2.NewClient("127.0.0.1", port, "secret")

	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.setRPC(nil, client, "1.37.0")
	task := &Task{
		GID: "old", Name: "file.iso", Status: "error", Dir: "/data",
		Sources: []string{"https://example.com/file.iso"},
		Files:   []aria2.File{{Path: "/data/file.iso"}},
	}
	a.tasks = append(a.tasks, task)
	a.byGID[task.GID] = task
	a.selected.Set(task.GID)
	a.hist.Record(HistoryEntry{GID: "old", Name: "file.iso", Status: "error"})

	a.RetrySelected()

	select {
	case <-added:
	case <-time.After(3 * time.Second):
		t.Fatal("retry did not add the download")
	}
	mu.Lock()
	opts := gotOpts
	mu.Unlock()
	if opts["out"] != "file.iso" || opts["auto-file-renaming"] != "false" || opts["continue"] != "true" {
		t.Fatalf("retry options = %v, want resume in place", opts)
	}
	for k, want := range map[string]string{
		"http-user":                 "u",
		"http-passwd":               "p",
		"all-proxy":                 "http://127.0.0.1:7890/",
		"all-proxy-user":            "pu",
		"all-proxy-passwd":          "pp",
		"referer":                   "https://example.com/",
		"user-agent":                "UA",
		"split":                     "4",
		"max-connection-per-server": "2",
		"min-split-size":            "2097152",
	} {
		if opts[k] != want {
			t.Errorf("%s = %v, want the stopped task's %v", k, opts[k], want)
		}
	}
	if h, ok := opts["header"].([]any); !ok || len(h) != 1 || h[0] != "Cookie: a=b" {
		t.Errorf("header = %#v, want the copied cookie header", opts["header"])
	}

	select {
	case gid := <-removed:
		if gid != "old" {
			t.Fatalf("removed %q, want the old gid", gid)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("retry did not remove the old stopped record")
	}
	if entries := a.hist.Entries(); len(entries) != 0 {
		t.Fatalf("history still has %d entries", len(entries))
	}

	// Let the refresh the retry asked for finish before the server closes.
	time.Sleep(100 * time.Millisecond)
}

// TestRetryKeepsCompletedTask checks that re-downloading a finished task
// adds a copy without removing the old task or its history.
func TestRetryKeepsCompletedTask(t *testing.T) {
	added := make(chan string, 1)
	removed := make(chan string, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var one struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(body, &one); err == nil && one.Method != "" {
			switch one.Method {
			case "aria2.getOption":
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{"all-proxy":"http://127.0.0.1:7890/"}}`))
			case "aria2.addUri":
				added <- "new-gid"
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
	task := &Task{
		GID: "old", Name: "file.iso", Status: "complete", Dir: "/data",
		Sources: []string{"https://example.com/file.iso"},
		Files:   []aria2.File{{Path: "/data/file.iso"}},
	}
	a.tasks = append(a.tasks, task)
	a.byGID[task.GID] = task
	a.selected.Set(task.GID)
	a.hist.Record(HistoryEntry{GID: "old", Name: "file.iso", Status: "complete"})

	a.RetrySelected()

	select {
	case <-added:
	case <-time.After(3 * time.Second):
		t.Fatal("completed task was not re-added")
	}
	select {
	case <-removed:
		t.Fatal("re-downloading a completed task removed the old one")
	case <-time.After(300 * time.Millisecond):
	}
	if entries := a.hist.Entries(); len(entries) != 1 || entries[0].GID != "old" {
		t.Fatalf("history = %+v, want the completed task kept", entries)
	}

	time.Sleep(100 * time.Millisecond)
}
