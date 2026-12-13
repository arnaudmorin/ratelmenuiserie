// Command ratelmenuiserie is the website of Ratel Menuiserie.
//
//	ratelmenuiserie check   checks content/ (YAML files and photos)
//	ratelmenuiserie build   makes the photo sizes of content/photos in public/photos
//	ratelmenuiserie serve   serves the site
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/arnaudmorin/ratelmenuiserie/internal/content"
	"github.com/arnaudmorin/ratelmenuiserie/internal/photos"
	"github.com/arnaudmorin/ratelmenuiserie/internal/web"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		usage()
	}
	cmd, args := os.Args[1], os.Args[2:]
	fl := flag.NewFlagSet(cmd, flag.ExitOnError)
	root := fl.String("root", env("SITE_ROOT", "."), "directory holding content/ and public/")
	addr := fl.String("addr", env("SITE_ADDR", ":8080"), "listen address (serve)")
	baseURL := fl.String("base-url", env("SITE_URL", "http://localhost:8080"), "public URL of the site (serve)")
	noIndex := fl.Bool("noindex", env("SITE_NOINDEX", "") == "true", "ask search engines not to index the site (serve)")
	fl.Parse(args)

	contentDir := *root + "/content"

	// build only needs the photos: it runs before the texts are copied in
	// the Docker build, so a text change does not redo the photos.
	if cmd == "build" {
		start := time.Now()
		n, err := photos.BuildDir(contentDir+"/photos", web.PhotosDir(*root))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erreur sur les photos :\n\n%s\n", indent(err.Error()))
			os.Exit(1)
		}
		fmt.Printf("%d photos prêtes en %s.\n", n, time.Since(start).Round(time.Millisecond))
		return
	}

	load := content.Load
	if cmd == "serve" {
		// Only the built photos are deployed, not the originals.
		m, err := photos.LoadManifest(web.PhotosDir(*root))
		if err != nil {
			log.Fatalf("photos not built (run the build command first): %v", err)
		}
		load = func(dir string) (*content.Content, error) {
			return content.LoadWith(dir, func(n string) bool { _, ok := m[n]; return ok })
		}
	}
	c, err := load(contentDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Le contenu du site contient des erreurs :\n\n%s\n", indent(err.Error()))
		os.Exit(1)
	}

	switch cmd {
	case "check":
		fmt.Printf("Contenu valide : %d réalisations, %d photos.\n", len(c.Projets), len(c.AllPhotos()))
	case "serve":
		serve(c, *root, *addr, strings.TrimSuffix(*baseURL, "/"), *noIndex)
	default:
		usage()
	}
}

func serve(c *content.Content, root, addr, baseURL string, noIndex bool) {
	s, err := web.New(web.Config{BaseURL: baseURL, NoIndex: noIndex, PhotosDir: web.PhotosDir(root)}, c)
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shut)
	}()
	log.Printf("listening on %s (%s)", addr, baseURL)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func indent(s string) string {
	return "  - " + strings.ReplaceAll(s, "\n", "\n  - ")
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: ratelmenuiserie check|build|serve [-root dir] [-addr :8080] [-base-url url] [-noindex]")
	os.Exit(2)
}
