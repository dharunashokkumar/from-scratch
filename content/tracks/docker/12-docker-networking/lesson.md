---
id: docker-networking
title: Docker networking - bridges, DNS by name and isolation
track: docker
level: 2
minutes: 40
prerequisites: [docker-port-publishing]
skills: [docker-network, bridge-network, container-dns, network-isolation, host-network]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Real apps are never one container. Ravi's `shop` web app needs a Redis cache,
Anu's `notes` API needs a database. They must find each other, talk to each
other, and stay away from things they should not touch. "My app container
cannot reach the database container" is one of the most common Docker problems
in real jobs, and "how do two containers talk to each other?" is one of the
most common Docker interview questions. The answer is Docker networks: which
network a container sits on decides **who it can see** and **by what name**.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of an **office building with private
intercom systems**. Each Docker network is one **intercom system** for one
team's floor. Every container is a **desk with an intercom phone** on that
floor. Each phone has a number (an IP address like `172.19.0.2`).

On a **new floor that you set up yourself** (a user-defined network), there is
a **receptionist with a phone book**: you dial "redis" and she connects you to
desk `172.19.0.2`. On the **old ground floor** that came with the building
(the default `bridge` network), there is **no receptionist**: you must know the
exact desk number, and numbers change every time someone moves desks. Floors
cannot hear each other: a desk on the 3rd floor cannot call a desk on the 5th
floor at all. A desk can have **two phones** (one per floor) if you plug a
second line in. The building has **one front door to the street** (the host's
network card): calls going out are re-labelled with the building's address
(NAT), and calls coming in on line 8080 are forwarded to one desk (published
port).

- network = one intercom system for one floor (a virtual switch inside Linux)
- bridge driver = the normal floor type: private switch + exit through the front door
- default `bridge` network (`docker0`) = the old ground floor: no receptionist, IP numbers only
- user-defined network (`docker network create shopnet`) = a floor you built: has a receptionist (DNS)
- container = one desk on a floor
- IP address = the desk phone number (`172.19.0.2`), can change when the container is recreated
- container name = the name in the receptionist's phone book (`redis`), stays stable
- embedded DNS `127.0.0.11` = the receptionist, only on user-defined networks
- `docker network connect` = plugging a second phone line into the same desk (2nd network card)
- network isolation = floors cannot call each other
- NAT / MASQUERADE = the front desk writes the building's return address on every outgoing letter
- published port `-p 8080:8080` = "street calls on line 8080 go to desk 172.19.0.3"
- `--network host` = the desk sits in the lobby and uses the building's own street phone lines
- `--network none` = a desk with no phone at all (only talks to itself)

The network drivers and modes you will use:

```
driver / mode         plain meaning                                  what happens
--------------------  ---------------------------------------------  -------------------------------------
bridge (default one)  old ground floor "bridge", docker0             IP works, NAMES DO NOT resolve
bridge (user-defined) your own floor: docker network create shopnet  names resolve via 127.0.0.11, isolated
host                  no own network, share the host's               app port = host port, -p is ignored
none                  no network card except lo                      cannot reach anything, fully cut off
overlay               one floor across many machines (Swarm)         not used in this lesson
macvlan               desk gets its own address on the real LAN      not used in this lesson
```

🎬 **What Docker does, step by step.** Ravi's `shop` app connects to a host
called `redis` on port 6379 and counts visits.

```
command                                        state after it
---------------------------------------------  --------------------------------------------------
docker network create shopnet                  new bridge br-276866559cce, subnet 172.19.0.0/16,
                                               gateway 172.19.0.1, DNS for it = 127.0.0.11
docker run -d --name redis --network shopnet   redis gets eth0 = 172.19.0.2 on shopnet
  redis:7-alpine                               phone book: redis -> 172.19.0.2
docker run -d --name shop --network shopnet    shop gets eth0 = 172.19.0.3 on shopnet
  -p 8080:8080 shop:1.0                        phone book: redis, shop; NAT rule :8080 -> 172.19.0.3:8080
curl localhost:8080   (round 1)                host:8080 -> DNAT -> shop -> asks 127.0.0.11 "redis?"
                                               -> 172.19.0.2 -> INCR hits = 1 -> "shop hits: 1"
curl localhost:8080   (round 2)                same path -> "shop hits: 2"

docker run -d --name redis-old redis:7-alpine  no --network: lands on default "bridge", 172.18.0.2
docker run -d --name oldbox busybox sleep 3600 default "bridge", 172.18.0.3
docker exec oldbox ping redis-old              no receptionist: "ping: bad address 'redis-old'"
docker exec oldbox ping 172.18.0.2             same floor, by number: 1 packets received, works

docker network connect shopnet oldbox          oldbox now has eth0 = 172.18.0.3 (bridge)
                                               AND eth1 = 172.19.0.4 (shopnet)
docker exec oldbox ping redis                  shopnet receptionist answers 172.19.0.2: works

docker network create vault                    another bridge, 172.20.0.0/16
docker run -d --name secret-db --network vault secret-db = 172.20.0.2, only on vault
docker exec shop ... connect secret-db:6379    "Name does not resolve" (not in shopnet's book)
docker exec shop ... connect 172.20.0.2:6379   "timed out" (iptables drops cross-network packets)

docker rm -f shop redis; docker network rm     shopnet has no desks left -> removed
  shopnet
```

What if you start both containers with plain `docker run` (no `--network`)?
They land on the default `bridge`, the app's `connect("redis", 6379)` fails with
"Name does not resolve", and people "fix" it by hard-coding an IP that changes
on the next restart.

## Learn

### 1. What a Docker network really is

On Linux a Docker **bridge network** is three ordinary kernel features glued
together:

1. A **bridge device** on the host (a virtual network switch). The default one
   is called `docker0`; networks you create are called `br-<id>`.
2. For each container, a **veth pair**: a virtual cable with one end inside the
   container (it shows up as `eth0`) and the other end plugged into the bridge.
3. **iptables rules** on the host that rewrite addresses (NAT) and drop traffic
   between different bridges (isolation).

You can see the bridges from the host:

```
$ ip -br addr | grep -E "docker0|br-"
docker0          UP             172.18.0.1/16
br-276866559cce  UP             172.19.0.1/16
br-ebd08ede9691  UP             172.20.0.1/16
```

Each bridge owns a subnet. The `.1` address is the **gateway**: the host's own
leg on that switch.

### 2. The three networks every Docker host starts with

```
$ docker network ls
NETWORK ID     NAME      DRIVER    SCOPE
b7255961724d   bridge    bridge    local
f7ea314ed9c9   host      host      local
af8c83ab2d91   none      null      local
```

1. **bridge** - the default network. A `docker run` without `--network` lands
   here. Containers get an IP and can reach each other **by IP only**.
2. **host** - no separate network at all: the container shares the host's
   network namespace (lesson 04). The app's port 80 **is** the host's port 80.
3. **none** - the container gets only the loopback card `lo`:

   ```
   $ docker run --rm --network none busybox:1.36 ip -4 addr
   1: lo: <LOOPBACK,UP,LOWER_UP> mtu 65536 qdisc noqueue qlen 1000
       inet 127.0.0.1/8 scope host lo
   ```

   Use it for a batch job that must never touch the network.

### 3. Create a user-defined network and talk by name

Walkthrough for Ravi's shop (an image `shop:1.0` that connects to `redis:6379`):

1. Create the network: `docker network create shopnet`. The driver is
   `bridge` unless you say otherwise.
2. Start Redis on it: `docker run -d --name redis --network shopnet redis:7-alpine`.
3. Start the app on it and publish its port:
   `docker run -d --name shop --network shopnet -p 8080:8080 shop:1.0`.
4. Test from the host:

   ```
   $ curl -s localhost:8080
   shop hits: 1
   $ curl -s localhost:8080
   shop hits: 2
   ```

5. Notice what you did **not** do: no `-p 6379:6379` on Redis. Containers on
   the same network talk on the container port directly. Publishing is only for
   traffic from outside the host. Leaving the database unpublished is safer.

### 4. How the name lookup works: the embedded DNS server

Every container on a user-defined network gets this `/etc/resolv.conf`:

```
$ docker exec shop cat /etc/resolv.conf
# Generated by Docker Engine.
nameserver 127.0.0.11
options timeout:2 attempts:3 ndots:0
```

`127.0.0.11` is Docker's **embedded DNS server**. It knows every container on
the networks you are attached to, by **container name** (and by network
aliases, `--network-alias`). Names it does not know (like `pypi.org`) are
forwarded to the host's normal DNS servers.

```
$ docker exec oldbox nslookup redis
Server:		127.0.0.11
Address:	127.0.0.11:53

Name:	redis
Address: 172.19.0.2
```

On the **default bridge** there is no such server. The container's
`resolv.conf` is just a copy of the host's nameservers, which know nothing
about your containers:

```
$ docker exec oldbox ping -c1 -W2 redis-old
ping: bad address 'redis-old'
$ docker exec oldbox ping -c1 -W2 172.18.0.2
64 bytes from 172.18.0.2: seq=0 ttl=64 time=0.554 ms
1 packets transmitted, 1 packets received, 0% packet loss
```

This is why the first rule of Docker networking is: **always create your own
network** for containers that must talk. (Old tutorials use `--link` to fix
this on the default bridge. It is legacy; do not use it.)

### 5. One container, two networks

A container can sit on many networks. Each one adds a network card:

1. `docker network connect shopnet oldbox` plugs a second card into the
   running container. No restart.
2. Look inside:

   ```
   $ docker exec oldbox ip -4 addr | grep -E "inet|eth"
       inet 127.0.0.1/8 scope host lo
   2: eth0@if8: <BROADCAST,MULTICAST,UP,LOWER_UP,M-DOWN> mtu 1500 qdisc noqueue
       inet 172.18.0.3/16 brd 172.18.255.255 scope global eth0
   3: eth1@if9: <BROADCAST,MULTICAST,UP,LOWER_UP,M-DOWN> mtu 1500 qdisc noqueue
       inet 172.19.0.4/16 brd 172.19.255.255 scope global eth1
   ```

3. Now `docker exec oldbox ping -c1 redis` works, because `oldbox` is on
   `shopnet` and shopnet's DNS knows `redis`.
4. `docker network disconnect bridge oldbox` unplugs a card again.

The classic real-world use: a reverse proxy sits on a `frontend` network and a
`backend` network; the database sits only on `backend`. The proxy can reach the
app, the internet can reach the proxy, nobody outside can reach the database.

### 6. Isolation between networks

Two user-defined networks cannot talk to each other, neither by name nor by
IP. Anu keeps a `secret-db` on a network called `vault`:

```
$ docker network create vault
$ docker run -d --name secret-db --network vault redis:7-alpine
$ docker exec shop python -c "import socket;socket.create_connection(('secret-db',6379),timeout=2)"
socket.gaierror: [Errno -2] Name does not resolve
$ docker exec shop python -c "import socket;socket.create_connection(('172.20.0.2',6379),timeout=2)"
TimeoutError: timed out
```

1. **By name**: shopnet's DNS only lists containers on shopnet.
2. **By IP**: Docker's iptables isolation rules drop packets going from one
   bridge to another. The connection just hangs until the timeout.

To allow it, attach a container to both networks on purpose. Isolation is the
default; connections are opt-in.

### 7. Reading a network with `docker network inspect`

`docker network inspect shopnet` prints JSON. The parts that matter:

```
"Driver": "bridge",
"Config": [ { "Subnet": "172.19.0.0/16", "Gateway": "172.19.0.1" } ],
"Internal": false,
"Containers": {
    "06caaf4f...": { "Name": "shop",  "IPv4Address": "172.19.0.3/16" },
    "aed46ffc...": { "Name": "redis", "IPv4Address": "172.19.0.2/16" }
}
```

A Go template gives one clean line per container:

```
$ docker network inspect -f '{{range .Containers}}{{.Name}} {{.IPv4Address}}{{"\n"}}{{end}}' shopnet
shop 172.19.0.3/16
oldbox 172.19.0.4/16
redis 172.19.0.2/16
```

From the container side: `docker inspect -f '{{.HostConfig.NetworkMode}}' shop`
prints `shopnet`. You cannot remove a network that still has containers on it:

```
$ docker network rm shopnet
Error response from daemon: error while removing network: network shopnet has active endpoints (name:"shop" ...)
```

`Internal: true` (from `docker network create --internal`) is a network with
**no exit to the outside**: containers on it can talk to each other but not to
the internet.

### 8. How traffic leaves and enters (NAT, at a high level)

Container IPs like `172.19.0.3` are private: the outside world cannot send
replies to them. Docker writes iptables NAT rules on the host:

```
$ iptables -t nat -S
-A POSTROUTING -s 172.19.0.0/16 ! -o br-276866559cce -j MASQUERADE
-A POSTROUTING -s 172.18.0.0/16 ! -o docker0 -j MASQUERADE
-A DOCKER ! -i br-276866559cce -p tcp -m tcp --dport 8080 -j DNAT --to-destination 172.19.0.3:8080
```

1. **Going out** (`MASQUERADE`): a packet from `172.19.0.3` leaving the bridge
   gets the host's own IP as its source address. Replies come back to the host,
   and the kernel hands them to the right container. Same trick as your home
   Wi-Fi router.
2. **Coming in** (`DNAT`): a packet for the host's port 8080 gets its
   destination rewritten to `172.19.0.3:8080`. That is exactly what `-p 8080:8080`
   created (lesson 11).

### 9. Host network mode

```
$ docker run -d --name hostweb --network host nginx:1.27-alpine
$ curl -s localhost:80 | head -4
<!DOCTYPE html>
<html>
<head>
<title>Welcome to nginx!</title>
$ docker inspect -f '{{.HostConfig.NetworkMode}} {{json .NetworkSettings.Ports}}' hostweb
host {}
```

1. No `-p` and no NAT: nginx bound port 80 directly on the host.
2. Pros: no NAT overhead, the app sees real client IPs, many ports are easy.
3. Cons: no isolation, two containers cannot both use port 80, and `-p` flags
   are ignored. On Docker Desktop (Mac/Windows) "host" means the hidden Linux
   VM, not your laptop.

### 10. Debugging checklist: "container A cannot reach container B"

1. Are both on the **same user-defined network**? `docker inspect -f '{{json .NetworkSettings.Networks}}' A B`
2. Are you using the **container name** (or alias), not `localhost`? Inside a
   container, `localhost` is the container itself.
3. Are you using the **container port** (6379), not a published host port?
4. Does B listen on `0.0.0.0`, not `127.0.0.1`?
5. Does the name resolve? `docker exec A nslookup B` (busybox) or
   `getent hosts B`.
6. Is B actually running? `docker ps`, `docker logs B`.

## Do it
Open the lab: you will connect Ravi's shop to Redis by name on your own
network, prove the default bridge cannot resolve names, give a container two
network cards, lock a database away on an isolated network, and run nginx in
host mode with no `-p` at all.

## Check yourself
Take the quiz: default vs user-defined bridge, the embedded DNS at
127.0.0.11, what `docker network connect` does, why networks are isolated, and
what host mode changes.

## Interview angle
"How do two containers talk to each other?" is a classic warm-up. Interviewers
want: put them on the same user-defined network, use the container name as the
host name (Docker's embedded DNS), use the container port, do not publish the
database. Strong answers also mention that the default bridge has no DNS, that
`localhost` inside a container means the container itself, how NAT rules make
`-p` work, and when host mode is worth losing isolation.
