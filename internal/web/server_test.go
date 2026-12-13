package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arnaudmorin/ratelmenuiserie/internal/content"
	"github.com/arnaudmorin/ratelmenuiserie/internal/photos"
)

// newTestServer serves the real content with a fake photo manifest, so the
// tests do not need the slow photo build.
func newTestServer(t *testing.T) (*Server, *content.Content) {
	t.Helper()
	c, err := content.Load("../../content")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	m := photos.Manifest{}
	for _, n := range c.AllPhotos() {
		m[n] = photos.Info{W: 800, H: 600, Version: "test"}
	}
	data, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := New(Config{BaseURL: "https://example.test", PhotosDir: dir}, c)
	if err != nil {
		t.Fatal(err)
	}
	return s, c
}

func get(t *testing.T, h http.Handler, url string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
	return w
}

func TestPages(t *testing.T) {
	s, c := newTestServer(t)
	h := s.Handler()
	urls := []string{"/", "/realisations", "/realisations?c=exterieur", "/mentions-legales", "/robots.txt", "/sitemap.xml", "/healthz", "/static/css/site.css"}
	for _, p := range c.Projets {
		urls = append(urls, "/realisations/"+p.Slug)
	}
	for _, u := range urls {
		if w := get(t, h, u); w.Code != 200 {
			t.Errorf("%s: status %d", u, w.Code)
		}
	}
	if w := get(t, h, "/nope"); w.Code != 404 {
		t.Errorf("/nope: status %d", w.Code)
	}
	if w := get(t, h, "/realisations?c=nope"); w.Code != 302 {
		t.Errorf("unknown category: status %d", w.Code)
	}
	if w := get(t, h, "/presentation/"); w.Code != 301 || w.Header().Get("Location") != "/#atelier" {
		t.Errorf("old URL: status %d to %q", w.Code, w.Header().Get("Location"))
	}
	if w := get(t, h, "/photos/manifest.json"); w.Code != 404 {
		t.Errorf("manifest should not be served: status %d", w.Code)
	}
	home := get(t, h, "/").Body.String()
	if !strings.Contains(home, c.Site.Entreprise.Telephone) {
		t.Error("phone number missing from home page")
	}
}

func TestSlugsUnique(t *testing.T) {
	_, c := newTestServer(t)
	seen := map[string]bool{}
	for _, p := range c.Projets {
		if seen[p.Slug] {
			t.Errorf("duplicate slug %s", p.Slug)
		}
		seen[p.Slug] = true
	}
}
