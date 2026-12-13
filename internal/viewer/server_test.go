package viewer

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPageOnlyServesTheGraph(t *testing.T) {
	const host = "127.0.0.1:12345"
	handler := page(host, "/unique/", []byte("graph"))
	for _, tc := range []struct {
		method, host, path string
		want               int
	}{
		{"GET", host, "/unique/", 200},
		{"HEAD", host, "/unique/", 200},
		{"GET", host, "/", 404},
		{"GET", host, "/unique/.workit.toml", 404},
		{"GET", "example.com", "/unique/", 404},
		{"POST", host, "/unique/", 404},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, "http://"+tc.host+tc.path, nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("%+v got %d", tc, rec.Code)
		}
		if tc.want == http.StatusOK && (rec.Body.String() != "graph" || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Content-Security-Policy") == "") {
			t.Fatal("missing graph or response headers")
		}
	}
}
