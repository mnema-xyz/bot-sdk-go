package mnema

import (
	"context"
	"net/http"
	"testing"
)

func TestDotSegmentIDsAreEncodedInPaths(t *testing.T) {
	r, got := restServer(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		writeJSON(w, 200, map[string]any{})
	})
	ctx := context.Background()
	_ = r.DeleteMessage(ctx, "x", "..")
	_ = r.DeleteMessage(ctx, ".", "m")
	_, _ = r.DownloadAttachment(ctx, "..", DownloadOptions{})
	reqs := got()
	want := []string{
		BasePath + "/channels/x/messages/%2E%2E",
		BasePath + "/channels/%2E/messages/m",
		BasePath + "/media/%2E%2E",
	}
	if len(reqs) != len(want) {
		t.Fatalf("got %d requests, want %d", len(reqs), len(want))
	}
	for i, w := range want {
		if reqs[i].path != w {
			t.Errorf("request %d path = %q, want %q", i, reqs[i].path, w)
		}
	}
	if esc("a.b") != "a.b" || esc("...") != "..." {
		t.Errorf("only exact dot segments are encoded")
	}
}
