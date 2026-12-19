package sysbus

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const (
	testPassword = "correct-horse"
	// The real cookie name contains '/', and the token is base64 with '+', '/' and '='.
	testCookie = "a2724d9c/sessid=AbC+/dEf123=="
)

type recordedRequest struct {
	Authorization string
	XContext      string
	Cookie        string
	ContentType   string
	Service       string
	Method        string
	Parameters    json.RawMessage
}

// fakeBox emulates mod_sah_ws closely enough to test session safety.
type fakeBox struct {
	t   *testing.T
	srv *httptest.Server

	mu        sync.Mutex
	requests  []recordedRequest
	contexts  int             // contexts issued so far
	live      map[string]bool // open contexts
	logouts   []string        // released context IDs, in order
	authReply map[string]string
	// denyContexts lists context numbers (1-based) whose calls answer error 13.
	denyContexts map[int]bool
	// passThroughLogout makes releaseContext behave as if mod_sah_ws did not
	// intercept it: HTTP 200 with PCB error 196618, context left open.
	passThroughLogout bool
}

func newFakeBox(t *testing.T) *fakeBox {
	t.Helper()
	b := &fakeBox{
		t:            t,
		live:         map[string]bool{},
		denyContexts: map[int]bool{},
		authReply: map[string]string{
			"Time:getTime":                `{"status":true,"data":{"time":"Sun, 13 Dec 2026 16:00:00 GMT+0100"}}`,
			"DeviceInfo.MemoryStatus:get": `{"status":{"Total":1028856,"Free":582392,"Buffered":30348,"Cached":102176}}`,
		},
	}
	b.srv = httptest.NewServer(http.HandlerFunc(b.serve))
	t.Cleanup(b.srv.Close)
	return b
}

func (b *fakeBox) client(t *testing.T) *Client {
	t.Helper()
	c, err := NewClient(b.srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func (b *fakeBox) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var req struct {
		Service    string          `json:"service"`
		Method     string          `json:"method"`
		Parameters json.RawMessage `json:"parameters"`
	}
	if r.Method == http.MethodPost {
		_ = json.Unmarshal(body, &req)
	}
	rec := recordedRequest{
		Authorization: r.Header.Get("Authorization"),
		XContext:      r.Header.Get("X-Context"),
		Cookie:        r.Header.Get("Cookie"),
		ContentType:   r.Header.Get("Content-Type"),
		Service:       req.Service,
		Method:        req.Method,
		Parameters:    req.Parameters,
	}
	b.mu.Lock()
	b.requests = append(b.requests, rec)
	b.mu.Unlock()

	if r.Method == http.MethodGet {
		b.serveIntrospect(w, r)
		return
	}

	switch {
	case rec.Authorization == "X-Sah-Login":
		b.serveLogin(w, req.Parameters)
	case strings.HasPrefix(rec.Authorization, "X-Sah-Logout "):
		ctxID := strings.TrimPrefix(rec.Authorization, "X-Sah-Logout ")
		b.mu.Lock()
		if b.passThroughLogout {
			b.mu.Unlock()
			io.WriteString(w, `{"status":null,"errors":[{"error":196618,"description":"Object or parameter not found","info":"releaseContext"}]}`)
			return
		}
		b.logouts = append(b.logouts, ctxID)
		delete(b.live, ctxID)
		b.mu.Unlock()
		io.WriteString(w, `{"status":0}`)
	case strings.HasPrefix(rec.Authorization, "X-Sah "):
		b.serveAuthenticated(w, rec)
	default:
		b.serveAnonymous(w, rec)
	}
}

func (b *fakeBox) serveLogin(w http.ResponseWriter, params json.RawMessage) {
	var p struct {
		ApplicationName string `json:"applicationName"`
		Username        string `json:"username"`
		Password        string `json:"password"`
	}
	_ = json.Unmarshal(params, &p)
	if p.Password != testPassword {
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"status":1,"data":{}}`)
		return
	}
	b.mu.Lock()
	b.contexts++
	id := fmt.Sprintf("CTX%d", b.contexts)
	b.live[id] = true
	b.mu.Unlock()
	w.Header().Add("Set-Cookie", testCookie+"; path=/; HttpOnly; SameSite=Strict")
	fmt.Fprintf(w, `{"status":0,"data":{"contextID":%q,"username":"admin","groups":"admin,httpd"}}`, id)
}

func (b *fakeBox) serveAuthenticated(w http.ResponseWriter, rec recordedRequest) {
	ctxID := strings.TrimPrefix(rec.Authorization, "X-Sah ")
	var n int
	fmt.Sscanf(ctxID, "CTX%d", &n)
	b.mu.Lock()
	valid := b.live[ctxID] && rec.XContext == ctxID && rec.Cookie == testCookie
	deny := b.denyContexts[n]
	b.mu.Unlock()
	if !valid || deny {
		fmt.Fprintf(w, `{"status":null,"errors":[{"error":13,"description":"Permission denied","info":%q}]}`, rec.Service)
		return
	}
	if reply, ok := b.authReply[rec.Service+":"+rec.Method]; ok {
		io.WriteString(w, reply)
		return
	}
	fmt.Fprintf(w, `{"status":null,"errors":[{"error":196618,"description":"Object or parameter not found","info":%q}]}`, rec.Service)
}

func (b *fakeBox) serveAnonymous(w http.ResponseWriter, rec recordedRequest) {
	if rec.ContentType != ContentTypeCall {
		io.WriteString(w, `{"error":196618,"description":"Object or parameter not found","info":"ws"}`)
		return
	}
	switch rec.Service + ":" + rec.Method {
	case "NMC:getWANStatus":
		io.WriteString(w, `{"status":true,"data":{"LinkState":"up","ConnectionState":"Connected","IPAddress":"203.0.113.7"}}`)
	case "NMC.Devices:findSSW":
		io.WriteString(w, `{"status":["02:00:00:00:04:15"]}`)
	default:
		fmt.Fprintf(w, `{"status":null,"errors":[{"error":13,"description":"Permission denied","info":%q}]}`, rec.Service)
	}
}

func (b *fakeBox) serveIntrospect(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/ws/DeviceInfo":
		// Partially readable node: mod_sah_ws streams an error fragment.
		io.WriteString(w, `,"errors":[{"error":13,"description":"Permission denied","info":""}]`)
	default:
		io.WriteString(w, `{"objectInfo":{"name":"Time"},"parameters":[]}`)
	}
}

func (b *fakeBox) snapshot() (reqs []recordedRequest, logouts []string, live int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]recordedRequest(nil), b.requests...), append([]string(nil), b.logouts...), len(b.live)
}

func (b *fakeBox) loginCount() int {
	reqs, _, _ := b.snapshot()
	n := 0
	for _, r := range reqs {
		if r.Authorization == "X-Sah-Login" {
			n++
		}
	}
	return n
}
