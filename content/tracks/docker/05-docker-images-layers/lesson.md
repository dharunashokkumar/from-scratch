---
id: docker-images-layers
title: Images and layers - union filesystem, copy-on-write, tags and digests
track: docker
level: 1
minutes: 45
prerequisites: [docker-namespaces-cgroups]
skills: [image-layers, overlayfs, copy-on-write, image-tags-digests, docker-history, docker-diff, docker-commit]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Why does a second image built `FROM alpine:3.20` download nothing new? Why does
deleting a 500 MB file in a later Dockerfile line not make the image smaller?
Why does a change inside a running container vanish when you recreate it? Why
do serious teams deploy `shop@sha256:...` instead of `shop:latest`? All four
answers come from one idea: **an image is a stack of read-only layers, and a
container adds one thin writable layer on top**. This is the foundation for
every Dockerfile you will write (lesson 06), for build caching (lesson 07) and
for image security (lesson 15). Interviewers ask "what is a layer?", "tag vs
digest?" and "why not use docker commit?" to see if you know what is really
on the disk.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Remember the old **overhead projector** in your
school, where the teacher laid **transparent plastic sheets** on top of each
other. The bottom sheet has the map of India. The next sheet adds the rivers.
The next adds the city names. Looking down from the top you see **one
picture**: map + rivers + cities. Every sheet is **printed and laminated**: you
cannot change it, only add sheets on top.

When a student wants to draw on the picture, the teacher gives them **one
fresh blank sheet** on the very top. The student draws only on that sheet. To
"erase" a city that is printed on a lower sheet, they cannot scratch the
lamination, so they stick a **white patch** over it on their own sheet: from the
top, the city is gone, but it is still printed underneath. Ten students can
share the **same laminated stack** at the same time, each with their own blank
top sheet. When a student leaves, their top sheet goes in the bin; the stack is
untouched.

- layer = one laminated sheet (a read-only set of file changes from one Dockerfile line)
- image = the whole laminated stack + a note card saying how to use it (layers + config: Cmd, Env, WorkingDir)
- base image = the bottom map sheet (alpine:3.20 is one 8.47 MB layer)
- union filesystem (overlayfs) = looking down through all the sheets and seeing one picture
- lower dirs = the laminated sheets (read-only)
- upper dir / container layer = the student's blank top sheet (the only writable place)
- copy-on-write = to change a printed word, first copy it onto your top sheet, then edit the copy
- whiteout = the white patch (a special 0,0 character file that hides a lower file)
- tag = a sticky label on the stack ("shop:1.0", can be peeled off and moved to another stack)
- image ID = the stack's fingerprint (sha256 of its content; same content, same ID)
- digest = the fingerprint printed in the publisher's catalogue (repo@sha256:..., can never point elsewhere)
- `docker history` = list of sheets, newest on top, with who printed each one
- `docker diff` = show what the student drew on their top sheet (A added, C changed, D deleted)
- `docker commit` = laminate the student's top sheet and add it to a new stack

Ways to name an image, from loosest to strictest:

```
reference                          example                            can it change under you?
---------------------------------  ---------------------------------  ---------------------------------
repository only                    alpine                             yes: means alpine:latest, moves often
repository:tag                     alpine:3.20                        yes: maintainers re-push 3.20 with fixes
full tag incl. patch               nginx:1.27.5-alpine                less often, but tags are still movable
image ID                           d9e853e87e55 (local, short)        no, but only meaningful on this host
repository@digest                  alpine@sha256:d9e853e8...b6bc      NO: content-addressed, the same bytes forever
tag@digest                         alpine:3.20@sha256:d9e853e8...     NO: tag is just a comment, digest wins
```

🎬 **What happens to the layers, from build to commit, step by step.** The
Dockerfile in `/lab/shop` is: `FROM alpine:3.20` / `RUN echo "welcome to Ravi's
shop" > /greeting.txt` / `COPY menu.txt /shop/menu.txt` (menu.txt = "tea 10").

```
event                                       layers / files after it
------------------------------------------  ---------------------------------------------------------
alpine:3.20 already on disk                 L1 sha256:08bc4e53... = Alpine userland (8.47 MB)
docker build -t shop:1.0 .
  [1/3] FROM alpine:3.20                    reuse L1 as is (nothing copied, nothing downloaded)
  [2/3] RUN echo ... > /greeting.txt        L2 sha256:347f40c1... = only /greeting.txt (8.19 kB)
  [3/3] COPY menu.txt /shop/menu.txt        L3 sha256:20d3fe5d... = only /shop/menu.txt (12.3 kB)
  done                                      shop:1.0 = [L1, L2, L3] + config Cmd=[/bin/sh]
                                            ID sha256:bd0e3c65...; L1 is SHARED with alpine:3.20
docker tag shop:1.0 shop:latest             no new layers; one more label on the same ID bd0e3c65
docker run -d --name shopbox shop:1.0 \     overlay mount: lower = init layer + L3 + L2 + L1
   sleep 3600                               upper = new EMPTY writable dir (container layer)
exec: echo "coffee 20" >> /shop/menu.txt    copy-up: menu.txt copied from L3 into upper, then edited
                                            upper: /shop/menu.txt = "tea 10 / coffee 20"; L3 unchanged
exec: rm /greeting.txt                      upper: whiteout file greeting.txt (char device 0,0)
                                            L2 still holds greeting.txt; shopbox can no longer see it
exec: touch /tmp/cart/order1                upper: /tmp/cart/order1 (new file, only in upper)
docker diff shopbox                         C /shop/menu.txt  D /greeting.txt  A /tmp/cart/order1
docker run --rm shop:1.0 cat /shop/menu.txt "tea 10"  (a NEW container gets a NEW empty upper layer)
docker commit shopbox shop:1.1-commit       upper laminated into L4 (20.5 kB); shop:1.1-commit =
                                            [L1, L2, L3, L4]; Cmd = [sleep 3600] (copied from shopbox!)
docker rm -f shopbox                        upper deleted; shop:1.0 and shop:1.1-commit unchanged
```

What if you think deleting a file in a later layer makes the image smaller?
`rm /greeting.txt` only adds a whiteout on top; the 8.19 kB layer that holds the
file is still inside the image, so a 500 MB file (or a leaked password) added in
one line and deleted in the next is still shipped to everyone who pulls it.

## Learn

### 1. What is inside an image

An image is two kinds of things:

1. **Layers**: tar archives of file changes, one per Dockerfile line that
   changes files (`FROM`'s base layers, `RUN`, `COPY`, `ADD`). Each layer is
   identified by the sha256 of its content.
2. **Config**: a small JSON document with the default command (`Cmd`,
   `Entrypoint`), environment (`Env`), working directory, exposed ports, the
   ordered list of layer digests (`RootFS.Layers`) and history.

Look at both:

```
$ docker image inspect -f '{{json .RootFS.Layers}}' alpine:3.20
["sha256:08bc4e534116aa76b16015484b82eac51f9a593416feae9296c8a2d4bb7aa4a2"]
$ docker image inspect -f '{{len .RootFS.Layers}}' nginx:1.27-alpine
8
$ docker image inspect -f '{{json .Config}}' shop:1.0 | jq -c '{Cmd,Env,WorkingDir}'
{"Cmd":["/bin/sh"],"Env":["PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"],"WorkingDir":"/"}
```

Alpine is a single layer. nginx:1.27-alpine is eight: an Alpine base plus the
layers its own Dockerfile added.

### 2. docker history: which line made which layer

```
$ docker history nginx:1.27-alpine        (first lines, COMMENT column cut)
IMAGE          CREATED         CREATED BY                                      SIZE
65645c7bb6a0   20 months ago   RUN /bin/sh -c set -x     && apkArch="$(cat …   38.7MB
<missing>      20 months ago   ENV NJS_RELEASE=1                               0B
<missing>      20 months ago   CMD ["nginx" "-g" "daemon off;"]                0B
<missing>      20 months ago   STOPSIGNAL SIGQUIT                              0B
<missing>      20 months ago   EXPOSE map[80/tcp:{}]                           0B
<missing>      20 months ago   ENTRYPOINT ["/docker-entrypoint.sh"]            0B
<missing>      20 months ago   COPY 30-tune-worker-processes.sh /docker-ent…   16.4kB
...
<missing>      22 months ago   ADD alpine-minirootfs-3.21.3-x86_64.tar.gz /…   8.5MB
```

1. Read from the **bottom up**: the bottom line is the first layer.
2. Lines with a size made a **layer**. Lines with `0B` (`ENV`, `CMD`, `EXPOSE`,
   `ENTRYPOINT`, `STOPSIGNAL`) only changed the **config**.
3. `<missing>` is normal: those intermediate steps were built on someone else's
   machine, so there is no local image ID for them. It does not mean anything
   is broken.
4. `--no-trunc` shows the full command of each line. This is how you audit what
   a third-party image actually ran, and how people find secrets that were
   passed in a `RUN` line.

### 3. Walkthrough: build and see layer sharing

1. The lab's Dockerfile:

   ```dockerfile
   FROM alpine:3.20
   RUN echo "welcome to Ravi's shop" > /greeting.txt
   COPY menu.txt /shop/menu.txt
   ```

2. Build it:

   ```
   $ docker build -t shop:1.0 .
   #5 [1/3] FROM docker.io/library/alpine:3.20@sha256:d9e853e87e55526f6b29...
   #6 [2/3] RUN echo "welcome to Ravi's shop" > /greeting.txt
   #7 [3/3] COPY menu.txt /shop/menu.txt
   #8 naming to docker.io/library/shop:1.0 done
   ```

3. Compare the layer lists:

   ```
   $ docker image inspect -f '{{json .RootFS.Layers}}' shop:1.0 | jq
   [
     "sha256:08bc4e534116aa76b16015484b82eac51f9a593416feae9296c8a2d4bb7aa4a2",
     "sha256:347f40c1b654eba2f5953213f26c1a9972b11cc336cab7a771186dbda65344b3",
     "sha256:20d3fe5dcf0e2c4235ea1a63b8df7c8867de40d5177543fa2cc8e147f0c62eda"
   ]
   ```

   The first entry is **exactly** alpine:3.20's layer. It is stored once on disk
   and shared by both images. Ten images built `FROM alpine:3.20` still store the
   8.47 MB base once, and `docker pull` skips layers you already have
   ("Already exists"). This is why small, shared base images save disk, network
   and time.

4. `docker history shop:1.0` shows the two new layers on top:

   ```
   IMAGE          CREATED                  CREATED BY                                      SIZE
   bd0e3c65f9c4   Less than a second ago   COPY menu.txt /shop/menu.txt # buildkit         12.3kB
   <missing>      Less than a second ago   RUN /bin/sh -c echo "welcome to Ravi's shop"…   8.19kB
   <missing>      8 months ago             CMD ["/bin/sh"]                                 0B
   <missing>      8 months ago             ADD alpine-minirootfs-3.20.10-x86_64.tar.gz …   8.47MB
   ```

### 4. Tags, IDs and digests

1. A **tag** is a movable name. `docker tag` adds a name, it copies nothing:

   ```
   $ docker tag shop:1.0 shop:latest
   $ docker tag shop:1.0 ravi/shop:stable
   $ docker images --format '{{.Repository}}:{{.Tag}} {{.ID}}' | grep shop
   shop:1.0 bd0e3c65f9c4
   shop:latest bd0e3c65f9c4
   ravi/shop:stable bd0e3c65f9c4
   ```

   Three names, one image. Tomorrow someone can point `shop:latest` at another
   image; anyone pulling `shop:latest` then gets different bytes.

2. The **image ID** is a sha256 computed from the content. Same content, same ID.
3. A **digest** (`alpine@sha256:d9e8...`) identifies one exact published image
   in a registry. It can never be re-pointed:

   ```
   $ docker images --digests alpine
   REPOSITORY   TAG    DIGEST                                                                    IMAGE ID
   alpine       3.20   sha256:d9e853e87e55526f6b2917df91a2115c36dd7c696a35be12163d44e6e2a4b6bc   d9e853e87e55
   $ docker run --name pinned alpine@sha256:d9e853e87e55526f6b2917df91a2115c36dd7c696a35be12163d44e6e2a4b6bc echo pinned
   pinned
   ```

   In this lab (Docker 29 with the containerd image store) the image ID and the
   repo digest are the same hash. On older setups using the classic overlay2
   store, `docker images` shows a different ID (the hash of the config), but the
   digest works the same way. Production deploys pin by digest so that what you
   tested is byte-for-byte what runs.

### 5. The container layer and copy-on-write

1. Start a container and change three things in it:

   ```
   $ docker run -d --name shopbox shop:1.0 sleep 3600
   $ docker exec shopbox sh -c 'echo "coffee 20" >> /shop/menu.txt; rm /greeting.txt; mkdir -p /tmp/cart; touch /tmp/cart/order1'
   $ docker diff shopbox
   C /shop
   C /shop/menu.txt
   C /tmp
   A /tmp/cart
   A /tmp/cart/order1
   D /greeting.txt
   ```

   `A` added, `C` changed (folders show C because their contents changed), `D`
   deleted.

2. The image did not change at all:

   ```
   $ docker exec shopbox cat /shop/menu.txt
   tea 10
   coffee 20
   $ docker run --rm shop:1.0 cat /shop/menu.txt
   tea 10
   $ docker run --rm shop:1.0 cat /greeting.txt
   welcome to Ravi's shop
   ```

3. How: the container's `/` is an **overlay** mount. Read-only image layers
   are the `lowerdir`s, one empty `upperdir` per container takes all writes:

   ```
   $ mount | grep 494a8174dfe9      (paths shortened: SNAP = .../io.containerd.snapshotter.v1.overlayfs/snapshots)
   overlay on /var/lib/docker/rootfs/overlayfs/494a8174dfe9... type overlay (rw,relatime,
     lowerdir=SNAP/164/fs:SNAP/163/fs:SNAP/162/fs:SNAP/1/fs,
     upperdir=SNAP/165/fs,workdir=SNAP/165/work)
   ```

   In the real run: `1` held Alpine (`bin`, `etc`...), `162` held only
   `greeting.txt`, `163` held only `shop/menu.txt`, `164` is Docker's small
   init layer (`/etc/hosts`, `/etc/hostname`, `/etc/resolv.conf`), and the upper
   dir `165` held `shop/menu.txt` (the copied-up, edited file),
   `tmp/cart/order1`, and `greeting.txt` as a whiteout:

   ```
   c--------- 2 root root 0, 0 Dec 21 14:51 .../snapshots/165/fs/greeting.txt
   ```

4. Copy-on-write cost: the **first** write to a big file copies the whole file
   up. Databases and logs that write a lot should not live in the container
   layer: use volumes (lesson 10), which bypass overlayfs.
5. `docker inspect -s -f '{{.SizeRw}}' shopbox` gave `24576` bytes: the size of
   the upper layer only. Remove the container and that layer is gone.

### 6. docker commit, and why not to use it

```
$ docker commit -m "add coffee" shopbox shop:1.1-commit
sha256:baa174a1fb8cceded746a2b744300b3fe6e521b6b9940e3ee82efbdd9a31542d
$ docker history shop:1.1-commit | head -2
IMAGE          CREATED                  CREATED BY     SIZE      COMMENT
baa174a1fb8c   Less than a second ago   sleep 3600     20.5kB    add coffee
$ docker image inspect -f '{{.Config.Cmd}}' shop:1.1-commit
[sleep 3600]
```

It works: the upper layer became a fourth layer. But:

1. **Not reproducible**: nobody knows what was typed inside the container. A
   Dockerfile is the recipe; a commit is a photo of a messy kitchen.
2. **Surprises**: it copied the container's command, so the new image's default
   is `sleep 3600`, not `/bin/sh`. Also any junk (caches, shell history, test
   files) is frozen into the image.
3. **No review, no CI**: you cannot code-review or rebuild it with a new base
   when a security fix lands.

Use it only to save evidence while debugging. Real images come from Dockerfiles.

### 7. Rules that follow from layers

1. Order Dockerfile lines from rarely changing to often changing (lesson 07).
2. Clean up in the **same** `RUN` line that created the mess
   (`RUN apk add x && rm -rf /var/cache/apk/*`); a later `rm` does not shrink.
3. Never `COPY` secrets: deleting them later leaves them in a lower layer.
4. Pin bases by tag at least, by digest for production.

## Do it
Open the lab: you will count nginx's layers and read its history, build
`shop:1.0` and prove its first layer is alpine's own, give one image three tags,
change files in a running container and read `docker diff` while the image
stays clean, commit the container and discover the copied `Cmd`, and run a
container from an exact digest.

## Check yourself
Take the quiz: what a layer is, which instructions make layers, what
copy-on-write and whiteouts are, tag vs ID vs digest, and why `docker commit`
is not how images are made.

## Interview angle
Expect: "What is a Docker layer?", "Why did my image not get smaller after `rm`?",
"Tag vs digest?", "What is copy-on-write?" and "Why not docker commit?". Answer
with the transparent-sheets model: read-only layers stacked by overlayfs, one
writable container layer, copy-up on first write, whiteouts for deletes. For
tags vs digests say: tags move, digests are content-addressed and immutable, so
production pins digests.
