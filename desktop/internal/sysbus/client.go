package sysbus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultHost is the KPN Box 12 LAN address.
	DefaultHost = "http://192.168.2.254"
	// ContentTypeCall is the standard sah-ws-4 call envelope. application/json is rejected.
	ContentTypeCall = "application/x-sah-ws-4-call+json"
	// ContentTypeLogin is the variant the WebUI uses for createContext.
	ContentTypeLogin = "application/x-sah-ws-4-call+js"
	// DefaultTimeout bounds a single HTTP exchange.
	DefaultTimeout = 10 * time.Second

	maxBodyBytes = 64 << 20
)

// Client talks to one box. It is safe for concurrent use. Unauthenticated
// calls go through Call; authenticated calls go through a Session obtained
// from a SessionManager.
type Client struct {
	baseURL string
	wsURL   string
	http    *http.Client
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient replaces the default keep-alive HTTP client (used by tests).
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.http = h }
}

// NewClient returns a client for host, which may be a bare address
// ("192.168.2.254") or a URL ("http://192.168.2.254").
func NewClient(host string, opts ...Option) (*Client, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		host = DefaultHost
	}
	if !strings.Contains(host, "://") {
		host = "http://" + host
	}
	u, err := url.Parse(host)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("sysbus: invalid host %q", host)
	}
	base := strings.TrimRight(u.Scheme+"://"+u.Host, "/")
	c := &Client{
		baseURL: base,
		wsURL:   base + "/ws",
		http: &http.Client{
			Timeout: DefaultTimeout,
			Transport: &http.Transport{
				Proxy:               nil, // the box is always on the LAN; never route it through a proxy
				DialContext:         (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
				MaxIdleConnsPerHost: 4,
				IdleConnTimeout:     30 * time.Second,
			},
		},
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// BaseURL returns the normalized box URL, for display.
func (c *Client) BaseURL() string { return c.baseURL }

// Call invokes service:method without authentication (Tier 1). Objects the
// anonymous ACL cannot read answer with ErrPermission.
func (c *Client) Call(ctx context.Context, service, method string, params any) (Result, error) {
	return c.call(ctx, service, method, params, nil)
}

// Introspect performs GET /ws/<objectPath> without authentication and returns
// the recursive PCB schema and values.
func (c *Client) Introspect(ctx context.Context, objectPath string) (json.RawMessage, error) {
	return c.introspect(ctx, objectPath, nil)
}

type rpcRequest struct {
	Service    string `json:"service"`
	Method     string `json:"method"`
	Parameters any    `json:"parameters"`
}

func (c *Client) call(ctx context.Context, service, method string, params any, auth *authState) (Result, error) {
	h := http.Header{}
	h.Set("Content-Type", ContentTypeCall)
	if auth != nil {
		auth.apply(h)
	}
	status, _, body, err := c.post(ctx, service, method, params, h)
	if err != nil {
		return Result{}, err
	}
	if status != http.StatusOK {
		// Prefer the PCB error when the box sends an error envelope with a non-200 code.
		var rpc *RPCError
		if _, perr := parseEnvelope(service, method, body); errors.As(perr, &rpc) {
			return Result{}, rpc
		}
		return Result{}, &HTTPError{Service: service, Method: method, StatusCode: status}
	}
	return parseEnvelope(service, method, body)
}

// post sends one JSON-RPC request and returns the raw answer.
func (c *Client) post(ctx context.Context, service, method string, params any, h http.Header) (int, http.Header, []byte, error) {
	if params == nil {
		params = struct{}{}
	}
	payload, err := json.Marshal(rpcRequest{Service: service, Method: method, Parameters: params})
	if err != nil {
		return 0, nil, nil, fmt.Errorf("sysbus: %s:%s: encode parameters: %w", service, method, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.wsURL, bytes.NewReader(payload))
	if err != nil {
		return 0, nil, nil, fmt.Errorf("sysbus: %s:%s: %w", service, method, err)
	}
	req.Header = h
	return c.do(req, service, method)
}

func (c *Client) introspect(ctx context.Context, objectPath string, auth *authState) (json.RawMessage, error) {
	p := strings.ReplaceAll(strings.Trim(objectPath, "."), ".", "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.wsURL+"/"+p, nil)
	if err != nil {
		return nil, fmt.Errorf("sysbus: introspect %s: %w", objectPath, err)
	}
	if auth != nil {
		auth.apply(req.Header)
	}
	status, _, body, err := c.do(req, objectPath, "GET")
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, &HTTPError{Service: objectPath, Method: "GET", StatusCode: status}
	}
	fixed := repairIntrospection(body)
	var probe struct {
		Errors []wireError `json:"errors"`
	}
	if err := json.Unmarshal(fixed, &probe); err != nil {
		return nil, fmt.Errorf("%w: introspect %s: %v", ErrParse, objectPath, err)
	}
	if len(probe.Errors) > 0 && !bytes.Contains(fixed, []byte(`"objectInfo"`)) {
		e := probe.Errors[0]
		return nil, &RPCError{Service: objectPath, Method: "GET", Code: e.Error, Description: e.Description, Info: e.Info}
	}
	return fixed, nil
}

func (c *Client) do(req *http.Request, service, method string) (int, http.Header, []byte, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, nil, classifyTransportError(req.Context(), service, method, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return 0, nil, nil, classifyTransportError(req.Context(), service, method, err)
	}
	return resp.StatusCode, resp.Header, body, nil
}

func classifyTransportError(ctx context.Context, service, method string, err error) error {
	if ctx.Err() != nil && errors.Is(err, context.Canceled) {
		return err
	}
	var ne net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
		return fmt.Errorf("%w: %s:%s: %w", ErrTimeout, service, method, err)
	}
	return fmt.Errorf("%w: %s:%s: %w", ErrConnection, service, method, err)
}
