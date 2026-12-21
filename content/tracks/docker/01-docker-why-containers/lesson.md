---
id: docker-why-containers
title: Why containers? Images, containers and the Docker engine
track: docker
level: 0
minutes: 30
prerequisites: [linux-processes-signals]
skills: [container-concept, docker-image-concept, docker-architecture, docker-cli-basics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Ravi wrote a small `shop` web app on his laptop. It runs fine there. He copies
it to the company server and it crashes: the server has a different Python, an
older library, a missing system package and a different config path. Ravi says
the most famous sentence in software: **"but it works on my machine"**.

Containers exist to kill that sentence. You pack the app **together with
everything it needs** (the exact Python, the libraries, the files) into one
sealed package called an **image**, and you run that same image on your
laptop, in CI and on the server. Every backend, DevOps and SRE job today ships
software this way, and the first interview question about Docker is almost
always "why do we use containers at all?". This lesson answers it from zero and
teaches the three parts of Docker you will talk to every day: the **client**,
the **daemon** and the **registry**.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **tiffin box service**. Ravi's mother
cooks lunch at home (Ravi's laptop). If Ravi only sends the **recipe** to his
office canteen (the server), the canteen uses its own rice, its own salt and
its own stove, and the food tastes different. That is "works on my machine".

So instead, the mother packs the **finished food in a sealed tiffin box**: rice,
curry, pickle, spoon, everything inside. Wherever the box is opened, the lunch
is exactly the same. The box has a **label** on top (name and version). A
**master copy** of each box is kept in a **big cold store** in town, and any
canteen can ask for a copy. In each canteen there is **one kitchen manager**
who takes orders, fetches boxes from the cold store, and serves them on
plates. Ravi never talks to the cold store himself: he gives his order to the
manager through a **small order window**.

- app = the lunch (Ravi's `shop` program)
- dependencies = rice, salt, pickle, spoon (Python 3.12, libraries, config files)
- image = the sealed master tiffin box (read-only package: app + everything it needs)
- tag = the label on the box (`shop:1.0`, `alpine:3.20`: name, then version)
- container = one plate actually being served from a copy of the box (a running instance)
- registry = the cold store in town (Docker Hub, or a private registry; stores images)
- docker pull = the manager fetches a box from the cold store (download an image)
- Docker daemon (`dockerd`) = the kitchen manager (does the real work: images, containers, networks)
- Docker client (`docker` command) = Ravi writing an order slip (sends requests to the daemon)
- `/var/run/docker.sock` = the order window (the socket the client and daemon talk through)
- host = the canteen itself (the Linux machine the daemon runs on)

The four ways people ship software, and what goes wrong:

```
method                         what travels           classic problem
-----------------------------  ---------------------  ------------------------------------------
copy code + "install guide"    code + a README        server has other versions -> "works on my machine"
copy code + install script     code + setup.sh        script breaks on another OS or a year later
full virtual machine image     whole OS + kernel + app works, but GBs in size, minutes to boot
container image                app + its userland     same everywhere, MBs, starts in < 1 second
                               (no kernel)            (needs a Linux kernel on the host)
```

🎬 **What Docker does when Ravi types `docker run --name hello busybox:1.36 echo "hello from the shop server"`, step by step.**

```
event                                         state after it
--------------------------------------------  ---------------------------------------------------
Ravi presses Enter                            client "docker" turns the command into an API
                                              request: "create + start a container"
request goes through /var/run/docker.sock     daemon dockerd receives it
daemon: do I have busybox:1.36 locally?       yes here (preloaded) -> use it
                                              (if no: pull from the registry first; no internet
                                              in our lab, so we only use preloaded images)
daemon creates container "hello"              state = created; gets ID 942dd1f4fb74,
                                              its own writable layer on top of the image
daemon starts it                              state = running; process: echo "hello from ..."
echo prints one line                          output -> daemon -> client -> your screen:
                                              "hello from the shop server"
echo finishes (its job is done)               main process ended -> container stops
                                              state = exited, exit code 0
docker ps                                     shows nothing (only RUNNING containers)
docker ps -a                                  hello   Exited (0)   (it still exists, stopped)
image busybox:1.36                            unchanged; can start 100 more containers from it
```

What if Ravi copies only `app.py` to the server instead of an image? The server
runs it with its own Python 3.12.3 and its own libraries, not the 3.12.16 he
tested with, and he is back to "but it works on my machine".

## Learn

### 1. The problem: dependency hell

A program never runs alone. Ravi's `shop` app needs:

1. a **language runtime** (Python 3.12, with one exact patch level),
2. **libraries** (a web framework, a database driver, each with a version),
3. **system packages** (OpenSSL, timezone data, CA certificates),
4. **files and config** (templates, a config file at a fixed path),
5. **environment** (variables like `PORT=8080`).

On Ravi's laptop all five are just right because he installed them over months.
On the server each one can differ. Two apps on the same server can also
**fight**: Anu's `notes` API needs library version 1, Ravi's `shop` needs
version 2, and only one can be installed system-wide. This mess is called
**dependency hell**.

You can see the problem even in our lab. The lab machine has one Python, the
`python:3.12-alpine` image has another:

```
$ python3 --version
Python 3.12.3
$ docker run --rm python:3.12-alpine python --version
Python 3.12.16
```

Both say "3.12", but the patch level differs. A bug fixed in 3.12.16 still
exists on the lab machine. With containers you do not care what the machine
has: the app always runs with the Python **inside its image**.

### 2. Image and container: the two words you must never mix up

1. An **image** is a read-only package: a filesystem (the app, its runtime, its
   libraries, a tiny Linux userland like Alpine) plus some settings (which
   command to start, which environment variables). It never changes once built.
   You name it `repository:tag`, for example `alpine:3.20` or `shop:1.0`.
2. A **container** is a running (or stopped) instance made from an image. Docker
   gives it a thin **writable layer** on top of the image, its own process, its
   own view of the network and files. You can start 50 containers from one image.
3. The relationship is like a **class and its objects** in programming: the
   image is the class, each container is an object made from it.

One rule to remember: **an image is a thing on disk, a container is a process
plus its writable layer.**

### 3. The parts of Docker

Docker is not one program. It is a small team:

1. **Docker client** (`docker`): the command you type. It does no real work. It
   turns `docker run ...` into an HTTP API request.
2. **Docker daemon** (`dockerd`): a background service that does all the real
   work: pulls images, creates containers, sets up networks and volumes. It runs
   as root on the host.
3. **The socket** `/var/run/docker.sock`: the file the client and the daemon
   talk through. Whoever can write to it controls the daemon (which is why being
   in the `docker` group is almost the same as being root):

   ```
   $ ls -l /var/run/docker.sock
   srw-rw---- 1 root docker 0 Dec 21 14:37 /var/run/docker.sock
   ```

4. **containerd and runc**: helpers under the daemon. `containerd` manages
   container lifecycles and image storage, `runc` is the small tool that
   actually asks the Linux kernel to create the container process. Lesson 04
   shows what runc asks the kernel for.
5. **Registry**: a server that stores images. Docker Hub is the default public
   one; companies run private ones (lesson 14). `docker pull` downloads from it,
   `docker push` uploads to it.

### 4. Walkthrough: talk to the client and the daemon

1. Ask both sides for their version:

   ```
   $ docker version
   Client:
    Version:           29.1.3
    API version:       1.52
    Go version:        go1.24.4
    ...
   Server:
    Engine:
     Version:          29.1.3
     API version:      1.52 (minimum version 1.44)
   ```

   Two blocks: **Client** is the `docker` command, **Server** is `dockerd`. If
   the daemon is not running, the Server block is replaced by an error. We can
   fake that by pointing the client at a socket that does not exist:

   ```
   $ DOCKER_HOST=unix:///tmp/nope.sock docker ps
   failed to connect to the docker API at unix:///tmp/nope.sock; check if the
   path is correct and if the daemon is running: dial unix /tmp/nope.sock:
   connect: no such file or directory
   ```

   When you see this in real life, the daemon is down or you lack permission on
   the socket. The client alone can do nothing.

2. Ask the daemon about itself. `--format` picks single fields so you do not
   have to read 60 lines:

   ```
   $ docker info --format '{{.ServerVersion}} {{.Driver}} {{.Images}}'
   29.1.3 overlayfs 7
   ```

   Version 29.1.3, storage driver `overlayfs` (how image layers are stacked,
   lesson 05), 7 images stored.

### 5. Walkthrough: your first containers

1. Run a one-shot container. busybox is a 2 MB image with tiny versions of
   common Unix tools:

   ```
   $ docker run --name hello busybox:1.36 echo "hello from the shop server"
   hello from the shop server
   ```

   `docker run` = create + start. `--name hello` gives it a name you choose
   (otherwise Docker invents one like `pensive_mclean`). Everything after the
   image name is the command to run inside.

2. Run one that proves it carries its own files:

   ```
   $ docker run --name whoami alpine:3.20 cat /etc/os-release
   NAME="Alpine Linux"
   ID=alpine
   VERSION_ID=3.20.10
   ```

   The lab machine is Ubuntu 24.04, yet `cat` inside the container read an
   Alpine file. The container sees the image's files, not the host's.

3. List running containers, then all containers:

   ```
   $ docker ps
   CONTAINER ID   IMAGE     COMMAND   CREATED   STATUS    PORTS     NAMES
   $ docker ps -a          (CREATED and PORTS columns cut to fit the page)
   CONTAINER ID   IMAGE          COMMAND                  STATUS                     NAMES
   aaffdc6475f8   alpine:3.20    "cat /etc/os-release"    Exited (0) Less than ...   whoami
   942dd1f4fb74   busybox:1.36   "echo 'hello from th…"   Exited (0) Less than ...   hello
   ```

   `docker ps` is empty because both programs finished. A container lives only
   as long as its main process. `docker ps -a` shows the stopped ones too, with
   exit code 0 (success). They stay on disk until you remove them.

4. List images:

   ```
   $ docker images
   IMAGE                ID             DISK USAGE   CONTENT SIZE   EXTRA
   alpine:3.20          d9e853e87e55       12.2MB         3.71MB   U
   busybox:1.36         73aaf090f3d8       6.76MB         2.21MB   U
   nginx:1.27-alpine    65645c7bb6a0       74.5MB         21.9MB
   python:3.12-alpine   3ed2b2d6f92e       74.9MB         18.8MB
   ...
   ```

   `U` in EXTRA means "in use by a container". Note the sizes: a whole Alpine
   userland is about 12 MB on disk. A VM image is usually gigabytes.

5. A throwaway container: `--rm` deletes the container as soon as it exits.
   Use it for one-off commands so `docker ps -a` does not fill up:

   ```
   $ docker run --rm python:3.12-alpine python --version
   Python 3.12.16
   ```

### 6. What containers do NOT solve

1. A container uses the **host's Linux kernel**. A Linux image does not run
   natively on Windows or macOS; Docker Desktop hides a small Linux VM to do it.
2. An image built for `amd64` CPUs does not run natively on `arm64` (Apple M
   chips, Graviton) unless a multi-arch image exists.
3. Containers are not a security wall as strong as a VM (lesson 02 and 04).
4. Data written inside a container is lost when you delete it. Keep data in
   volumes (lesson 10).

## Do it
Open the lab: you will ask the client and the daemon for their versions, read
facts from `docker info`, run your first busybox and alpine containers, prove a
container carries its own files and its own Python, and list images and
containers into files that the checker reads.

## Check yourself
Take the quiz: image vs container, what the daemon does, what the socket is,
why `docker ps` can be empty after `docker run`, and what containers do not fix.

## Interview angle
"Why containers?" is the warm-up in almost every DevOps interview. A strong
answer names the problem (dependency drift between laptop, CI and prod),
the fix (ship an immutable image with the app and its userland, run the same
image everywhere), and the honest limits (shared kernel, CPU architecture,
data must live outside). Being able to say "the CLI is only a client; dockerd
does the work over /var/run/docker.sock" shows you understand the parts.
