# Deploying from-scratch

One Go binary (`fromscratch-server`) + Postgres 17. The server migrates the
database on start (`serve`) and on `fromscratch-server migrate`.

## 1. Docker Compose (laptop or homelab CT)

```sh
make run            # = docker compose -f deploy/docker-compose.yml up --build
open http://localhost:8080
```

- Data lives in the `pgdata` volume. `docker compose -f deploy/docker-compose.yml down -v` wipes it.
- Set `FS_BASE_URL` (public URL) and `FS_SECRET` (`openssl rand -hex 32`) in the
  shell or a `deploy/.env` file before `up` for anything beyond localhost.
- Live lesson/template edits without rebuilding:
  `docker compose -f deploy/docker-compose.yml -f deploy/docker-compose.dev.yml up --build`
  (mounts `content/` and `ui/` read-only, `FS_DEV=1`).

## 2. First user = owner

With the default `FS_REGISTRATION=first-only`, the first account that signs
up on the website becomes the owner; sign-up then closes. Do this right after
the first start, before the URL is public. Invite friends later or switch to
`FS_REGISTRATION=open` deliberately.

Learner machines then run:

```sh
fromscratch login --server https://learn.example.com
fromscratch init ~/from-scratch-workspace
fromscratch agent --dir ~/from-scratch-workspace
```

## 3. systemd (bare metal or LXC, no Docker)

```sh
make build                                   # bin/fromscratch-server, bin/fromscratch
sudo install -m 0755 bin/fromscratch-server /usr/local/bin/
sudo useradd --system --home-dir /opt/fromscratch --shell /usr/sbin/nologin fromscratch
sudo mkdir -p /opt/fromscratch /etc/fromscratch
sudo cp -r content ui /opt/fromscratch/
sudo install -m 0640 -g fromscratch deploy/env.example /etc/fromscratch/env   # then edit it
sudo install -m 0644 deploy/fromscratch.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now fromscratch
journalctl -u fromscratch -f
```

Postgres: create a role and database, put the DSN in `FS_DATABASE_URL`.
For diagrams install d2 (`go install github.com/d2lang/d2@v0.12.0`) and set
`FS_D2_PATH`. Update = replace the binary and content, `systemctl restart fromscratch`.

## 4. Cloudflare Tunnel

Keep the server on `127.0.0.1:8080` (`FS_ADDR`) and point a tunnel ingress
rule at it:

```yaml
ingress:
  - hostname: learn.example.com
    service: http://127.0.0.1:8080   # compose: the host port 8080
  - service: http_status:404
```

Then set `FS_BASE_URL=https://learn.example.com`, `FS_COOKIE_SECURE=true`
and `FS_TRUST_PROXY=true`. WebSockets (`/api/agent/ws`) and SSE pass through
the tunnel; the CLI agent pings every 30 s so idle connections stay open.

## Health

`GET /healthz` (the image's HEALTHCHECK uses it).
