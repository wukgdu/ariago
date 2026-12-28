// Package aria2 is a small JSON-RPC client and process manager for aria2c.
package aria2

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Client talks to aria2's JSON-RPC endpoint.
type Client struct {
	endpoint string
	secret   string
	hc       *http.Client
}

// NewClient returns a client for the aria2 at host:port. The secret may be
// empty for an aria2 started without --rpc-secret.
func NewClient(host string, port int, secret string) *Client {
	if host == "" {
		host = "127.0.0.1"
	}
	return &Client{
		endpoint: "http://" + net.JoinHostPort(host, fmt.Sprint(port)) + "/jsonrpc",
		secret:   strings.TrimSpace(secret),
		hc:       &http.Client{Timeout: 20 * time.Second},
	}
}

// Endpoint is the JSON-RPC URL the client posts to.
func (c *Client) Endpoint() string { return c.endpoint }

// RPCError is an error aria2 itself returned.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RPCError) Error() string {
	return fmt.Sprintf("aria2: %s (code %d)", e.Message, e.Code)
}

// IsUnauthorized reports whether err is aria2 rejecting the RPC secret.
func IsUnauthorized(err error) bool {
	var rpc *RPCError
	if !errors.As(err, &rpc) {
		return false
	}
	return strings.Contains(strings.ToLower(rpc.Message), "unauthorized")
}

// IsRPCError reports whether aria2 answered with a JSON-RPC error.
func IsRPCError(err error) bool {
	var rpc *RPCError
	return errors.As(err, &rpc)
}

// IsNotFound reports whether aria2 says the GID or result does not exist.
func IsNotFound(err error) bool {
	var rpc *RPCError
	if !errors.As(err, &rpc) {
		return false
	}
	msg := strings.ToLower(rpc.Message)
	return strings.Contains(msg, "not found") || strings.Contains(msg, "no such download")
}

type request struct {
	JSONRPC string `json:"jsonrpc"`
	ID      string `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type response struct {
	ID     string          `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *RPCError       `json:"error"`
}

// post sends payload and returns the answer body with its HTTP status, so
// callers can read an RPC error aria2 sends with a non-200 answer.
func (c *Client) post(ctx context.Context, payload any) ([]byte, int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return data, resp.StatusCode, nil
}

// withToken puts the RPC secret first, as aria2 expects.
func (c *Client) withToken(params []any) []any {
	if c.secret == "" {
		return params
	}
	return append([]any{"token:" + c.secret}, params...)
}

// Call invokes one aria2 method. params may be nil.
func (c *Client) Call(ctx context.Context, method string, params []any, out any) error {
	if params == nil {
		params = []any{}
	}
	data, status, err := c.post(ctx, request{
		JSONRPC: "2.0",
		ID:      "ariago",
		Method:  method,
		Params:  c.withToken(params),
	})
	if err != nil {
		return err
	}
	var env response
	parseErr := json.Unmarshal(data, &env)
	if parseErr == nil && env.Error != nil {
		return env.Error
	}
	if status != http.StatusOK {
		return statusError(status, data)
	}
	if parseErr != nil {
		return fmt.Errorf("aria2: 无法解析响应: %w", parseErr)
	}
	if out == nil || len(env.Result) == 0 || string(env.Result) == "null" {
		return nil
	}
	return json.Unmarshal(env.Result, out)
}

func statusError(status int, data []byte) error {
	return fmt.Errorf("aria2: HTTP %d %s: %s", status, http.StatusText(status), strings.TrimSpace(string(data)))
}

// TellAll lists active, waiting and stopped downloads in one JSON-RPC
// batch, so a poll is one request instead of three.
func (c *Client) TellAll(ctx context.Context) (active, waiting, stopped []Status, err error) {
	reqs := []request{
		{JSONRPC: "2.0", ID: "active", Method: "aria2.tellActive", Params: c.withToken(nil)},
		{JSONRPC: "2.0", ID: "waiting", Method: "aria2.tellWaiting", Params: c.withToken([]any{0, 200})},
		{JSONRPC: "2.0", ID: "stopped", Method: "aria2.tellStopped", Params: c.withToken([]any{0, 100})},
	}
	data, status, err := c.post(ctx, reqs)
	if err != nil {
		return nil, nil, nil, err
	}
	var resps []response
	if err := json.Unmarshal(data, &resps); err != nil {
		// A non-200 answer carries one error object, as an unauthorized
		// batch does, rather than the list of results.
		var env response
		if json.Unmarshal(data, &env) == nil && env.Error != nil {
			return nil, nil, nil, env.Error
		}
		if status != http.StatusOK {
			return nil, nil, nil, statusError(status, data)
		}
		return nil, nil, nil, fmt.Errorf("aria2: 无法解析批量响应: %w", err)
	}
	if status != http.StatusOK {
		return nil, nil, nil, statusError(status, data)
	}
	if len(resps) != len(reqs) {
		return nil, nil, nil, fmt.Errorf("aria2: 批量响应有 %d 个结果，期望 %d", len(resps), len(reqs))
	}
	for _, resp := range resps {
		if resp.Error != nil {
			return nil, nil, nil, resp.Error
		}
		var out any
		switch resp.ID {
		case "active":
			out = &active
		case "waiting":
			out = &waiting
		case "stopped":
			out = &stopped
		default:
			continue
		}
		if len(resp.Result) == 0 || string(resp.Result) == "null" {
			continue
		}
		if err := json.Unmarshal(resp.Result, out); err != nil {
			return nil, nil, nil, err
		}
	}
	return active, waiting, stopped, nil
}

// Version returns aria2's version.
func (c *Client) Version(ctx context.Context) (Version, error) {
	var v Version
	if err := c.Call(ctx, "aria2.getVersion", nil, &v); err != nil {
		return v, err
	}
	if v.Version == "" {
		return v, errors.New("aria2: 响应不是 aria2 的版本信息")
	}
	return v, nil
}

// GlobalStat returns the global transfer status.
func (c *Client) GlobalStat(ctx context.Context) (GlobalStat, error) {
	var g GlobalStat
	err := c.Call(ctx, "aria2.getGlobalStat", nil, &g)
	return g, err
}

// TellActive lists active downloads.
func (c *Client) TellActive(ctx context.Context) ([]Status, error) {
	var list []Status
	err := c.Call(ctx, "aria2.tellActive", nil, &list)
	return list, err
}

// TellWaiting lists waiting and paused downloads.
func (c *Client) TellWaiting(ctx context.Context, offset, num int) ([]Status, error) {
	var list []Status
	err := c.Call(ctx, "aria2.tellWaiting", []any{offset, num}, &list)
	return list, err
}

// TellStopped lists completed, failed and removed downloads.
func (c *Client) TellStopped(ctx context.Context, offset, num int) ([]Status, error) {
	var list []Status
	err := c.Call(ctx, "aria2.tellStopped", []any{offset, num}, &list)
	return list, err
}

// TellStatus returns one download.
func (c *Client) TellStatus(ctx context.Context, gid string) (Status, error) {
	var s Status
	err := c.Call(ctx, "aria2.tellStatus", []any{gid}, &s)
	return s, err
}

// AddURI adds one download with one or more mirror URLs.
func (c *Client) AddURI(ctx context.Context, uris []string, opts map[string]any) (string, error) {
	return c.AddURIAt(ctx, uris, opts, -1)
}

// AddURIAt adds one download, at position in the waiting queue when
// position is zero or more; -1 appends it.
func (c *Client) AddURIAt(ctx context.Context, uris []string, opts map[string]any, position int) (string, error) {
	var gid string
	if opts == nil {
		opts = map[string]any{}
	}
	params := []any{uris, opts}
	if position >= 0 {
		params = append(params, position)
	}
	err := c.Call(ctx, "aria2.addUri", params, &gid)
	return gid, err
}

// AddMetalink adds the downloads of a Metalink document.
func (c *Client) AddMetalink(ctx context.Context, data []byte, opts map[string]any) ([]string, error) {
	var gids []string
	if opts == nil {
		opts = map[string]any{}
	}
	encoded := base64.StdEncoding.EncodeToString(data)
	err := c.Call(ctx, "aria2.addMetalink", []any{encoded, opts}, &gids)
	return gids, err
}

// Pause pauses a download.
func (c *Client) Pause(ctx context.Context, gid string) error {
	return c.Call(ctx, "aria2.pause", []any{gid}, nil)
}

// Unpause resumes a paused download.
func (c *Client) Unpause(ctx context.Context, gid string) error {
	return c.Call(ctx, "aria2.unpause", []any{gid}, nil)
}

// Remove removes a download, keeping the partial file.
func (c *Client) Remove(ctx context.Context, gid string) error {
	return c.Call(ctx, "aria2.remove", []any{gid}, nil)
}

// ForceRemove removes a download immediately.
func (c *Client) ForceRemove(ctx context.Context, gid string) error {
	return c.Call(ctx, "aria2.forceRemove", []any{gid}, nil)
}

// PauseAll pauses every active and waiting download.
func (c *Client) PauseAll(ctx context.Context) error {
	return c.Call(ctx, "aria2.pauseAll", nil, nil)
}

// UnpauseAll resumes every paused download.
func (c *Client) UnpauseAll(ctx context.Context) error {
	return c.Call(ctx, "aria2.unpauseAll", nil, nil)
}

// ChangePosition moves a waiting download. how is POS_SET, POS_CUR or POS_END.
func (c *Client) ChangePosition(ctx context.Context, gid string, pos int, how string) error {
	return c.Call(ctx, "aria2.changePosition", []any{gid, pos, how}, nil)
}

// GetOption returns one download's options.
func (c *Client) GetOption(ctx context.Context, gid string) (map[string]string, error) {
	var opts map[string]string
	err := c.Call(ctx, "aria2.getOption", []any{gid}, &opts)
	return opts, err
}

// ChangeOption changes one download's options.
func (c *Client) ChangeOption(ctx context.Context, gid string, opts map[string]any) error {
	return c.Call(ctx, "aria2.changeOption", []any{gid, opts}, nil)
}

// GetGlobalOption returns aria2's global options.
func (c *Client) GetGlobalOption(ctx context.Context) (map[string]string, error) {
	var opts map[string]string
	err := c.Call(ctx, "aria2.getGlobalOption", nil, &opts)
	return opts, err
}

// ChangeGlobalOption changes aria2's global options.
func (c *Client) ChangeGlobalOption(ctx context.Context, opts map[string]any) error {
	return c.Call(ctx, "aria2.changeGlobalOption", []any{opts}, nil)
}

// PurgeDownloadResult clears aria2's stopped downloads.
func (c *Client) PurgeDownloadResult(ctx context.Context) error {
	return c.Call(ctx, "aria2.purgeDownloadResult", nil, nil)
}

// RemoveDownloadResult forgets one stopped download.
func (c *Client) RemoveDownloadResult(ctx context.Context, gid string) error {
	return c.Call(ctx, "aria2.removeDownloadResult", []any{gid}, nil)
}

// SaveSession asks aria2 to save its session file.
func (c *Client) SaveSession(ctx context.Context) error {
	return c.Call(ctx, "aria2.saveSession", nil, nil)
}

// Shutdown asks aria2 to exit once its session is saved.
func (c *Client) Shutdown(ctx context.Context) error {
	return c.Call(ctx, "aria2.shutdown", nil, nil)
}

// ForceShutdown asks aria2 to exit immediately.
func (c *Client) ForceShutdown(ctx context.Context) error {
	return c.Call(ctx, "aria2.forceShutdown", nil, nil)
}

// SessionInfo returns aria2's session id.
func (c *Client) SessionInfo(ctx context.Context) (SessionInfo, error) {
	var info SessionInfo
	err := c.Call(ctx, "aria2.getSessionInfo", nil, &info)
	return info, err
}
