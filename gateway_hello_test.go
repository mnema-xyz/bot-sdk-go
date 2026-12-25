package mnema

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestRunReturnsWhenCancelledWhileWaitingForHello(t *testing.T) {
	up := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	accepted := make(chan struct{})
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = ws.Close() }()
		close(accepted)
		<-release
	}))
	t.Cleanup(func() {
		close(release)
		srv.Close()
	})
	c, err := New(Options{
		BaseURL:    srv.URL,
		Token:      testToken,
		GatewayURL: "ws" + strings.TrimPrefix(srv.URL, "http"),
		Logger:     slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}
	c.helloTimeout = 5 * time.Second
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()
	select {
	case <-accepted:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the upgrade")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run = %v, want nil", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run stayed blocked in readHello after cancel")
	}
}

func TestASilentResumeAddressIsDropped(t *testing.T) {
	up := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	release := make(chan struct{})
	silent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = ws.Close() }()
		<-release
	}))
	t.Cleanup(func() {
		close(release)
		silent.Close()
	})
	g := newFakeGateway(t, 60000)
	c := g.client(t, Options{Intents: IntentGuilds})
	ready := make(chan struct{}, 1)
	c.OnReady(func(context.Context, *Ready) { ready <- struct{}{} })
	runClient(t, c)
	fc := g.next(t)
	fc.expect(t, opIdentify)
	fc.ready(t, "s-1")
	waitFor(t, ready, "READY")
	c.helloTimeout = 200 * time.Millisecond
	c.updateSession(func(s *session) {
		s.resumeURL = "ws" + strings.TrimPrefix(silent.URL, "http")
	})
	fc.closeWith(t, 1006, "")
	g.next(t).expect(t, opResume)
}
