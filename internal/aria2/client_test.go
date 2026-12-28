package aria2

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCallAddsTokenAndDecodes(t *testing.T) {
	var got struct {
		Method string `json:"method"`
		Params []any  `json:"params"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content type = %q", r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":{"version":"1.37.0"}}`))
	}))
	defer srv.Close()

	c := NewClient("127.0.0.1", 6800, "secret")
	c.endpoint = srv.URL + "/jsonrpc"
	var v Version
	if err := c.Call(context.Background(), "aria2.getVersion", nil, &v); err != nil {
		t.Fatal(err)
	}
	if v.Version != "1.37.0" {
		t.Fatalf("version = %q", v.Version)
	}
	if got.Method != "aria2.getVersion" {
		t.Fatalf("method = %q", got.Method)
	}
	if len(got.Params) != 1 || got.Params[0] != "token:secret" {
		t.Fatalf("params = %#v", got.Params)
	}
}

func TestCallWithoutSecret(t *testing.T) {
	var got []any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params []any `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		got = req.Params
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
	}))
	defer srv.Close()

	c := NewClient("127.0.0.1", 6800, "")
	c.endpoint = srv.URL + "/jsonrpc"
	if err := c.Call(context.Background(), "aria2.pauseAll", nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("params = %#v, want none", got)
	}
}

func TestRPCErrorAndUnauthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","error":{"code":1,"message":"Unauthorized"}}`))
	}))
	defer srv.Close()

	c := NewClient("127.0.0.1", 6800, "bad")
	c.endpoint = srv.URL + "/jsonrpc"
	var v Version
	err := c.Call(context.Background(), "aria2.getVersion", nil, &v)
	if err == nil {
		t.Fatal("expected an error")
	}
	if !IsUnauthorized(err) {
		t.Fatalf("IsUnauthorized(%v) = false", err)
	}
	var rpc *RPCError
	if !errors.As(err, &rpc) || rpc.Code != 1 {
		t.Fatalf("not an RPCError: %v", err)
	}
}

func TestAddURIParams(t *testing.T) {
	var params []any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params []any `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		params = req.Params
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"gid1"}`))
	}))
	defer srv.Close()

	c := NewClient("127.0.0.1", 6800, "s")
	c.endpoint = srv.URL + "/jsonrpc"
	gid, err := c.AddURI(context.Background(), []string{"https://example.com/a"}, map[string]any{"dir": "/tmp"})
	if err != nil {
		t.Fatal(err)
	}
	if gid != "gid1" {
		t.Fatalf("gid = %q", gid)
	}
	if len(params) != 3 || params[0] != "token:s" {
		t.Fatalf("params = %#v", params)
	}
	uris, ok := params[1].([]any)
	if !ok || len(uris) != 1 || uris[0] != "https://example.com/a" {
		t.Fatalf("uris = %#v", params[1])
	}
}

func TestStatusHelpers(t *testing.T) {
	s := Status{
		TotalLength:     "100",
		CompletedLength: "40",
		DownloadSpeed:   "10",
		Files: []File{{
			Path:   "/tmp/hello.zip",
			Length: "100",
			URIs:   []URI{{URI: "https://example.com/download/hello.zip"}},
		}},
	}
	if s.Total() != 100 || s.Completed() != 40 || s.Down() != 10 {
		t.Fatalf("status = %+v", s)
	}
	if s.Name() != "hello.zip" {
		t.Fatalf("name = %q", s.Name())
	}
	if s.Host() != "example.com" {
		t.Fatalf("host = %q", s.Host())
	}
	if NameFromURI("https://example.com/a%20b.iso") != "a b.iso" {
		t.Fatalf("decoded name = %q", NameFromURI("https://example.com/a%20b.iso"))
	}
	if ErrorText(9) == "" || ErrorText(999) == "" {
		t.Fatal("error text missing")
	}
}

func TestUnauthorizedHTTP400(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","error":{"code":1,"message":"Unauthorized"}}`))
	}))
	defer srv.Close()

	c := NewClient("127.0.0.1", 6800, "bad")
	c.endpoint = srv.URL + "/jsonrpc"
	_, err := c.Version(context.Background())
	if err == nil || !IsUnauthorized(err) {
		t.Fatalf("err = %v, want an unauthorized RPC error", err)
	}
}

func TestTellAllBatches(t *testing.T) {
	var reqs []struct {
		ID     string `json:"id"`
		Method string `json:"method"`
		Params []any  `json:"params"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&reqs); err != nil {
			t.Error(err)
			return
		}
		// Answered out of order on purpose: results match by id.
		_, _ = w.Write([]byte(`[
			{"jsonrpc":"2.0","id":"stopped","result":[]},
			{"jsonrpc":"2.0","id":"active","result":[{"gid":"a","status":"active"}]},
			{"jsonrpc":"2.0","id":"waiting","result":[{"gid":"w","status":"waiting"}]}
		]`))
	}))
	defer srv.Close()

	c := NewClient("127.0.0.1", 6800, "secret")
	c.endpoint = srv.URL + "/jsonrpc"
	active, waiting, stopped, err := c.TellAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 || active[0].GID != "a" {
		t.Fatalf("active = %+v", active)
	}
	if len(waiting) != 1 || waiting[0].GID != "w" {
		t.Fatalf("waiting = %+v", waiting)
	}
	if len(stopped) != 0 {
		t.Fatalf("stopped = %+v", stopped)
	}
	if len(reqs) != 3 {
		t.Fatalf("batch has %d calls, want 3", len(reqs))
	}
	for _, req := range reqs {
		if len(req.Params) == 0 || req.Params[0] != "token:secret" {
			t.Errorf("%s params = %#v, want the token first", req.Method, req.Params)
		}
	}
}

func TestTellAllFault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[
			{"jsonrpc":"2.0","id":"active","result":[]},
			{"jsonrpc":"2.0","id":"waiting","error":{"code":1,"message":"Unauthorized"}},
			{"jsonrpc":"2.0","id":"stopped","result":[]}
		]`))
	}))
	defer srv.Close()

	c := NewClient("127.0.0.1", 6800, "secret")
	c.endpoint = srv.URL + "/jsonrpc"
	if _, _, _, err := c.TellAll(context.Background()); err == nil {
		t.Fatal("TellAll accepted a fault")
	}
}

func TestNewClientTrimsSecret(t *testing.T) {
	var params []any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params []any `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		params = req.Params
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"OK"}`))
	}))
	defer srv.Close()

	c := NewClient("127.0.0.1", 6800, " secret\n")
	c.endpoint = srv.URL + "/jsonrpc"
	if err := c.Call(context.Background(), "aria2.pauseAll", nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(params) == 0 || params[0] != "token:secret" {
		t.Fatalf("params = %#v, want the trimmed token", params)
	}
}

func TestAddURIAtPosition(t *testing.T) {
	var params []any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params []any `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		params = req.Params
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"ariago","result":"gid"}`))
	}))
	defer srv.Close()

	c := NewClient("127.0.0.1", 6800, "s")
	c.endpoint = srv.URL + "/jsonrpc"
	if _, err := c.AddURIAt(context.Background(), []string{"https://example.com/a"}, nil, 2); err != nil {
		t.Fatal(err)
	}
	if len(params) != 4 || params[3] != float64(2) {
		t.Fatalf("params = %#v, want a position after the options", params)
	}
}

func TestIsNotFound(t *testing.T) {
	if !IsNotFound(&RPCError{Code: 1, Message: "GID abc is not found"}) {
		t.Fatal("GID not found should be recognized")
	}
	if IsNotFound(&RPCError{Code: 1, Message: "Unauthorized"}) {
		t.Fatal("unauthorized is not a not-found error")
	}
	if IsNotFound(nil) {
		t.Fatal("nil is not a not-found error")
	}
}
