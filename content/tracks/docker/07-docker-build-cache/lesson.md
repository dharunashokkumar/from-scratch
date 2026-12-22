---
id: docker-build-cache
title: The build cache and .dockerignore
track: docker
level: 1
minutes: 35
prerequisites: [docker-dockerfile-basics]
skills: [build-cache, layer-ordering, dockerignore, build-context, no-cache]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A build that takes 8 minutes on every one-line code change kills a team: CI
queues grow, people stop running tests, and hot fixes wait. The same Dockerfile
with its lines in the right order builds in 2 seconds, because Docker **reuses**
the work it already did. Interviewers love this topic because it shows whether
you have really maintained a Dockerfile: "why is my build slow?", "why did my
dependencies reinstall when I only changed one file?", "why is the image 200 MB
bigger than the app?" and "how did a `.env` file end up inside the image?" all
have the same few answers, and you learn them here.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **stack of pancakes** that a cook makes
from a recipe card, one pancake per line. After making each pancake the cook
writes a **label** on it: "made from this line, with these exact ingredients".
The cook keeps old pancakes in a **fridge**. Next time you hand over the same
card, the cook walks down the card from the top and, for each line, asks one
question: "is there a pancake in the fridge with exactly this label, sitting on
exactly the same pancakes below it?" If yes, the cook takes it from the fridge
(CACHED, takes no time). The **first** time the answer is "no", the cook must
cook that pancake fresh, and because every pancake sits on the one below it,
**every pancake above it must be cooked fresh too**, even if those lines did
not change.

- layer = one pancake (the files one Dockerfile line added)
- build cache = the fridge of old pancakes (layers kept from earlier builds)
- cache key = the label (the instruction text + its inputs + the layer below)
- cache hit / `CACHED` = pancake taken from the fridge (no work, instant)
- cache miss = no matching label, cook it fresh (the line really runs)
- miss chain = once one pancake is fresh, every pancake on top is fresh too
- build context = the shopping bag you hand the cook (the folder after `docker build`)
- `.dockerignore` = a list of things NOT to put in the bag (never sent, never copied)
- `--no-cache` = "ignore the fridge, cook everything fresh"
- dependency manifest = the shopping list of libraries (`requirements.txt`, `go.mod`, `package.json`, `deps.txt`)

What goes into the label (cache key) of each kind of line:

```
instruction        label is made of                               cache breaks when
-----------------  ---------------------------------------------  --------------------------------
FROM image:tag     the exact image digest                         the base image is updated/pulled
RUN cmd            the command TEXT only (not what it downloads)  you change the text of the line
COPY / ADD files   a checksum of every copied file's content      any copied byte changes
                   (+ names and permissions)                      (mtime alone does not matter)
ENV / WORKDIR /    the text of the line                           you change the line
CMD / EXPOSE
any line           + the layer below it                           ANY earlier line missed

--no-cache         ignore every label, run every line             always (slow, clean rebuild)
.dockerignore      files listed are never sent, never hashed      editing an ignored file
                                                                  changes nothing in the build
```

🎬 **What two builds do, step by step.** Ravi's `shop` folder holds `app.py`
(changes many times a day), `deps.txt` (three libraries, changes once a month)
and `install-deps.sh` (a slow installer: 2 s per library, like `pip install`).

```
BAD ORDER                              state after it
-------------------------------------  -------------------------------------------------
Dockerfile: FROM / WORKDIR /app /
COPY . . / RUN sh install-deps.sh
build 1 (shop:1.0)                     fridge empty -> every line cooked
  [1/4] FROM python:3.12-alpine        base layers (already on disk)
  [2/4] WORKDIR /app                   layer: empty /app
  [3/4] COPY . .                       layer: app.py, deps.txt, install-deps.sh
  [4/4] RUN sh install-deps.sh         layer: /opt/deps (3 libraries)   6.2 s
                                       total 8.8 s
edit app.py ("v1" -> "v2")
build 2 (shop:1.1)
  [2/4] WORKDIR /app                   label matches -> CACHED
  [3/4] COPY . .                       checksum of app.py changed -> MISS, cooked fresh
  [4/4] RUN sh install-deps.sh         text same, but layer below is new -> MISS
                                       libraries installed AGAIN          6.2 s
                                       total 8.7 s for a one-word change

GOOD ORDER
Dockerfile: FROM / WORKDIR /app /
COPY deps.txt install-deps.sh ./ /
RUN sh install-deps.sh / COPY . .
build 3 (shop:1.2)                     new lines -> cooked once
  [3/5] COPY deps.txt install-deps.sh  layer: only the 2 rarely-changed files
  [4/5] RUN sh install-deps.sh         layer: /opt/deps                  6.2 s
  [5/5] COPY . .                       layer: app.py and the rest
edit app.py ("v2" -> "v3")
build 4 (shop:1.3)
  [2/5] WORKDIR /app                   CACHED
  [3/5] COPY deps.txt install-deps.sh  files unchanged -> CACHED
  [4/5] RUN sh install-deps.sh         text same + layer below same -> CACHED
  [5/5] COPY . .                       app.py changed -> MISS (only this line runs)
                                       total 2.0 s
edit deps.txt (add a 4th library)
build 5
  [3/5] COPY deps.txt ...              checksum changed -> MISS
  [4/5] RUN sh install-deps.sh         MISS (chain) -> installs 4 libraries, correct
  [5/5] COPY . .                       MISS (chain)
```

Without the "copy the manifest first" order, every typo fix in `app.py`
reinstalls every library, so a 2-second build becomes an 8-minute build in a
real project with hundreds of packages.

## Learn

### 1. How Docker decides "CACHED" or "run it"

Every line of a Dockerfile that you build produces a layer, and BuildKit (the
build engine inside Docker) remembers each layer together with a **cache key**.
When you build again, it walks down the Dockerfile from the top. For each line:

1. It computes the key for this line: the instruction text, plus a checksum of
   any files the line copies, plus the key of the layer below.
2. If a layer with that exact key exists, it prints `CACHED` and reuses it.
3. If not, it runs the line for real. From then on every later line also has a
   new "layer below", so every later line runs too. This is the **miss chain**.

Two consequences that surprise people:

- `RUN` is keyed on its **text**, not on the outside world. `RUN apk add curl`
  stays CACHED for months even if a newer curl comes out, until the line text
  or something above it changes.
- `COPY` is keyed on file **content**. Touching a file (new modification time,
  same bytes) does not break the cache; changing one byte does.

### 2. Worked example: watch the miss chain

Ravi's first Dockerfile copies everything, then installs:

```dockerfile
FROM python:3.12-alpine
WORKDIR /app
COPY . .
RUN sh install-deps.sh
CMD ["python", "app.py"]
```

1. Build once. Use `--progress=plain` (or pipe the output to a file) to get
   one line per event instead of the animated view:

   ```
   $ docker build --progress=plain -t shop:1.0 .
   #4 transferring context: 62.93MB 0.6s done
   #6 [2/4] WORKDIR /app
   #7 [3/4] COPY . .
   #8 [4/4] RUN sh install-deps.sh
   #8 0.196 installing flask-lite==2.1
   #8 2.197 installing requests-mini==1.4
   #8 4.198 installing pricing-utils==0.9
   #8 6.200 deps ready: 3 packages
   #8 DONE 6.2s
   real    0m8.818s
   ```

2. Change one word in `app.py` and build again:

   ```
   $ docker build --progress=plain -t shop:1.1 .
   #6 [2/4] WORKDIR /app
   #6 CACHED
   #7 [3/4] COPY . .
   #7 DONE 0.1s
   #8 [4/4] RUN sh install-deps.sh
   #8 0.128 installing flask-lite==2.1
   ...
   #8 DONE 6.2s
   real    0m8.664s
   ```

   `WORKDIR` was reused. `COPY . .` missed because `app.py` changed, and the
   install ran again only because it sits **after** the miss.

### 3. Order lines from "rarely changes" to "often changes"

The fix is to give the slow step its own small input:

```dockerfile
FROM python:3.12-alpine
WORKDIR /app
COPY deps.txt install-deps.sh ./     # the shopping list only
RUN sh install-deps.sh               # slow, now depends only on the list
COPY . .                             # the code, changes all day
CMD ["python", "app.py"]
```

After one warm-up build, a code change gives:

```
#6 [2/5] WORKDIR /app
#6 CACHED
#7 [3/5] COPY deps.txt install-deps.sh ./
#7 CACHED
#8 [4/5] RUN sh install-deps.sh
#8 CACHED
#9 [5/5] COPY . .
#9 DONE 0.1s
real    0m2.024s
```

From 8.7 s to 2.0 s, and in a real project (hundreds of pip or npm packages)
from minutes to seconds. The same pattern in every language:

| Language | Copy first | Then run | Then copy |
|---|---|---|---|
| Python | `requirements.txt` | `pip install -r requirements.txt` | `.` |
| Go | `go.mod go.sum` | `go mod download` | `.` |
| Node | `package.json package-lock.json` | `npm ci` | `.` |

General rule, top to bottom: base image, system packages, users and folders,
dependency manifest, dependency install, application code, config like `CMD`.

### 4. The build context and .dockerignore

`docker build .` first packs the folder `.` (the **build context**) and sends
it to the daemon. In Ravi's folder there was a forgotten 60 MB `junk/` dump and
a `.env` file with `DB_PASSWORD=hunter2`. Look what happened:

1. The first build sent the whole bag: `transferring context: 62.93MB`.
2. `COPY . .` put the junk and the secret **into the image**:

   ```
   $ docker run --rm shop:1.3 sh -c 'cat /app/.env; du -sh /app/junk'
   DB_PASSWORD=hunter2
   60.0M   /app/junk
   ```

   Anyone who can pull `shop:1.3` can read the password.

A `.dockerignore` file in the root of the context lists paths to leave out.
The patterns look like `.gitignore`, but they start at the context root: `*.log`
matches only there, `**/*.log` matches in every folder:

```
junk/
.env
.git
**/*.log
```

After adding it, the rebuild shows `load .dockerignore ... transferring
context: 62B` (the ignore file itself), the junk and `.env` are gone from
`/app`, and `docker images` shows the difference:

```
IMAGE      ID             DISK USAGE   CONTENT SIZE
shop:1.4   91e979d238a3        200MB           81MB    <- before .dockerignore
shop:1.5   8bb18cf67876       74.3MB         18.1MB    <- after
```

Ignored files are not even hashed, so editing them no longer breaks the cache
of `COPY . .`. Always ignore: `.git`, `.env` and other secrets, local build
output (`node_modules`, `__pycache__`, `bin/`), logs, test data dumps.

Note: BuildKit is smart about re-sending. On the second build only changed
files travel (`transferring context: 231B`), but the first build of every
fresh CI machine pays for the full bag, so a fat context still hurts.

### 5. --no-cache: when you want a clean build

`docker build --no-cache -t shop:1.6 .` ignores stored layers and runs every
line again. In the lab output the install ran again (`installing
flask-lite==2.1` reappears). Use it when:

1. A `RUN` line fetches "the latest" of something and you want the new
   version (the text did not change, so the cache would keep the old one).
2. You suspect a broken or poisoned cached layer.
3. A nightly CI build should prove the Dockerfile still works from zero.

To refresh the base image too, add `--pull`. A cheaper trick to rebuild from
one line down is to change that line (for example a `ARG CACHE_BUST=2`).

### 6. Combining RUN lines

Each `RUN` makes one layer, and a layer can only **add** to the layers below.
Deleting a file in a later `RUN` hides it but does not shrink the image. Anu's
`notes` Dockerfile shows it:

```dockerfile
FROM alpine:3.20
RUN head -c 40000000 /dev/urandom > /tmp/notes-src.tar   # "download" 40 MB
RUN mkdir -p /opt/notes && head -c 1000 /tmp/notes-src.tar > /opt/notes/notes.bin
RUN rm /tmp/notes-src.tar                                 # "clean up"
```

```
$ docker history notes:1.0
CREATED BY                                      SIZE
RUN /bin/sh -c rm /tmp/notes-src.tar            8.19kB
RUN /bin/sh -c mkdir -p /opt/notes && head -…   16.4kB
RUN /bin/sh -c head -c 40000000 /dev/urandom…   40MB    <- still shipped
```

Doing download, use and clean-up in **one** `RUN` joined with `&&` means the
40 MB file never lands in any layer:

```
$ docker image inspect -f '{{.Size}} {{len .RootFS.Layers}}' notes:1.0 notes:1.1
43647562 4
3634241 2
```

The same reason gives the classic `RUN apt-get update && apt-get install -y
curl && rm -rf /var/lib/apt/lists/*` on one line: splitting `update` and
`install` would also let a stale CACHED `update` layer serve an old package
list. Do not glue unrelated steps together, though: a line that changes often
should stay separate so it does not drag the slow parts into its cache misses.

## Do it
Open the lab: you will watch a miss chain reinstall dependencies, reorder
Ravi's Dockerfile so a code change keeps the deps layer CACHED (proved by a
saved build log), add a `.dockerignore` that keeps a 60 MB junk folder and a
`.env` secret out of the image, force a clean `--no-cache` build, and shrink
Anu's image by combining RUN lines.

## Check yourself
Take the quiz: what goes into a cache key, why one change rebuilds every line
after it, the right order of lines, what `.dockerignore` protects you from, and
why deleting a file in a later `RUN` does not make the image smaller.

## Interview angle
Classic questions: "my build reinstalls all packages on every commit, why?"
(manifest not copied first), "how do you make Docker builds faster in CI?"
(order lines, `.dockerignore`, cache import/export, multi-stage), and "a secret
was deleted in a later layer, is it safe?" (no). Say "cache key = instruction
text + file checksums + parent layer" and "a miss invalidates everything after
it", and you have answered most of them.
