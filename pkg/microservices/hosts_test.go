package microservices

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	ws "github.com/gorilla/websocket"
)

// silentLookup behaves like a DNS server that never answers.
func silentLookup(calls *atomic.Int32) func(context.Context, string) ([]string, error) {
	return func(ctx context.Context, host string) ([]string, error) {
		calls.Add(1)
		<-ctx.Done()
		return nil, &net.DNSError{Err: "i/o timeout", Name: host, IsTimeout: true}
	}
}

func testSelector(lookup func(context.Context, string) ([]string, error), hosts ...string) *hostSelector {
	return &hostSelector{hosts: hosts, lookupLimit: 20 * time.Millisecond, lookup: lookup}
}

func refused() error {
	return &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
}

func TestClientsShareTheHostThatAnswered(t *testing.T) {
	var status atomic.Int32
	status.Store(http.StatusUnauthorized)
	upgrader := ws.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == URLGetControlWSV1 {
			if conn, err := upgrader.Upgrade(w, r, nil); err == nil {
				_ = conn.Close()
			}
			return
		}
		code := int(status.Load())
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": code == http.StatusOK,
			"error":   map[string]any{"code": "UNAUTHORIZED"},
			"data":    map[string]any{"config": map[string]any{"name": "svc"}},
		})
	}))
	defer server.Close()
	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil {
		t.Fatal(err)
	}
	tokenPath := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(tokenPath, []byte("test-token"), 0o600); err != nil {
		t.Fatal(err)
	}

	client, err := NewEdgeletAPIClient("id", WithPort(port), WithTLS(false), WithTokenPath(tokenPath))
	if err != nil {
		t.Fatal(err)
	}
	var lookups atomic.Int32
	hosts := client.httpClient.hosts
	hosts.lookup = silentLookup(&lookups)
	hosts.lookupLimit = 20 * time.Millisecond

	// The first request falls back to 127.0.0.1, which answers with 401.
	var apiErr *EdgeletAPIError
	if _, err := client.GetConfig(); !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected a 401 from the fallback host, got %v", err)
	}
	status.Store(http.StatusOK)
	cfg, err := client.GetConfig()
	if err != nil || cfg["name"] != "svc" {
		t.Fatalf("unexpected config %v, error %v", cfg, err)
	}
	conn, err := client.wsClient.dialControlWS()
	if err != nil {
		t.Fatalf("unexpected websocket error: %v", err)
	}
	_ = conn.Close()
	if got := lookups.Load(); got != 1 {
		t.Fatalf("expected one name lookup for three requests, got %d", got)
	}
}

func TestHostSelectorTriesASlowNameAgainWithoutTheLimit(t *testing.T) {
	var lookups atomic.Int32
	selector := testSelector(silentLookup(&lookups), "edgelet.test", "127.0.0.1")
	var tried []string
	err := selector.try("test", func(host string) (bool, error) {
		tried = append(tried, host)
		if host == "127.0.0.1" {
			return false, refused()
		}
		return true, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tried) != 2 || tried[1] != "edgelet.test" {
		t.Fatalf("expected the fallback and then the name, got %v", tried)
	}
}

func TestHostSelectorDoesNotRetryAnUnknownName(t *testing.T) {
	lookup := func(_ context.Context, host string) ([]string, error) {
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
	selector := testSelector(lookup, "edgelet.test", "127.0.0.1")
	var tried []string
	err := selector.try("test", func(host string) (bool, error) {
		tried = append(tried, host)
		return false, refused()
	})
	if err == nil || len(tried) != 1 || tried[0] != "127.0.0.1" {
		t.Fatalf("expected one failed attempt on the fallback, got %v, error %v", tried, err)
	}
}

func TestHostSelectorLeavesAHostThatStoppedAnswering(t *testing.T) {
	lookup := func(context.Context, string) ([]string, error) { return []string{"192.0.2.1"}, nil }
	selector := testSelector(lookup, "edgelet.test", "127.0.0.1")
	selector.remember("127.0.0.1")
	var tried []string
	err := selector.try("test", func(host string) (bool, error) {
		tried = append(tried, host)
		if host == "127.0.0.1" {
			return false, refused()
		}
		return true, nil
	})
	if err != nil || len(tried) != 2 || selector.working != "edgelet.test" {
		t.Fatalf("tried %v, working %q, error %v", tried, selector.working, err)
	}
}

func TestAnswerOfAnotherServiceIsNotRemembered(t *testing.T) {
	for _, body := range []string{"not found", `{"message":"not found"}`} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(body))
		}))
		parsed, err := url.Parse(server.URL)
		if err != nil {
			t.Fatal(err)
		}
		port, err := strconv.Atoi(parsed.Port())
		if err != nil {
			t.Fatal(err)
		}
		tokenPath := filepath.Join(t.TempDir(), "token")
		if err := os.WriteFile(tokenPath, []byte("test-token"), 0o600); err != nil {
			t.Fatal(err)
		}
		client, err := NewEdgeletAPIClient("id", WithPort(port), WithTLS(false), WithTokenPath(tokenPath))
		if err != nil {
			t.Fatal(err)
		}
		client.httpClient.hosts.lookup = func(_ context.Context, host string) ([]string, error) {
			return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
		}
		if _, err := client.GetConfig(); err == nil {
			t.Fatal("expected an error")
		}
		if _, err := client.wsClient.dialControlWS(); err == nil {
			t.Fatal("expected a websocket error")
		}
		if got := client.httpClient.hosts.working; got != "" {
			t.Fatalf("answer %q: remembered %q", body, got)
		}
		server.Close()
	}
}

func TestMissingTokenIsReportedBeforeHostErrors(t *testing.T) {
	client, err := NewEdgeletAPIClient("id", WithTLS(false), WithFallbackHosts("other.test"), WithTokenPath(filepath.Join(t.TempDir(), "token")))
	if err != nil {
		t.Fatal(err)
	}
	client.httpClient.hosts.lookup = func(_ context.Context, host string) ([]string, error) {
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
	var authErr *AuthMaterialError
	if _, err := client.GetConfig(); !errors.As(err, &authErr) {
		t.Fatalf("config error = %v", err)
	}
	if _, err := client.wsClient.dialControlWS(); !errors.As(err, &authErr) {
		t.Fatalf("websocket error = %v", err)
	}
}

func TestHostSelectorDoesNotLookUpWithoutAnotherHostOrForAnAddress(t *testing.T) {
	for _, hosts := range [][]string{{"edgelet.test"}, {"[::1]", "127.0.0.1"}} {
		var lookups atomic.Int32
		selector := testSelector(silentLookup(&lookups), hosts...)
		if err := selector.try("test", func(string) (bool, error) { return true, nil }); err != nil {
			t.Fatalf("%v: unexpected error: %v", hosts, err)
		}
		if lookups.Load() != 0 {
			t.Fatalf("%v: unexpected name lookup", hosts)
		}
	}
}
