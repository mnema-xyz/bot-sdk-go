package mnema

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestAForeignGatewayAddressIsNotDialledWithTheToken(t *testing.T) {
	for _, answer := range []string{"wss://evil.example.net/gw", "ws://127.0.0.1:1/gw", "/relative", ""} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, GatewayInfo{URL: answer})
		}))
		t.Cleanup(srv.Close)
		c, err := New(Options{BaseURL: srv.URL, Token: testToken})
		if err != nil {
			t.Fatal(err)
		}
		u, err := c.dialURL(context.Background())
		if answer == "" {
			if err != nil {
				t.Fatalf("empty answer: %v", err)
			}
			continue
		}
		if err == nil {
			t.Fatalf("answer %q: dialURL = %q, want an error", answer, u)
		}
	}
}

func TestAForeignGatewayAddressIsDialledWhenAllowed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, GatewayInfo{URL: "wss://gw.example.net/gw"})
	}))
	t.Cleanup(srv.Close)
	c, err := New(Options{BaseURL: srv.URL, Token: testToken, AllowForeignGateway: true})
	if err != nil {
		t.Fatal(err)
	}
	if u, err := c.dialURL(context.Background()); err != nil || u != "wss://gw.example.net/gw" {
		t.Fatalf("dialURL = %q, %v", u, err)
	}
}

func TestPlainHTTPBaseURLIsRefusedOffLoopback(t *testing.T) {
	for _, base := range []string{"http://talk.example.org", "http://10.0.0.5:8080"} {
		if _, err := NewREST(Options{BaseURL: base, Token: testToken}); err == nil {
			t.Fatalf("%s accepted without AllowInsecure", base)
		}
		if _, err := NewREST(Options{BaseURL: base, Token: testToken, AllowInsecure: true}); err != nil {
			t.Fatalf("%s with AllowInsecure: %v", base, err)
		}
	}
	for _, base := range []string{"http://localhost:8080", "http://127.0.0.1:1", "http://[::1]:1", "https://talk.example.org"} {
		if _, err := NewREST(Options{BaseURL: base, Token: testToken}); err != nil {
			t.Fatalf("%s refused: %v", base, err)
		}
	}
}

func TestARefusedGatewayAddressEndsRun(t *testing.T) {
	cases := []struct {
		answer  string
		foreign bool
	}{
		{answer: "wss://evil.example.net/gw"},
		{answer: "ws://attacker.example.net/gw", foreign: true},
	}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, GatewayInfo{URL: tc.answer})
		}))
		t.Cleanup(srv.Close)
		c, err := New(Options{
			BaseURL: srv.URL, Token: testToken, AllowForeignGateway: tc.foreign,
			Logger: slog.New(slog.DiscardHandler),
		})
		if err != nil {
			t.Fatal(err)
		}
		c.minBackoff, c.maxBackoff = time.Millisecond, 2*time.Millisecond
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		err = c.Run(ctx)
		cancel()
		if !errors.Is(err, ErrRefusedGateway) {
			t.Fatalf("answer %q: Run = %v, want ErrRefusedGateway", tc.answer, err)
		}
	}
}

func TestAGatewayLookupFailureIsRetried(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)
	c, err := New(Options{BaseURL: srv.URL, Token: testToken, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	c.minBackoff, c.maxBackoff = time.Millisecond, 2*time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	if err := c.Run(ctx); err != nil {
		t.Fatalf("Run = %v, want nil when the context ends", err)
	}
	if n.Load() < 2 {
		t.Fatalf("GET /gateway called %d times", n.Load())
	}
}

func TestAForeignGatewayAddressKeepsTheSchemeRules(t *testing.T) {
	cases := []struct {
		answer   string
		insecure bool
		ok       bool
	}{
		{"ws://attacker.example.net:80/", false, false},
		{"ws://attacker.example.net:80/", true, true},
		{"http://attacker.example.net/gw", true, false},
		{"wss:///gw", false, false},
		{"ws://127.0.0.1:9/gw", false, true},
		{"wss://gw.example.net/gw", false, true},
	}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, GatewayInfo{URL: tc.answer})
		}))
		t.Cleanup(srv.Close)
		c, err := New(Options{BaseURL: srv.URL, Token: testToken, AllowForeignGateway: true, AllowInsecure: tc.insecure})
		if err != nil {
			t.Fatal(err)
		}
		u, err := c.dialURL(context.Background())
		if tc.ok != (err == nil) {
			t.Fatalf("answer %q insecure=%v: dialURL = %q, %v", tc.answer, tc.insecure, u, err)
		}
	}
}
