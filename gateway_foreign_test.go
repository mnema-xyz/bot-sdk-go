package mnema

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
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
