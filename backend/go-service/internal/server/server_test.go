package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newTestServer builds a fake frontend folder, plus a secret file next to it
// that must never be served.
func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	root := t.TempDir()
	frontend := filepath.Join(root, "frontend")
	for path, content := range map[string]string{
		filepath.Join(frontend, "pages", "welcome.html"): "<h1>Welcome</h1>",
		filepath.Join(frontend, "css", "welcome.css"):    "body{}",
		filepath.Join(frontend, ".env"):                  "SECRET=1",
		filepath.Join(root, "secret.txt"):                "TOP-SECRET",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return New(frontend)
}

func get(h http.Handler, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestHealth(t *testing.T) {
	rec := get(newTestServer(t), http.MethodGet, "/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != `{"status":"ok"}` {
		t.Errorf("body = %q, want {\"status\":\"ok\"}", body)
	}
}

func TestHealthRejectsOtherMethods(t *testing.T) {
	rec := get(newTestServer(t), http.MethodPost, "/health")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /health status = %d, want 405", rec.Code)
	}
}

func TestRootRedirectsToWelcomePage(t *testing.T) {
	rec := get(newTestServer(t), http.MethodGet, "/")
	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/pages/welcome.html" {
		t.Errorf("Location = %q, want /pages/welcome.html", loc)
	}
}

func TestServesFrontendFiles(t *testing.T) {
	h := newTestServer(t)
	for target, want := range map[string]string{
		"/pages/welcome.html": "<h1>Welcome</h1>",
		"/css/welcome.css":    "body{}",
	} {
		rec := get(h, http.MethodGet, target)
		if rec.Code != http.StatusOK || rec.Body.String() != want {
			t.Errorf("GET %s = %d %q, want 200 %q", target, rec.Code, rec.Body.String(), want)
		}
	}
}

func TestUnknownFileIsNotFound(t *testing.T) {
	if rec := get(newTestServer(t), http.MethodGet, "/nope.html"); rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestFoldersAreNotListed(t *testing.T) {
	h := newTestServer(t)
	for _, target := range []string{"/pages/", "/css/", "/pages"} {
		rec := get(h, http.MethodGet, target)
		if rec.Code == http.StatusOK || strings.Contains(rec.Body.String(), "welcome.html") {
			t.Errorf("GET %s listed a folder: %d %q", target, rec.Code, rec.Body.String())
		}
	}
}

func TestHiddenFilesAreNotServed(t *testing.T) {
	rec := get(newTestServer(t), http.MethodGet, "/.env")
	if rec.Code == http.StatusOK || strings.Contains(rec.Body.String(), "SECRET") {
		t.Errorf("GET /.env = %d %q, want it refused", rec.Code, rec.Body.String())
	}
}

func TestPathTraversalIsRefused(t *testing.T) {
	h := newTestServer(t)
	for _, target := range []string{"/../secret.txt", "/pages/../../secret.txt", "/%2e%2e/secret.txt"} {
		rec := get(h, http.MethodGet, target)
		if strings.Contains(rec.Body.String(), "TOP-SECRET") {
			t.Errorf("GET %s leaked a file outside the frontend folder", target)
		}
	}
}
