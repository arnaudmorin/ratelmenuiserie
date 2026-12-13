// Package web serves the site.
package web

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/arnaudmorin/ratelmenuiserie/internal/content"
	"github.com/arnaudmorin/ratelmenuiserie/internal/photos"
)

//go:embed templates static
var assets embed.FS

// Config is the server configuration.
type Config struct {
	// BaseURL is the public URL, without trailing slash, for canonical
	// links and the sitemap.
	BaseURL string
	// NoIndex asks search engines not to index the site (for the dev
	// domain, so it does not compete with the real one).
	NoIndex bool
	// PhotosDir holds the output of photos.Build.
	PhotosDir string
}

// Server renders the pages. Everything is loaded at start: the content
// only changes with a new deployment.
type Server struct {
	cfg      Config
	c        *content.Content
	manifest photos.Manifest
	pages    map[string]*template.Template
	static   fs.FS
	// staticVersion changes whenever a CSS, JS or font file changes.
	staticVersion string
}

// New loads the templates and checks every photo has been built.
func New(cfg Config, c *content.Content) (*Server, error) {
	m, err := photos.LoadManifest(cfg.PhotosDir)
	if err != nil {
		return nil, fmt.Errorf("photos not built (run the build command first): %w", err)
	}
	for _, name := range c.AllPhotos() {
		if _, ok := m[name]; !ok {
			return nil, fmt.Errorf("photo %q is not built (run the build command again)", name)
		}
	}
	static, _ := fs.Sub(assets, "static")
	s := &Server{cfg: cfg, c: c, manifest: m, static: static}
	s.staticVersion, err = hashFS(static)
	if err != nil {
		return nil, err
	}
	if err := s.parseTemplates(); err != nil {
		return nil, err
	}
	return s, nil
}

func hashFS(fsys fs.FS) (string, error) {
	h := sha256.New()
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, p)
		h.Write([]byte(p))
		h.Write(data)
		return err
	})
	return hex.EncodeToString(h.Sum(nil)[:4]), err
}

func (s *Server) parseTemplates() error {
	funcs := template.FuncMap{
		"photo": func(size, name string) string {
			return "/photos/" + size + "/" + photos.OutName(name) + "?v=" + s.manifest[name].Version
		},
		"photoW":    func(name string) int { return s.manifest[name].W },
		"photoH":    func(name string) int { return s.manifest[name].H },
		"static":    func(p string) string { return "/static/" + p + "?v=" + s.staticVersion },
		"categorie": content.CategorieLibelle,
		"plus1":     func(i int) int { return i + 1 },
		"pad2":      func(i int) string { return fmt.Sprintf("%02d", i) },
		"year":      func() int { return time.Now().Year() },
	}
	s.pages = map[string]*template.Template{}
	for _, page := range []string{"accueil", "realisations", "projet", "mentions", "404"} {
		t, err := template.New("").Funcs(funcs).ParseFS(assets,
			"templates/layout.html", "templates/partials.html", "templates/"+page+".html")
		if err != nil {
			return err
		}
		s.pages[page] = t
	}
	return nil
}

// Handler returns the HTTP handler of the site.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.accueil)
	mux.HandleFunc("GET /realisations", s.realisations)
	mux.HandleFunc("GET /realisations/{slug}", s.projet)
	mux.HandleFunc("GET /mentions-legales", s.mentions)
	mux.HandleFunc("GET /robots.txt", s.robots)
	mux.HandleFunc("GET /sitemap.xml", s.sitemap)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})
	mux.Handle("GET /static/", cached(http.StripPrefix("/static/", http.FileServerFS(s.static))))
	mux.Handle("GET /photos/", cached(http.StripPrefix("/photos/", http.FileServer(noDirs{http.Dir(s.cfg.PhotosDir)}))))
	// Addresses of the previous (WordPress) site, still in search engines
	// and bookmarks.
	for old, to := range map[string]string{
		"/presentation/":     "/#atelier",
		"/services/":         "/#services",
		"/contact/":          "/#contact",
		"/realisations/":     "/realisations",
		"/mentions-legales/": "/mentions-legales",
	} {
		mux.Handle("GET "+old+"{$}", http.RedirectHandler(to, http.StatusMovedPermanently))
	}
	mux.HandleFunc("/", s.notFound)
	return s.headers(mux)
}

// cached lets browsers keep versioned files (URL with ?v=) for a year.
func cached(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("v") != "" {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}
		h.ServeHTTP(w, r)
	})
}

// noDirs refuses directory listings and the manifest.
type noDirs struct{ fs http.FileSystem }

func (n noDirs) Open(name string) (http.File, error) {
	if path.Ext(name) != ".jpg" {
		return nil, fs.ErrNotExist
	}
	f, err := n.fs.Open(name)
	if err != nil {
		return nil, err
	}
	if st, err := f.Stat(); err != nil || st.IsDir() {
		f.Close()
		return nil, fs.ErrNotExist
	}
	return f, nil
}

func (s *Server) headers(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("Content-Security-Policy", "default-src 'self'; img-src 'self'; style-src 'self'; script-src 'self'; font-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'")
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if s.cfg.NoIndex {
			hd.Set("X-Robots-Tag", "noindex, nofollow")
		}
		h.ServeHTTP(w, r)
	})
}

// page is what every template receives.
type page struct {
	Site      *content.Site
	Titre     string // <title>, without the site name
	Desc      string // meta description
	Canonical string
	Nav       string // current section, for the menu
	NoIndex   bool
	Data      any
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, name string, p page) {
	p.Site = &s.c.Site
	p.NoIndex = s.cfg.NoIndex
	if p.Canonical == "" {
		p.Canonical = s.cfg.BaseURL + r.URL.Path
	}
	var buf bytes.Buffer
	if err := s.pages[name].ExecuteTemplate(&buf, "layout", p); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

func (s *Server) accueil(w http.ResponseWriter, r *http.Request) {
	var featured []content.Projet
	for _, p := range s.c.Projets {
		if p.Accueil {
			featured = append(featured, p)
		}
	}
	e := s.c.Site.Entreprise
	s.render(w, r, 200, "accueil", page{
		Desc: fmt.Sprintf("%s, %s à %s. %s.", e.Nom, strings.ToLower(strings.ReplaceAll(e.Metier, " · ", " et ")), lastLine(e.Adresse), s.c.Site.Accueil.Titre),
		Nav:  "accueil",
		Data: struct {
			Featured []content.Projet
			Total    int
		}{featured, len(s.c.Projets)},
	})
}

func lastLine(l []string) string {
	if len(l) == 0 {
		return ""
	}
	return l[len(l)-1]
}

type filtre struct {
	Cle, Libelle string
	Nombre       int
	Actif        bool
}

func (s *Server) realisations(w http.ResponseWriter, r *http.Request) {
	cat := r.URL.Query().Get("c")
	counts := map[string]int{}
	for _, p := range s.c.Projets {
		counts[p.Categorie]++
	}
	known := cat == ""
	filtres := []filtre{{"", "Tout", len(s.c.Projets), cat == ""}}
	for _, c := range content.Categories {
		if counts[c.Cle] == 0 {
			continue
		}
		filtres = append(filtres, filtre{c.Cle, c.Libelle, counts[c.Cle], c.Cle == cat})
		known = known || c.Cle == cat
	}
	if !known {
		http.Redirect(w, r, "/realisations", http.StatusFound)
		return
	}
	var list []content.Projet
	for _, p := range s.c.Projets {
		if cat == "" || p.Categorie == cat {
			list = append(list, p)
		}
	}
	titre := "Réalisations"
	if cat != "" {
		titre = content.CategorieLibelle(cat) + " — Réalisations"
	}
	s.render(w, r, 200, "realisations", page{
		Titre: titre,
		Desc:  fmt.Sprintf("%d réalisations en bois sur mesure : mobilier, placards, cuisines, portes, portails, terrasses…", len(s.c.Projets)),
		Nav:   "realisations",
		Data: struct {
			Filtres []filtre
			Projets []content.Projet
		}{filtres, list},
	})
}

func (s *Server) projet(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	for i, p := range s.c.Projets {
		if p.Slug != slug {
			continue
		}
		n := len(s.c.Projets)
		desc := p.Description
		if desc == "" {
			desc = fmt.Sprintf("%s — %s, réalisation sur mesure par %s.", p.Titre, content.CategorieLibelle(p.Categorie), s.c.Site.Entreprise.Nom)
		}
		s.render(w, r, 200, "projet", page{
			Titre: p.Titre,
			Desc:  desc,
			Nav:   "realisations",
			Data: struct {
				Projet          content.Projet
				Precedent, Suiv content.Projet
			}{p, s.c.Projets[(i+n-1)%n], s.c.Projets[(i+1)%n]},
		})
		return
	}
	s.notFound(w, r)
}

func (s *Server) mentions(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, 200, "mentions", page{Titre: "Mentions légales", Desc: "Mentions légales du site " + s.c.Site.Entreprise.Nom + "."})
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, 404, "404", page{Titre: "Page introuvable", Canonical: s.cfg.BaseURL + "/"})
}

func (s *Server) robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if s.cfg.NoIndex {
		fmt.Fprint(w, "User-agent: *\nDisallow: /\n")
		return
	}
	fmt.Fprintf(w, "User-agent: *\nAllow: /\n\nSitemap: %s/sitemap.xml\n", s.cfg.BaseURL)
}

func (s *Server) sitemap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	urls := []string{"/", "/realisations", "/mentions-legales"}
	for _, p := range s.c.Projets {
		urls = append(urls, "/realisations/"+p.Slug)
	}
	for _, u := range urls {
		fmt.Fprintf(&b, "  <url><loc>%s%s</loc></url>\n", s.cfg.BaseURL, u)
	}
	b.WriteString("</urlset>\n")
	w.Write([]byte(b.String()))
}

// PhotosDir is the default place of the built photos, relative to a dir.
func PhotosDir(root string) string { return filepath.Join(root, "public", "photos") }
