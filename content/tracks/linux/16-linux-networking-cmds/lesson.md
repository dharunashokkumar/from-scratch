---
id: linux-networking-cmds
title: Networking from the command line
track: linux
level: 2
minutes: 35
prerequisites: [linux-processes-signals]
skills: [ip-addr-route, ss-sockets, curl-debugging, name-resolution, etc-hosts]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"The service can't reach the API" is a ticket you will get in your first week.
The cause is almost always one of four things: the name points to the wrong
address, there is no way to get there, nothing is listening, or the app itself
is unhappy. A handful of commands tells you which one in under a minute, so you
fix the right thing instead of restarting everything.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You want to visit a friend called "api.internal" who
lives in a big apartment building. First you need the **street address**: you
look in your **own pocket notebook**, and only if the name is not there do you
phone the **city directory**. Then you need a **road** to that address: you
leave your house by one of its **doors** and, for far places, go to the main
**junction**. At the building you ring **flat number 8080**. Someone must be
**at home in that flat** to open the door. Only then can you ask your question,
"are you healthy?", and get an answer.

- name (`api.internal`) = your friend's name; computers cannot visit a name
- IP address (`127.0.0.1`, `10.255.255.1`) = the street address
- name resolution = finding the address for a name
- `/etc/hosts` = your pocket notebook (a local list of `IP name` lines)
- DNS = the city directory you phone; which directory is in `/etc/resolv.conf`
- `/etc/nsswitch.conf` (`hosts: files dns`) = the rule "notebook first, then directory"
- interface (`eth0`, `lo`) = a door of your house; `lo` (loopback) is a door back into your own house
- routing table (`ip route`) = the map saying which door to use for which addresses
- default gateway (`default via 172.17.0.1`) = the main junction for everything else
- port (`8080`) = the flat number inside the building
- listening = someone is at home in that flat, waiting for the bell
- `127.0.0.1:8080` = answers only visitors from inside the same building
- `0.0.0.0:8080` = answers the bell at every entrance
- `ss -tlnp` = the building's list of who is at home in which flat
- `curl -v` = you, visiting and writing down every step out loud
- HTTP status (200, 404) = the answer you get once the door opens

What you can see, and what it tells you:

```
result you see                        plain meaning                           look next at
curl: (6) Could not resolve host      no address found for the name           /etc/hosts, DNS, spelling
Trying 10.255.255.1:8080...           this is the address it USED             is that the right IP? getent hosts
curl: (7) ... Connection refused      building answered: nobody in that flat  ss -tlnp on the target: right port? right IP?
curl: (28) ... Timeout was reached    no answer at all                        wrong IP, no route, firewall drops packets
curl: (7) ... No route to host        a router said: cannot get there         ip route, the network
< HTTP/1.0 200 OK                     door opened, friend is healthy          done (check the body too)
< HTTP/1.0 404 Not Found              right building, wrong room (path)       the URL path
< HTTP/1.1 500 / 502 / 503            the app itself is unhappy               the app's logs

LISTEN 127.0.0.1:8080                 only this machine can connect
LISTEN 0.0.0.0:8080                   every IPv4 address of this machine
LISTEN [::]:8080 or *:8080            every address (IPv6, often IPv4 too)
```

🎬 **What happens, step by step.** The break-fix lab: `curl
http://api.internal:8080/health` fails. health-api is started from
`/etc/default/health-api`, which says `BIND=127.0.0.1` and `PORT=8081`, and
`/etc/hosts` has a stale line `10.255.255.1 api.internal`.

```
command (who)                               state / output after it
------------------------------------------  -------------------------------------------------------
curl -v http://api.internal:8080/health     * IPv4: 10.255.255.1
                                            *   Trying 10.255.255.1:8080...
                                            fails (refused or timed out, depends on the network)
getent hosts api.internal                   10.255.255.1    api.internal       <- wrong address
grep hosts /etc/nsswitch.conf               hosts: files dns  -> the notebook wins over DNS
grep api.internal /etc/hosts                10.255.255.1	api.internal       <- the stale line
dig +short api.internal                     (empty: DNS does not know the name at all)
fix 1: replace the line in /etc/hosts       /etc/hosts: 127.0.0.1	api.internal
       (grep -v ... > new; cat new > /etc/hosts)
getent hosts api.internal                   127.0.0.1       api.internal       <- name fixed
curl -v http://api.internal:8080/health     *   Trying 127.0.0.1:8080...
                                            connect to 127.0.0.1 port 8080 ... failed: Connection refused
ss -tlnp                                    LISTEN 127.0.0.1:8081  users:(("python3",pid=716,fd=3))
                                            <- someone is home, but in flat 8081, not 8080
cat /etc/default/health-api                 BIND=127.0.0.1  PORT=8081  (changed "last night")
fix 2: PORT=8080, kill 716, start again     health-api started on 127.0.0.1:8080 (pid 768)
ss -tlnp                                    LISTEN 127.0.0.1:8080  users:(("python3",pid=768,fd=3))
curl -v http://api.internal:8080/health     * Connected to api.internal (127.0.0.1) port 8080
                                            < HTTP/1.0 200 OK
                                            OK
curl -s -o /dev/null -w '%{http_code}\n' ...  200
```

What if you fix only `/etc/hosts` and stop? curl now tries `127.0.0.1:8080`
and gets "Connection refused", because health-api still listens on 8081. And
"just restart it" would not help either: it reads the same config and comes
back on 8081.

## Learn

A request like `curl http://api.internal:8080/health` goes through four
stages: **name, route, connect, HTTP**. Debug them in that order. Each stage
can only work if the one before it worked, so the first failing stage is where
the problem is.

### 1. Stage one: name to IP

Computers talk to **IP addresses** (like `127.0.0.1`), not names. Turning a
name into an IP is **name resolution**. Step by step, for a normal program on
Ubuntu:

1. The program asks the C library to resolve `api.internal`.
2. The library reads `/etc/nsswitch.conf`. The line `hosts: files dns` means
   "look in `/etc/hosts` first, then ask DNS".
3. `/etc/hosts` is a plain local list of `IP name` lines. If the name is
   there, the search **stops**, even if the line is wrong.
4. Only if it is not there, the library asks **DNS** (the internet's phone
   book). The DNS server to ask is in `/etc/resolv.conf` (`nameserver ...`).

| Command | What it asks |
|---|---|
| `getent hosts api.internal` | the same path a program uses (files, then DNS) |
| `dig api.internal` | DNS **only**, it ignores `/etc/hosts` |

Real output from the lab box before the fix:

```
$ getent hosts api.internal
10.255.255.1    api.internal
$ dig +short api.internal
$
```

`getent` found an address, `dig` found nothing (the full `dig` output says
`status: NXDOMAIN`, "no such name"). When the two disagree, the answer came
from `/etc/hosts`. A stale line there beats a correct DNS record every time.

**Editing `/etc/hosts` in Docker.** Inside a container `/etc/hosts` is a
**bind-mounted** file (a file from the host placed over the container's path).
`sed -i` writes a new file and renames it over the old one, and the rename
fails:

```
$ sed -i 's/a/a/' /etc/hosts
sed: cannot rename /etc/sed7Y4oN3: Device or resource busy
```

Edit it in place with an editor, or write the new content with
`cat new > /etc/hosts`, which keeps the same file.

### 2. Stage two: is there a route?

Your machine has **interfaces** (network cards, real or virtual, plus `lo`,
the loopback that is the machine talking to itself) and a **routing table**
that says which interface to use for which addresses.

```
$ ip -br a
lo               UNKNOWN        127.0.0.1/8
eth0@if231       UP             172.17.0.2/16
$ ip route
default via 172.17.0.1 dev eth0
172.17.0.0/16 dev eth0 proto kernel scope link src 172.17.0.2
$ ip route get 1.1.1.1
1.1.1.1 via 172.17.0.1 dev eth0 src 172.17.0.2 uid 0
```

How to read it:
1. `ip -br a` (brief addresses): each interface, its state (`UP`), and its IP
   with the network size (`/16`).
2. `172.17.0.0/16 dev eth0`: addresses in that range are on the local network,
   reached directly through `eth0`.
3. `default via 172.17.0.1`: everything else goes to the **gateway**
   (the router) at 172.17.0.1.
4. `ip route get <ip>` answers "which way would a packet to this IP go?".
   For `127.0.0.1` it answers `local 127.0.0.1 dev lo`: it never leaves the box.

`ping -c 3 10.0.0.5` tests whether a host answers at all. It uses **ICMP**,
which firewalls often block, so "no ping" does not prove "host down".

### 3. Stage three: can we connect to the port?

A **port** is a number that picks one program on a host. A program that waits
for connections is **listening** on an IP and port. A **socket** is one end of
a connection. TCP connections begin with a short handshake; if it completes,
you are connected.

```
ss -tlnp           # t=TCP l=listening n=numbers p=process: who listens where
ss -tanp           # all TCP connections, with their state
nc -zv host 8080   # just try to connect, send nothing
```

Real `ss -tlnp` on the lab box, before the port fix:

```
State  Recv-Q Send-Q Local Address:Port Peer Address:PortProcess
LISTEN 0      5          127.0.0.1:8081      0.0.0.0:*    users:(("python3",pid=716,fd=3))
```

Read it left to right: state `LISTEN`; local address `127.0.0.1:8081`, so
only this machine, on port 8081; and the process, `python3` with PID 716,
using file descriptor 3. Nothing listens on 8080, so a connect to 8080 is
refused. `nc` says it in one line each:

```
nc: connect to api.internal (127.0.0.1) port 8080 (tcp) failed: Connection refused
Connection to api.internal (127.0.0.1) 8081 port [tcp/tproxy] succeeded!
```

The two failures you must tell apart:

| You see | What happened | Typical causes |
|---|---|---|
| Connection refused | the host answered at once: "nobody on that port" | service down, wrong port, listening only on 127.0.0.1 |
| Timed out | no answer at all, curl gave up | wrong IP, no route, a firewall silently dropping packets |

A timeout looks like this (a firewall rule dropped the packets):
`curl: (28) Failed to connect to 10.255.255.1 port 8080 after 3002 ms: Timeout was reached`.
Always add `--max-time 5` (or `--connect-timeout`) when testing, or you may
wait minutes for a timeout.

`ss -tanp` also shows connections that are not listening, with states like
`ESTAB` (connected) and `TIME-WAIT` (just closed, kept a short while). Many
`SYN-SENT` lines mean you are knocking and nobody answers.

### 4. Stage four: what does the app say?

Now the network is fine; ask the app.

```
curl -v http://api.internal:8080/health   # shows "Trying IP:port", headers, status
curl -I http://host/                      # headers only (a HEAD request)
curl -s -o /dev/null -w '%{http_code}\n' http://host/   # just the status code
```

`curl -v` is the best single tool. After the fix, its key lines are:

```
* IPv4: 127.0.0.1
*   Trying 127.0.0.1:8080...
* Connected to api.internal (127.0.0.1) port 8080
> GET /health HTTP/1.1
> Host: api.internal:8080
< HTTP/1.0 200 OK
< Content-Type: text/plain
OK
```

1. `* IPv4:` and `Trying`: which IP it used. A wrong IP here = stage one.
2. `Connected to`: stage three passed.
3. Lines with `>` are what curl **sent**; lines with `<` are what came
   **back**. `200 OK` is success; `404` is a wrong path; `5xx` is a broken app.
4. The last line is the body.

Two surprises: `curl -I` sends `HEAD`, and some apps do not support it (this
tiny server answers `501 Unsupported method ('HEAD')` while `GET` works). And
curl's own exit code tells the stage in scripts: 6 = could not resolve, 7 =
could not connect, 28 = timeout, 0 = got an answer (even a 404, unless you add
`-f`).

### 5. Recipe: "service A can't reach service B"

1. Reproduce from A, with the exact URL A uses: `curl -v --max-time 5 URL`.
2. Name: `getent hosts NAME`; compare with `dig +short NAME`; read
   `/etc/hosts`.
3. Route: `ip route get IP`.
4. Port: on B, `ss -tlnp | grep PORT`. Right port? Right address
   (`127.0.0.1` vs `0.0.0.0`)? From A, `nc -zv IP PORT`.
5. App: status code, body, then B's logs.
6. Fix the smallest thing, then test again **by name**, the way clients do.

## Do it
Open the break-fix lab: `curl http://api.internal:8080/health` fails on a box
where the API is "definitely running". Find out why with `curl -v`, `getent`
and `ss`, and fix it without touching the URL.

## Check yourself
Take the quiz: reading `ss` output, refused vs timed out, and why `dig` and
`getent` can disagree.

## Interview angle
"Service A can't reach service B" is a classic troubleshooting round. Walk the
stages out loud: resolve the name, check the route, test the port, then the
app. Say what each result rules out. Candidates who jump to "restart it" or
"open the firewall" without evidence lose points.
