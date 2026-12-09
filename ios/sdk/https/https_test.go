//go:build ios

package https

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetRejectsTruncatedBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "32")
		_, _ = w.Write([]byte("partial"))
	}))
	defer server.Close()
	if code, body := Get(server.URL, 3000); code != 0 || body != nil {
		t.Fatalf("truncated response reported as %d %q", code, body)
	}
}
