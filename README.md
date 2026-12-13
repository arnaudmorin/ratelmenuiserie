# Ratel Menuiserie

Website of Ratel Menuiserie, menuisier-ébéniste in Daubeuf-près-Vatteville
(Eure). Currently served at <https://dev.ratelmenuiserie.fr>.

**To edit the texts, projects and photos, see
[MODIFIER-LE-SITE.md](MODIFIER-LE-SITE.md)** (in French, for the owner).

## How it works

- `content/` is everything that can be edited without code:
  `site.yaml` (texts, contact details), `realisations.yaml` (projects),
  `photos/` (originals, any size).
- A single Go binary, stdlib plus `yaml.v3` and `x/image`:
  - `check` validates the content and prints errors in French;
  - `build` makes two sizes of every photo (720 px and 1800 px, EXIF
    orientation applied, metadata stripped) in `public/photos`;
  - `serve` renders the pages with `html/template`. Templates, CSS, JS and
    fonts are embedded; no external request (CSP `default-src 'self'`).
- The Docker image is built `FROM scratch`: binary, YAML files and resized
  photos only (~35 MB). The photo step only reruns when `content/photos`
  changes; a broken YAML file fails the build, so the running site stays.

Pages: `/`, `/realisations` (filter `?c=<category>`), `/realisations/<slug>`,
`/mentions-legales`, plus `/robots.txt`, `/sitemap.xml`, `/healthz`.

## Local

```sh
make run      # build the photos, then serve on http://localhost:8080
make test
```

## Deployment (photos.arnaudmorin.fr)

| What | Where |
| --- | --- |
| Checkout of this repository | `/root/ratelmenuiserie` |
| Container | `docker compose` → `127.0.0.1:8096` |
| nginx vhost | `/etc/nginx/sites-enabled/dev.ratelmenuiserie.fr` (from `deploy/nginx.conf`) |
| Webhook receiver | systemd `ratelmenuiserie-deployhook` → `127.0.0.1:8097`, exposed as `POST /_deploy` |
| Settings | `/root/ratelmenuiserie/.env` (`SITE_URL`, `SITE_NOINDEX`) |

Flow: push to `main` → GitHub webhook → `deployhook` checks the HMAC
signature → `deploy/deploy.sh` (`git reset --hard origin/main`,
`docker compose build`, `up -d`, health check). Pushes during a deployment
are merged into one more run. Logs: `journalctl -u ratelmenuiserie-deployhook -f`.

### First install

```sh
# on the server, as root
git clone https://github.com/arnaudmorin/ratelmenuiserie.git /root/ratelmenuiserie
cd /root/ratelmenuiserie
docker compose up -d --build

cp deploy/nginx.conf /etc/nginx/sites-enabled/dev.ratelmenuiserie.fr
nginx -t && systemctl reload nginx
certbot --nginx -d dev.ratelmenuiserie.fr

# build the webhook receiver with Docker (no Go nor make on the server)
docker run --rm -v "$PWD":/src -w /src -e CGO_ENABLED=0 golang:1.26-alpine \
  go build -buildvcs=false -trimpath -ldflags="-s -w" -o deployhook ./cmd/deployhook
install -m 0755 deployhook /usr/local/bin/ratelmenuiserie-deployhook
install -m 0600 /dev/null /etc/ratelmenuiserie-deployhook.env
echo "DEPLOY_SECRET=$(openssl rand -hex 24)" > /etc/ratelmenuiserie-deployhook.env
cp deploy/ratelmenuiserie-deployhook.service /etc/systemd/system/
systemctl daemon-reload && systemctl enable --now ratelmenuiserie-deployhook
```

Then on GitHub, *Settings › Webhooks › Add webhook*:
payload URL `https://dev.ratelmenuiserie.fr/_deploy`, content type
`application/json`, secret = the `DEPLOY_SECRET` value, event *Just the push
event*.

### Switching to the real domain

1. `deploy/nginx.conf`: replace the `server_name`, install, `certbot --nginx -d ratelmenuiserie.fr -d www.ratelmenuiserie.fr`.
2. `/root/ratelmenuiserie/.env`:
   ```
   SITE_URL=https://www.ratelmenuiserie.fr
   SITE_NOINDEX=false
   ```
3. `docker compose up -d`, and update the webhook URL on GitHub.

The old WordPress URLs (`/presentation/`, `/services/`, `/contact/`…) are
already redirected by the app.

Note: the server clones over HTTPS, so the GitHub repository must be public
(or add a deploy key and use the SSH URL).
