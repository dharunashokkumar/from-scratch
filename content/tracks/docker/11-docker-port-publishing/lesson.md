---
id: docker-port-publishing
title: Publishing ports
track: docker
level: 1
minutes: 35
prerequisites: [docker-first-container, linux-networking-cmds]
skills: [port-publishing, host-vs-container-port, bind-address, random-ports, port-conflicts, expose]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A web server in a container is useless until something can reach it. "I
started the container but curl gets connection refused" is the first Docker
problem every developer hits, and it has only a handful of causes: the port is
not published, it is published to the wrong place, the host port is already
taken, or the app inside listens on the wrong address. Interviewers use it as
a quick debugging question ("walk me through why this is unreachable"), and in
production the difference between `-p 6379:6379` and `-p 127.0.0.1:6379:6379`
is the difference between a private cache and a Redis open to the internet.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The host machine is an **apartment building** with
a **front desk** that has numbered public doorbells (host ports). Each
container is an **apartment** with its own internal doors (container ports).
Nobody from the street can walk into an apartment directly. Publishing a port
means telling the front desk: "when someone rings **doorbell 8080**, walk them
to **apartment `web`, door 80**". Inside the apartment, the app must actually
be **standing at door 80, facing the corridor**: an app that listens on
`127.0.0.1` is standing inside its own bathroom with the door shut, so even a
visitor brought to the right apartment finds nobody.

Term to picture:

- host port = the doorbell number on the building's front desk (8080)
- container port = the door number inside the apartment (80 for nginx, 5000 for Anu's API)
- `-p 8080:80` = the desk rule "doorbell 8080 -> apartment web, door 80" (host:container)
- `-p 127.0.0.1:8081:80` = a doorbell inside the lobby only: residents can ring it, the street cannot
- `-P` = "give every documented door a free doorbell, any number" (random high host ports)
- `docker port web` = read the desk's rule book for one apartment
- EXPOSE 80 = a sign on the apartment door "visitors usually come to door 80" (documentation only)
- app listening on `0.0.0.0` = standing at the door, facing the corridor (reachable)
- app listening on `127.0.0.1` = shut in the bathroom (only reachable from inside the same container)
- "port is already allocated" = doorbell 8080 already belongs to another apartment
- docker-proxy / iptables NAT = the desk clerk who walks visitors to the right door

The forms of `-p`:

```
flag                         host side                  container side   who can reach it
---------------------------  -------------------------  ---------------  ---------------------------------
-p 8080:80                   0.0.0.0:8080 (all IPs)     80/tcp           anyone who can reach the host
-p 127.0.0.1:8081:80         127.0.0.1:8081             80/tcp           only the host itself
-p 8082:80 -p 8083:80        two host ports             80/tcp           same door, two doorbells
-p 5353:53/udp               0.0.0.0:5353 udp           53/udp           UDP needs /udp (default is tcp)
-P                           random free port (32768+)  every EXPOSEd    like -p, number chosen by Docker
                                                        port
(nothing)                    nothing                    80/tcp           other containers on the same
                                                                         network; not "localhost:80"
EXPOSE 80 in Dockerfile      nothing by itself          80/tcp           documentation + what -P uses
```

🎬 **What the lab does, step by step.**

```
command                                     state after it
------------------------------------------  ------------------------------------------------------
docker run -d --name web -p 8080:80 nginx   desk: 0.0.0.0:8080 -> web:80 (docker-proxy listens)
curl localhost:8080                         200, "Welcome to nginx!"
docker run -d --name web-local              desk: 127.0.0.1:8081 -> web-local:80
  -p 127.0.0.1:8081:80 nginx
curl localhost:8081                         200
curl 172.17.0.3:8081  (host's own LAN IP)   000, refused: the doorbell is in the lobby only
docker run -d --name web-rand -P nginx      desk: 0.0.0.0:32768 -> web-rand:80 (Docker picked)
docker port web-rand                        "80/tcp -> 0.0.0.0:32768"
docker run -d --name web2 -p 8080:80 nginx  ERROR "Bind for 0.0.0.0:8080 failed: port is already
                                            allocated"; web2 left behind in state "Created"
docker rm web2; docker run ... -p 8082:80   desk: 0.0.0.0:8082 -> web2:80, curl 200

notes app: HTTPServer(("127.0.0.1", 5000))  inside notes: LISTEN 127.0.0.1:5000 only
docker run -d --name notes -p 5000:5000     desk rule exists: 0.0.0.0:5000 -> notes:5000
curl localhost:5000                         clerk walks to notes door 5000, nobody there:
                                            "Recv failure: Connection reset by peer"
docker exec notes wget -qO- localhost:5000  "notes API up"  (works from INSIDE the container)
fix: listen on 0.0.0.0, rebuild, rerun      inside: LISTEN 0.0.0.0:5000
curl localhost:5000                         "notes API up"
```

What if you publish `-p 5000:5000` but the app inside still binds
`127.0.0.1`? The port mapping looks perfect in `docker ps`, yet every request
dies with "connection reset", and people waste an hour on firewalls instead of
one line of code.

## Learn

### 1. Two kinds of ports

Every container gets its own network namespace (lesson 04): its own
interfaces, its own `localhost`, its own port numbers. Port 80 inside `web`
and port 80 inside another container are different doors in different
apartments, which is why ten nginx containers can all listen on 80.

The host has one set of port numbers. Publishing connects one host port to one
container port. You always write it as **host:container**:

```
-p 8080:80
   ^^^^ ^^
   host container
```

### 2. Publish and test

1. Start nginx with a published port:
   `docker run -d --name web -p 8080:80 nginx:1.27-alpine`.
2. Ask Docker what it did:

   ```
   $ docker port web
   80/tcp -> 0.0.0.0:8080
   $ docker ps --format '{{.Names}} {{.Ports}}'
   web 0.0.0.0:8080->80/tcp
   ```

3. Call it: `curl -s -o /dev/null -w '%{http_code}\n' localhost:8080`
   prints `200`.
4. On the host, a `docker-proxy` process holds the port (Docker also adds NAT
   rules so most traffic never touches the proxy):

   ```
   $ ss -ltnp | grep 8080
   LISTEN 0  4096  0.0.0.0:8080  0.0.0.0:*  users:(("docker-proxy",pid=10558,fd=7))
   ```

### 3. Choosing who may connect: the host IP

`-p 8080:80` means "on **every** address of the host", shown as `0.0.0.0`.
If the host has a public IP, the whole internet can reach it. For things only
the host itself should use (a database for a local app, an admin page behind
SSH), bind to loopback:

```
$ docker run -d --name web-local -p 127.0.0.1:8081:80 nginx:1.27-alpine
$ docker inspect -f '{{json .HostConfig.PortBindings}}' web-local
{"80/tcp":[{"HostIp":"127.0.0.1","HostPort":"8081"}]}
$ curl -s -m 2 -o /dev/null -w '%{http_code}\n' localhost:8081
200
$ curl -s -m 2 -o /dev/null -w '%{http_code}\n' 172.17.0.3:8081    # the lab's own LAN address
000
```

Important: published ports go through Docker's own iptables rules, which are
evaluated **before** many host firewall setups (ufw's default rules, for
example). "The firewall blocks 6379" is not a safe assumption; binding to
`127.0.0.1` is.

### 4. Random ports with -P and docker port

`-P` (capital) publishes every port the image declares with `EXPOSE`, each on
a free high host port:

```
$ docker run -d --name web-rand -P nginx:1.27-alpine
$ docker port web-rand
80/tcp -> 0.0.0.0:32768
```

Use it for tests and CI, where you run many copies and do not care which port.
Your script then reads the port back:

```
port=$(docker port web-rand 80/tcp | head -1 | cut -d: -f2)
curl localhost:$port
```

### 5. EXPOSE is documentation

`EXPOSE 80` in the nginx Dockerfile writes `{"80/tcp":{}}` into the image
config. It does **not** publish anything:

```
$ docker run -d --name plain nginx:1.27-alpine
$ docker ps --format '{{.Names}}\t{{.Ports}}'
plain   80/tcp                  <- exposed, not published (no "->")
$ curl -s -m 2 localhost:80; echo rc=$?
rc=7                            <- connection refused
```

It still matters in two ways: `-P` uses the EXPOSE list, and readers (people
and tools) learn which port the app uses. Other containers on the same Docker
network can reach `plain:80` without any publishing (lesson 12), and on a
Linux host you can even curl the container's own IP (`172.18.0.10:80`
worked in the lab), but that address changes on every restart: never build on
it.

### 6. "port is already allocated"

Two containers cannot own the same host port on the same host IP:

```
$ docker run -d --name web2 -p 8080:80 nginx:1.27-alpine
docker: Error response from daemon: failed to set up container networking: driver failed
programming external connectivity on endpoint web2 (1b87...): Bind for 0.0.0.0:8080 failed:
port is already allocated
```

1. Find who has it: `docker ps --format '{{.Names}} {{.Ports}}' | grep 8080`
   (another container) or `ss -ltnp | grep :8080` (any process on the host).
2. Note the side effect: the failed `docker run` **created** `web2` and left it
   in state `Created`. A retry with the same name fails with "name already in
   use" until you `docker rm web2`.
3. Pick another host port (`-p 8082:80`), stop the other container, or bind
   to a different host IP. The container port can stay 80.

### 7. The app must listen on 0.0.0.0

Anu's notes API reads `HOST` with a default of `127.0.0.1`. In a container,
`127.0.0.1` is the container's **own** loopback. Traffic from the host arrives
on the container's `eth0` interface, where nothing listens:

```
$ docker run -d --name notes -p 5000:5000 notes:1.0
$ curl -sS -m 3 localhost:5000
curl: (56) Recv failure: Connection reset by peer
$ docker logs notes
notes listening on 127.0.0.1:5000
$ docker exec notes netstat -ltn
Proto Recv-Q Send-Q Local Address           Foreign Address         State
tcp        0      0 127.0.0.1:5000          0.0.0.0:*               LISTEN
$ docker exec notes wget -qO- localhost:5000
notes API up                    <- works from inside, so the app itself is fine
```

Debug order that finds it every time:

1. `docker ps`: is the container running, and does PORTS show `->`?
2. `docker port <name>`: which host port maps to which container port?
3. `docker logs <name>`: on which address and port did the app say it listens?
4. `docker exec <name> netstat -ltn` (or `ss -ltn`): `0.0.0.0:5000` good,
   `127.0.0.1:5000` bad, nothing on 5000 means the wrong container port.
5. Curl from inside the container. If it works inside and not outside, it is
   the bind address or the mapping, not the app.

Fix in code (default `HOST = "0.0.0.0"`) or at run time (`-e HOST=0.0.0.0`).
Mapping to the wrong container port (`-p 5002:8080` while the app uses 5000)
gives the same `Connection reset by peer`, which is why step 4 matters.

## Do it
Open the lab: you will publish nginx on 8080, publish a second copy only on
`127.0.0.1:8081`, let Docker pick a random port with `-P` and read it back,
trigger and solve "port is already allocated", and fix Anu's notes API that
is unreachable because it listens on `127.0.0.1` inside its container.

## Check yourself
Take the quiz: host:container order, what `127.0.0.1:` in `-p` changes, what
`-P` and `docker port` do, what EXPOSE really does, the "already allocated"
error, and why an app bound to `127.0.0.1` inside a container is unreachable.

## Interview angle
Expect "the container is running but I cannot reach it, debug it out loud".
Walk the five checks: published?, which ports?, what does the app say?, what
is listening inside?, does it work from inside? Then mention production
hygiene: publish only what must be public, bind databases and admin ports to
`127.0.0.1` or keep them on an internal network, and remember Docker's
iptables rules can bypass a host firewall.
