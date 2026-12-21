### Q: Write a compose file for a web app and Redis, where the Redis data must survive restarts.
**Mode:** no-ai

```yaml
services:
  web:
    build: .
    image: shop:1.0
    ports:
      - "8080:8080"
    environment:
      REDIS_HOST: redis
    depends_on:
      - redis
  redis:
    image: redis:7-alpine
    command: ["redis-server", "--appendonly", "yes"]
    volumes:
      - redis-data:/data

volumes:
  redis-data:
```

Talking points:
1. `REDIS_HOST: redis`: the service name is a DNS name on the project's default
   network, so no IPs and no `localhost`.
2. Only `web` publishes a port. Redis is reachable inside the project network
   and nowhere else.
3. `redis-data` is a named volume: `docker compose down` keeps it, `down -v`
   deletes it. `--appendonly yes` makes Redis write every change to disk.
4. Pinned image tag `redis:7-alpine`, not `latest`.
5. `depends_on` is start order only; the app should retry, or I add a
   healthcheck and `condition: service_healthy`.

**Follow-ups:**
- How do you rebuild after a code change? (`docker compose up -d --build`.)
- How do you run two copies of the same stack on one machine? (Different project names: `-p shop-a`, `-p shop-b`, and different host ports.)
- Where would you keep a password for Redis? (A `.env`/env_file kept out of git, or Compose `secrets:`; never in the compose file in the repo.)

### Q: The app container cannot reach the database in this compose stack. How do you debug it?
**Mode:** no-ai

1. `docker compose ps`: are both running? Did the database exit?
2. `docker compose logs db` and `logs app`: crash, wrong password, "connection
   refused" vs "name does not resolve".
3. `docker compose config`: what Compose really uses after `env_file` and
   variable substitution. Look at the host name and port the app gets.
4. Host name must be the **service name** (or an alias), not `localhost`.
5. Port must be the **container** port (right side of `ports:`), not the
   published host port.
6. Same network? If the file defines custom `networks:`, both services must
   share one.
7. Timing: `depends_on` does not wait for readiness. Add retries or a
   healthcheck condition.
8. `docker compose exec app getent hosts db` and `nc -zv db 5432` from inside.

**Follow-ups:**
- What is the difference between "connection refused" and a timeout here? (Refused: name resolved, nothing listens on that port yet. Timeout: different network or firewall drops packets.)
- Why does it work on the second `up`? (The database was still starting on the first try.)

### Q: What exactly happens on `docker compose down` vs `down -v` vs `stop`?
**Mode:** no-ai

- `stop`: containers stopped, still exist (`docker compose start` resumes them).
- `down`: containers removed, project networks removed. Named volumes and
  images kept. Data in named volumes survives.
- `down -v`: as `down`, plus named volumes declared in the file and anonymous
  volumes attached to the containers are deleted. Data is gone.
- `down --rmi local`: also removes images Compose built that have no custom tag.

**Follow-ups:**
- Data was lost after down/up even without -v. Why? (No named volume: the data was in the container's writable layer or an anonymous volume; the new container got a fresh one.)
- How do you list leftover volumes? (`docker volume ls`, `docker volume ls -f dangling=true`.)

### Q: An AI assistant wrote this compose file for you. Review it.
**Mode:** ai-pair

```yaml
version: "3"
services:
  api:
    build: .
    ports:
      - 5000:8000
    environment:
      DB_HOST: localhost
      DB_PASSWORD: supersecret
    depends_on:
      - db
  db:
    image: postgres
    ports:
      - "5432:5432"
```

Problems, most serious first:
1. `DB_HOST: localhost`: inside `api`, localhost is the api container. It must
   be the service name `db`.
2. `DB_PASSWORD: supersecret` committed in the file. Move it to an `env_file`
   kept out of git or Compose `secrets:`; and the db service is missing its
   `POSTGRES_PASSWORD`, so Postgres will refuse to start.
3. `5000:8000` unquoted; also check the app's real listening port: if it listens
   on 5000, the mapping must be `"5000:5000"`.
4. `db` publishes 5432 on every interface: anyone on the network can reach the
   database. Remove `ports:` or bind to `127.0.0.1:5432:5432`.
5. `image: postgres` with no tag: a new major version can arrive on the next
   pull and refuse the old data files. Pin `postgres:17-alpine`.
6. No volume for `/var/lib/postgresql/data`: `down` and `up` lose all data.
7. `depends_on` without a healthcheck: the api can start before Postgres
   accepts connections.
8. `version: "3"` is obsolete in Compose v2 (just a warning).

How I verify the fix: `docker compose config` (no errors, values as expected),
`docker compose up -d`, `docker compose ps` (both healthy, only api published),
curl the api, then `down` and `up` and check the data is still there.

**Follow-ups:**
- How would you wait for Postgres properly? (`healthcheck: test: ["CMD-SHELL", "pg_isready -U postgres"]` and `depends_on: db: condition: service_healthy`.)
- The AI suggests `network_mode: host` to "fix" the localhost problem. Opinion? (It hides the bug, removes isolation and causes port clashes; use service names.)

### Q: Compose or Kubernetes? When is Compose the right tool?
**Mode:** no-ai

Compose runs a multi-container app on **one Docker host**: local development,
CI integration tests, small single-server deployments, demos. It has no
multi-node scheduling, no self-healing across machines, no rolling updates
with traffic shifting, no autoscaling. Kubernetes is for running across many
nodes with those features. The concepts map well (service -> Deployment +
Service, volume -> PersistentVolumeClaim, env_file -> ConfigMap/Secret), which
is why teams often develop with Compose and deploy to Kubernetes.

**Follow-ups:**
- What does `restart: unless-stopped` give you on a single server? (Containers come back after a crash or a reboot of the Docker daemon.)
- How would you get zero-downtime updates with only Compose? (Hard: run two copies behind a proxy and switch; this is where an orchestrator helps.)
