// Command deployhook receives GitHub push webhooks and runs the deploy
// script. It runs on the host (it needs Docker), behind nginx.
//
// Configuration, from the environment:
//
//	DEPLOY_SECRET   the webhook secret set on GitHub (required)
//	DEPLOY_ADDR     listen address (default 127.0.0.1:8097)
//	DEPLOY_SCRIPT   script to run (default /root/ratelmenuiserie/deploy/deploy.sh)
//	DEPLOY_BRANCH   branch that triggers a deployment (default main)
//
// Pushes arriving during a deployment are merged into one more run, so the
// last commit is always the one online.
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type deployer struct {
	script string
	mu     sync.Mutex
	busy   bool
	again  bool
}

// trigger starts a deployment, or schedules one more if one is running.
func (d *deployer) trigger() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.busy {
		d.again = true
		return
	}
	d.busy = true
	go d.loop()
}

func (d *deployer) loop() {
	for {
		start := time.Now()
		cmd := exec.Command(d.script)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("deploy failed after %s: %v", time.Since(start).Round(time.Second), err)
		} else {
			log.Printf("deploy done in %s", time.Since(start).Round(time.Second))
		}
		d.mu.Lock()
		if !d.again {
			d.busy = false
			d.mu.Unlock()
			return
		}
		d.again = false
		d.mu.Unlock()
	}
}

func main() {
	log.SetFlags(0)
	secret := os.Getenv("DEPLOY_SECRET")
	if len(secret) < 16 {
		log.Fatal("DEPLOY_SECRET must be set (16 characters or more)")
	}
	addr := envOr("DEPLOY_ADDR", "127.0.0.1:8097")
	branch := envOr("DEPLOY_BRANCH", "main")
	d := &deployer{script: envOr("DEPLOY_SCRIPT", "/root/ratelmenuiserie/deploy/deploy.sh")}

	http.HandleFunc("POST /", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 5<<20))
		if err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		if !validSignature(secret, body, r.Header.Get("X-Hub-Signature-256")) {
			log.Printf("refused: bad signature from %s", r.Header.Get("X-Real-IP"))
			http.Error(w, "bad signature", http.StatusUnauthorized)
			return
		}
		switch r.Header.Get("X-GitHub-Event") {
		case "ping":
			w.Write([]byte("pong\n"))
			return
		case "push":
		default:
			w.Write([]byte("ignored event\n"))
			return
		}
		var push struct {
			Ref   string `json:"ref"`
			After string `json:"after"`
		}
		if err := json.Unmarshal(body, &push); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		if push.Ref != "refs/heads/"+branch {
			w.Write([]byte("ignored branch\n"))
			return
		}
		log.Printf("push %s on %s: deploying", short(push.After), branch)
		d.trigger()
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("deploying\n"))
	})

	srv := &http.Server{Addr: addr, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second}
	log.Printf("listening on %s, deploying %s with %s", addr, branch, d.script)
	log.Fatal(srv.ListenAndServe())
}

func validSignature(secret string, body []byte, header string) bool {
	sig, ok := strings.CutPrefix(header, "sha256=")
	if !ok {
		return false
	}
	got, err := hex.DecodeString(sig)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

func short(s string) string {
	if len(s) > 7 {
		return s[:7]
	}
	return s
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
