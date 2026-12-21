---
id: docker-compose
title: Docker Compose - many containers from one file
track: docker
level: 2
minutes: 45
prerequisites: [docker-networking, docker-volumes]
skills: [docker-compose, compose-yaml, compose-volumes, compose-networks, compose-scaling]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In the networking lesson you typed five long commands to get Ravi's shop and
its Redis talking: create a network, run Redis with the right flags, run the
app with the right flags, remember the volume, remember the port. Tomorrow a
teammate must type the same five commands, in the same order, with the same
flags. They will forget one. **Docker Compose** writes the whole setup down in
one file, `compose.yaml`, and starts everything with one command. Almost every
real project has a compose file for local development and CI, and interviews
often hand you one to read, fix or extend.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A compose file is a **party plan** written on one
sheet of paper. It lists every **guest** (service), what each guest brings
(image or build), which **room** they sit in (network), which **cupboard**
they keep things in (volume), which **phone line** from the street rings at
their table (ports), and **who must arrive first** (depends_on). The event
manager (`docker compose`) reads the plan and sets up the whole party at once.
At the end, `down` sends the guests home and folds the tables, but the
cupboards stay locked with their contents, unless you say `down -v`, which
**empties the cupboards too**.

- compose.yaml = the party plan (one YAML file, in the project folder)
- `docker compose` = the event manager who follows the plan (a plugin of the docker CLI)
- service = one guest role, for example `web` or `redis` (a recipe for 1..N containers)
- container `shop-web-1` = one actual guest at the party (project-service-number)
- project = this one party, named after the folder (`shop` for `/lab/shop`)
- `image:` = the guest arrives ready-made (pull/run an existing image)
- `build: .` = the guest is cooked here from a Dockerfile in this folder
- `ports: "8080:8080"` = street phone line 8080 rings at this guest's table
- `environment:` / `env_file:` = name cards with settings on each table (environment variables)
- `volumes: redis-data:/data` = a locked cupboard that outlives the party (named volume)
- default network `shop_default` = the party room; every guest can call every other by name
- `depends_on: [redis]` = "redis arrives before web" (start order only, not "redis is ready")
- `up -d` = set up the party in the background · `down` = end it, keep cupboards
- `down -v` = end it AND empty the cupboards (named volumes deleted)

The commands you will use every day:

```
command                              plain meaning                         what changes
-----------------------------------  ------------------------------------  --------------------------------
docker compose up -d                 start everything in the background    builds/pulls, creates net+vol+ctrs
docker compose up -d   (again)       make reality match the file           only changed services recreated
docker compose ps                    who is at the party                   nothing (read only)
docker compose logs web              what web printed                      nothing (read only)
docker compose exec redis sh         step inside a running guest           nothing (runs a command)
docker compose stop                  freeze everyone                       containers stopped, not removed
docker compose down                  send everyone home                    containers + network removed, VOLUMES KEPT
docker compose down -v               send home and empty cupboards         + named volumes DELETED (data gone)
docker compose up -d --scale web=3   three copies of the web guest         2 more web containers
docker compose config                print the plan as compose sees it     nothing (great for finding typos)
```

🎬 **What `docker compose` does, step by step.** Folder `/lab/shop` holds
Ravi's `app.py`, a `Dockerfile`, and a `compose.yaml` with `web` (build `.`,
port 8080, `REDIS_HOST: redis`, depends on redis) and `redis` (redis:7-alpine,
volume `redis-data:/data`, append-only mode on).

```
command                          state after it
-------------------------------  ---------------------------------------------------------
docker compose up -d             project name = "shop" (from the folder name)
                                 image shop:1.0 built from ./Dockerfile
                                 network shop_default created (DNS knows: web, redis)
                                 volume shop_redis-data created (empty)
                                 shop-redis-1 started first (depends_on)
                                 shop-web-1 started, published 0.0.0.0:8080->8080
curl localhost:8080   (round 1)  web -> redis:6379 INCR hits -> "shop hits: 1"
curl localhost:8080   (round 2)  "shop hits: 2"
curl localhost:8080   (round 3)  "shop hits: 3"   (Redis writes it into /data = the volume)
docker compose down              shop-web-1, shop-redis-1 removed, shop_default removed
                                 shop_redis-data STILL EXISTS (holds hits = 3)
docker compose up -d             new network, NEW containers, SAME volume mounted at /data
curl localhost:8080   (round 4)  Redis loads its file from the volume -> "shop hits: 4"
docker compose up -d --scale     shop-web-1, -2, -3 running (ports 8080-8082),
  web=3                          one shop-redis-1 shared by all three
docker compose down -v           containers + network + volume shop_redis-data deleted
docker compose up -d             fresh empty volume -> next curl says "shop hits: 1"
```

What if you run `docker compose down -v` "to clean up" on a real database
stack? The named volume is deleted with the containers, and every row in your
development database is gone; plain `down` would have kept it.

## Learn

### 1. The compose file, line by line

Compose reads `compose.yaml` (older names `docker-compose.yml` still work) from
the current folder. Here is Ravi's full file:

```yaml
services:
  web:
    build: .                 # build ./Dockerfile
    image: shop:1.0          # ...and tag the result shop:1.0
    ports:
      - "8080:8080"          # host:container, like docker run -p
    environment:
      REDIS_HOST: redis      # the service name is the host name
    depends_on:
      - redis                # start redis first
  redis:
    image: redis:7-alpine
    command: ["redis-server", "--appendonly", "yes"]
    volumes:
      - redis-data:/data     # named volume -> /data in the container

volumes:
  redis-data:                # declare the named volume
```

1. `services:` is the only required top-level key. Each child (`web`, `redis`)
   is a **service**: a template for one or more containers.
2. `image:` alone means "use this image". `build:` means "build it from this
   folder". With both, Compose builds and tags the result with the `image:` name.
3. `ports:` uses the same `HOST:CONTAINER` format as `docker run -p`. Always
   quote it: YAML reads some unquoted `xx:yy` values as numbers in base 60.
4. `environment:` sets variables. `env_file: [notes.env]` reads them from a
   file of `KEY=value` lines instead.
5. `volumes:` under a service mounts things. `redis-data:/data` (a name) is a
   named volume; `./data:/data` (a path) is a bind mount. Named volumes must
   also be listed under the top-level `volumes:`.
6. `command:` replaces the image's CMD, like the words after the image name in
   `docker run`.
7. `networks:` (not used above) lets you put services on specific networks.
   Without it, every service joins the project's `default` network.
8. The old `version: "3.8"` line at the top is obsolete; Compose v2 ignores it
   and prints a warning.

### 2. Bring it up and look at it

```
$ cd /lab/shop
$ docker compose up -d
 Network shop_default  Creating
 Network shop_default  Created
 Container shop-redis-1  Creating
 Container shop-redis-1  Created
 Container shop-web-1  Creating
 Container shop-web-1  Created
 Container shop-redis-1  Starting
 Container shop-redis-1  Started
 Container shop-web-1  Starting
 Container shop-web-1  Started
$ docker compose ps
NAME           IMAGE            COMMAND                  SERVICE   CREATED                  STATUS                  PORTS
shop-redis-1   redis:7-alpine   "docker-entrypoint.s…"   redis     Less than a second ago   Up Less than a second   6379/tcp
shop-web-1     shop:1.0         "python app.py"          web       Less than a second ago   Up Less than a second   0.0.0.0:8080->8080/tcp
$ curl -s localhost:8080
shop hits: 1
$ docker compose logs web
web-1  | shop listening on :8080, redis at redis:6379
web-1  | 172.19.0.1 - - [21/Dec/2026 14:41:56] "GET / HTTP/1.1" 200 -
```

1. Redis started before web because of `depends_on`.
2. Container names follow `project-service-index`: `shop-web-1`.
3. Redis shows `6379/tcp` with no arrow: it is reachable inside the project
   network only. Only web is published.
4. `docker compose ls` lists all projects on the machine:

   ```
   NAME                STATUS              CONFIG FILES
   shop                running(2)          /lab/shop/compose.yaml
   ```

### 3. The project name and the default network

The **project name** is the folder name, lower-cased (`/lab/shop` -> `shop`).
Everything Compose creates is prefixed with it: network `shop_default`, volume
`shop_redis-data`, containers `shop-web-1`. Change it with `-p name`,
`COMPOSE_PROJECT_NAME`, or a top-level `name:` key. Two copies of the same
file with different project names give two fully separate stacks.

Compose labels every container (`com.docker.compose.project=shop`,
`com.docker.compose.service=web`), which is how it finds "its" containers:

```
$ docker ps --filter label=com.docker.compose.project=notes --format '{{.Names}} {{.Label "com.docker.compose.service"}}'
notes-api-1 api
notes-cache-1 cache
```

The default network is a **user-defined bridge** (lesson 12), so the embedded
DNS works: each **service name** is a host name. That is why `REDIS_HOST: redis`
works with no extra setup.

### 4. `depends_on`: order, not readiness

`depends_on: [redis]` only says "start the redis container first". It does
**not** wait until Redis accepts connections. A database that needs 10 seconds
to boot will still make the app fail on its first try. Two fixes:

1. Make the app retry its connection (good practice anyway).
2. Give the dependency a healthcheck and wait for it (lesson 18):

   ```yaml
   depends_on:
     redis:
       condition: service_healthy
   ```

`docker compose config` shows the long form Compose uses internally:
`condition: service_started`.

### 5. Named volumes survive `down`

1. Curl three times: `shop hits: 1`, `2`, `3`.
2. `docker compose down` removes both containers and the network. Then:

   ```
   $ docker volume ls
   DRIVER    VOLUME NAME
   local     shop_redis-data
   ```

3. `docker compose up -d` creates brand-new containers and mounts the same
   volume. The next curl says `shop hits: 4`.
4. `docker compose down -v` also deletes named volumes:

   ```
    Volume shop_redis-data  Removing
    Network shop_default  Removing
    Volume shop_redis-data  Removed
    Network shop_default  Removed
   ```

   The next start begins from `shop hits: 1`.

Without the named volume, Redis writes into an **anonymous** volume (the image
declares `VOLUME /data`). After `down` and `up`, the new container gets a new
anonymous volume and the counter starts again from 1, while the old anonymous
volume sits around as an unnamed `962bdb9d...` entry in `docker volume ls`.

### 6. Change the file, run `up -d` again

`up -d` compares the file with what is running and recreates only services
whose config changed:

```
$ docker compose up -d
 Container notes-api-1  Recreate
 Container notes-api-1  Recreated
 Container notes-api-1  Starting
 Container notes-api-1  Started
```

Redis was not touched, so its data stayed. If you changed the app's code, add
`--build` (`docker compose up -d --build`) so the image is rebuilt first.

### 7. Worked example: fixing Anu's broken notes stack

Anu's `/lab/notes/compose.yaml` has a service `api` (her app, listening on
5000) and a service `cache` (Redis). Her settings live in `notes.env`:

```
APP_NAME=notes
PORT=5000
REDIS_HOST=localhost
```

1. `curl -sS localhost:5000` prints `curl: (56) Recv failure: Connection reset by peer`.
2. `docker compose ps` shows `0.0.0.0:5000->8000/tcp`, and the log says
   `notes listening on :5000`. The app listens on 5000 but the port maps to
   8000. Fix: `"5000:5000"`.
3. `docker compose up -d` again. Now curl answers
   `notes error: cannot reach localhost:6379 ([Errno 111] Connection refused)`.
   Inside the api container, `localhost` is the api container itself.
4. `docker compose exec api env | grep REDIS` shows `REDIS_HOST=localhost`.
   The value comes from `notes.env`. Change it to the service name:
   `REDIS_HOST=cache`.
5. `docker compose up -d` again:

   ```
   $ curl -s localhost:5000
   notes hits: 1
   ```

`docker compose config` is the best first step on any broken file: it prints
the file after merging `env_file`, defaults and variables, or fails with the
exact YAML error.

### 8. Scaling a service

`docker compose up -d --scale web=3` runs three web containers. A fixed
`"8080:8080"` can only be taken once, so the second copy would fail with
"port is already allocated". Use a host port range:

```yaml
    ports:
      - "8080-8082:8080"
```

```
$ docker compose ps
NAME           ...   SERVICE   STATUS        PORTS
shop-redis-1   ...   redis     Up 2 seconds  6379/tcp
shop-web-1     ...   web       Up 2 seconds  0.0.0.0:8081->8080/tcp
shop-web-2     ...   web       Up 1 second   0.0.0.0:8082->8080/tcp
shop-web-3     ...   web       Up 1 second   0.0.0.0:8080->8080/tcp
$ for p in 8080 8081 8082; do curl -s localhost:$p; done
shop hits: 4
shop hits: 5
shop hits: 6
```

All three share one Redis, so the count keeps going up. Note that which copy
gets which port is not fixed. In real setups a load balancer (nginx, Traefik)
sits in front and only it publishes a port.

### 9. Compose vs plain `docker run`

| You want | docker run | compose.yaml |
|---|---|---|
| network | `docker network create shopnet` + `--network` | automatic `shop_default` |
| port | `-p 8080:8080` | `ports: ["8080:8080"]` |
| env | `-e REDIS_HOST=redis` | `environment:` / `env_file:` |
| volume | `-v redis-data:/data` | `volumes:` + top-level `volumes:` |
| order | you type them in order | `depends_on` |
| tear down | `rm -f` each, `network rm` | `docker compose down` |

Compose is for one machine. For many machines you move to Kubernetes, which
reads a different file format but the same ideas.

## Do it
Open the lab: you will write a compose file for Ravi's shop and Redis, add a
named volume and prove the counter survives `down` and `up`, fix Anu's broken
notes stack (wrong port and `localhost`), scale the web service to three
copies, and tear everything down with `down -v`.

## Check yourself
Take the quiz: what `depends_on` really guarantees, what `down` vs `down -v`
deletes, how containers find each other by service name, and where the project
name comes from.

## Interview angle
Expect "here is a compose file, why can the app not reach the database?" The
answers interviewers listen for: service names are host names on the project's
default network, `localhost` means the container itself, the container port is
the right side of `ports:`, `depends_on` is start order not readiness, and named
volumes keep data across `down` but not across `down -v`. Bonus points for
`docker compose config` as the first debugging step.
