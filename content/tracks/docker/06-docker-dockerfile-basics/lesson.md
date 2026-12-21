---
id: docker-dockerfile-basics
title: Writing your first Dockerfile
track: docker
level: 1
minutes: 35
prerequisites: [docker-images-layers]
skills: [dockerfile, docker-build, dockerfile-instructions, image-config]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Until now you ran images that someone else built. A real job is the other way
round: you get an app (Ravi's `shop` web server, a Go API, a worker) and you
must package it so it runs the same on your laptop, in CI and on the server.
The file that describes that package is the **Dockerfile**. Every backend and
DevOps interview that touches containers asks you to write one or to spot what
is wrong in one.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A Dockerfile is a **recipe card** for a packed
lunch box. The cook (`docker build`) follows the card from top to bottom, one
line at a time. Each line adds one more thing to the box, and the cook takes a
**photo of the box after every line** (a layer). When the card is finished, the
last photo plus a sticky note on the lid ("how to eat this") is the
**image**. Anyone can now make identical lunch boxes from it (containers).

- Dockerfile = the recipe card (plain text, read top to bottom)
- `docker build` = the cook who follows the card
- build context = the shopping bag of ingredients you hand the cook (the folder you build from)
- FROM = the empty box you start with (a base image someone else already packed)
- WORKDIR = "work on this shelf of the box from now on" (a directory, created if missing)
- COPY = put an ingredient from your bag into the box (a file from the context)
- RUN = do some cooking inside the box now, at build time (run a command, keep the result)
- ENV = a label stuck on the box that everyone who opens it can read (environment variable)
- EXPOSE = a note "the food comes out of door 8080" (documentation only, opens nothing)
- CMD = the sticky note on the lid: what to do when someone opens the box (default start command)
- layer = one photo: only the change that line made
- image = the finished box + lid note, ready to copy
- container = one person actually eating from a copy of the box

The instructions you will use most:

```
FROM python:3.12-alpine   start from this base image            (must be first)
WORKDIR /app              cd into /app, create it if missing    (affects later lines)
COPY app.py .             file from build context -> image      (new layer)
RUN pip install x         run a command NOW, while building     (new layer, result kept)
ENV PORT=8080             set a variable for build AND runtime  (no files, metadata)
EXPOSE 8080               document the port                     (does NOT publish it)
USER app                  run later lines and the app as "app"  (default is root)
CMD ["python","app.py"]   default command when a container starts (runs at RUN TIME)

RUN  = happens once, at build time, result saved in the image
CMD  = happens every time a container starts, nothing saved in the image
```

🎬 **What `docker build -t shop:1.0 .` does, step by step.** Folder `/lab/shop`
holds `app.py` (Ravi's web server) and this Dockerfile:
`FROM python:3.12-alpine` / `WORKDIR /app` / `COPY app.py .` /
`ENV PORT=8080 APP_VERSION=1.0` / `EXPOSE 8080` / `CMD ["python", "app.py"]`.

```
event                                    state after it
---------------------------------------  ------------------------------------------------
docker build -t shop:1.0 .               client packs the context "." (app.py, Dockerfile)
                                         and sends it to the daemon (dockerd)
line 1  FROM python:3.12-alpine          box = python image layers (Alpine + Python 3.12)
                                         files: /usr/local/bin/python ... no /app yet
line 2  WORKDIR /app                     new layer: empty folder /app; current dir = /app
line 3  COPY app.py .                    new layer: /app/app.py (12 KB) copied from context
line 4  ENV PORT=8080 APP_VERSION=1.0    no files; image config Env += PORT, APP_VERSION
line 5  EXPOSE 8080                      no files; image config ExposedPorts = 8080/tcp
line 6  CMD ["python", "app.py"]         no files; image config Cmd = [python app.py]
end of card                              image shop:1.0 = base layers + 2 new layers + config
                                         (nothing has RUN the app yet; no container exists)

docker run -d -p 8080:8080 shop:1.0      container created from the image; Cmd runs:
                                         cd /app; python app.py; reads PORT=8080
                                         log: "shop 1.0 listening on :8080"
curl localhost:8080                      "shop 1.0 OK"
docker run --rm -e APP_VERSION=2.0 ...   same image, Env overridden for this container only
                                         reply would be "shop 2.0 OK"; the image still says 1.0

edit app.py, docker build again          lines 1-2 unchanged -> CACHED (photos reused)
                                         line 3: app.py changed -> rebuilt, and every line
                                         after it is rebuilt too
```

What if you write `RUN python app.py` instead of `CMD ["python", "app.py"]`?
The server starts during the build, never finishes, and `docker build` hangs
forever, because RUN means "do it now, while cooking", not "do it when the box
is opened".

## Learn

### 1. What a Dockerfile is

A Dockerfile is a plain text file, usually named exactly `Dockerfile`, that
lists **instructions** from top to bottom. Each instruction is a keyword in
capitals followed by its arguments:

```dockerfile
FROM python:3.12-alpine
WORKDIR /app
COPY app.py .
ENV PORT=8080 APP_VERSION=1.0
EXPOSE 8080
CMD ["python", "app.py"]
```

`docker build` reads it and produces an **image**. Instructions that change
files (`RUN`, `COPY`, `ADD`, `WORKDIR` when it creates a folder) add a
**layer**. Instructions that only describe the image (`ENV`, `EXPOSE`, `CMD`,
`USER`, `LABEL`) change the image's **config** and add no files.

### 2. The build context: what the daemon can see

When you run `docker build -t shop:1.0 .`, the final `.` is the **build
context**: the folder whose files are sent to the Docker daemon. `COPY` can
only copy files that are inside the context.

1. `COPY app.py .` works because `/lab/shop/app.py` is inside `/lab/shop`.
2. `COPY ../secrets.env .` fails with "not found": the file is outside the
   context, and the daemon never received it.
3. Everything in the context is sent, so a 2 GB `node_modules` or `.git`
   folder makes every build slow. A `.dockerignore` file (next lesson) leaves
   such folders out.

The `-t shop:1.0` part is the **tag**: name `shop`, version `1.0`. Without
`-t` the image has only an ID like `8fd7f150989b`.

### 3. The instructions, one by one

1. **FROM image** - the starting point. Always the first instruction (only
   `ARG` may come before it). Pick a small, official base: `python:3.12-alpine`,
   `golang:1.23-alpine`, `nginx:1.27-alpine`. Always pin a version; `latest`
   changes under you.
2. **WORKDIR /app** - sets the current directory for every later `RUN`, `COPY`,
   `CMD` and for the running container. Creates the folder if it is missing.
   Use it instead of `RUN cd /app` (a `cd` inside `RUN` is forgotten when that
   line ends, because every `RUN` starts a fresh shell).
3. **COPY src dest** - copies files from the context into the image. A
   destination ending in `/` or `.` is a directory. `COPY . .` copies the whole
   context into the WORKDIR. `COPY --chown=app:app` sets the owner.
4. **RUN command** - runs a command inside the image being built and saves the
   changed files as a new layer. Used to install packages, compile code,
   create users. Chain related commands with `&&` so they share one layer:
   `RUN adduser -D app && mkdir /data && chown app /data`.
5. **ENV KEY=value** - sets an environment variable that later build lines
   **and** the running container see. `docker run -e KEY=other` overrides it
   for one container.
6. **ARG NAME=default** - a variable that exists **only during the build**
   (`docker build --build-arg NAME=x`). It is gone in the running container.
7. **EXPOSE 8080** - documentation: "this app listens on 8080". It does not
   open or publish anything. Publishing is `docker run -p 8080:8080`.
8. **USER app** - later `RUN` lines and the container run as user `app`
   instead of root. The user must exist (create it with a `RUN` first).
9. **CMD ["python", "app.py"]** - the default command for containers. Only
   the last `CMD` counts. Anything you type after the image name in
   `docker run shop:1.0 sh` replaces it.
10. **ENTRYPOINT** - a fixed command that `CMD` becomes the arguments of. Lesson
   08 covers it and why the JSON form matters.

### 4. Worked example: package Ravi's shop server

Ravi's `app.py` is a tiny web server from the Python standard library. It
reads `PORT` and `APP_VERSION` from the environment and answers
`shop <version> OK`.

1. Make a folder and put `app.py` in it: `mkdir -p /lab/shop && cd /lab/shop`.
2. Write the Dockerfile shown in section 1 next to it.
3. Build and tag it:

   ```
   $ docker build -t shop:1.0 .
   #5 [1/3] FROM docker.io/library/python:3.12-alpine@sha256:3ed2b2d6...
   #6 [2/3] WORKDIR /app
   #7 [3/3] COPY app.py .
   #8 naming to docker.io/library/shop:1.0 done
   ```

   `[1/3]`...`[3/3]` are the three lines that touch files. ENV, EXPOSE and CMD
   are applied as config, without a numbered step.
4. Look at the result:

   ```
   $ docker images shop
   IMAGE      ID             DISK USAGE   CONTENT SIZE
   shop:1.0   8fd7f150989b       74.3MB         18.1MB
   ```

5. Run it and publish the port:

   ```
   $ docker run -d --name shop -p 8080:8080 shop:1.0
   $ curl localhost:8080
   shop 1.0 OK
   $ docker logs shop
   shop 1.0 listening on :8080
   ```

6. See the layers each line made:

   ```
   $ docker history shop:1.0
   CREATED BY                         SIZE
   CMD ["python" "app.py"]            0B
   EXPOSE [8080/tcp]                  0B
   ENV PORT=8080 APP_VERSION=1.0      0B
   COPY app.py . # buildkit           12.3kB
   WORKDIR /app                       8.19kB
   CMD ["python3"]                    0B      <- from the python base image
   ```

7. Read the config that CMD, WORKDIR, ENV and EXPOSE wrote:

   ```
   $ docker image inspect -f '{{.Config.Cmd}} {{.Config.WorkingDir}} {{.Config.ExposedPorts}}' shop:1.0
   [python app.py] /app map[8080/tcp:{}]
   ```

### 5. Build time vs run time

This is the single most important idea in the lesson:

| Happens at BUILD time (once) | Happens at RUN time (every container) |
|---|---|
| `FROM`, `RUN`, `COPY`, `WORKDIR`, `ARG` | the `CMD` / `ENTRYPOINT` process |
| result saved in image layers | result lives only in that container |
| needs the build context | needs `-p`, `-e`, `-v` from `docker run` |

So: install things with `RUN`, start things with `CMD`. Config that differs
between environments (database URL, log level) goes in `ENV` defaults plus
`docker run -e` overrides, never baked into the image per environment.

### 6. Rebuild after a change

Edit `app.py` and run `docker build -t shop:1.1 .` again. The output shows
`CACHED` for `FROM` and `WORKDIR` and a real step for `COPY`, because only the
copied file changed. Docker reuses a layer when the instruction and its inputs
are identical, and rebuilds everything **after** the first changed line. The
next lesson turns this into a habit: put things that change rarely at the top.

### 7. Common first-Dockerfile mistakes

1. `RUN cd /app` then `RUN python app.py`: the `cd` is lost. Use `WORKDIR`.
2. Starting the server with `RUN`: the build hangs. Use `CMD`.
3. `FROM python` without a tag: you get whatever `latest` is today.
4. Expecting `EXPOSE` to make the app reachable: you still need `-p`.
5. Copying secrets (`.env`, keys) into the image: anyone who pulls the image
   can read them, even if a later line deletes the file (lesson 15).
6. App listening on `127.0.0.1` inside the container: nothing outside the
   container can reach it. Servers in containers listen on `0.0.0.0`.

## Do it
Open the lab: you will write a Dockerfile for Ravi's shop server, build and tag
it, run it with the port published, override a setting with `-e`, and prove
that changing one file rebuilds only the layers after it.

## Check yourself
Take the quiz: build time vs run time, what each instruction does, what EXPOSE
really does, and why `cd` in `RUN` is forgotten.

## Interview angle
Expect "write a Dockerfile for this app" on a whiteboard or shared editor, and
"what is the difference between RUN, CMD and ENTRYPOINT?" as a warm-up.
Interviewers listen for: pinned base image, WORKDIR instead of `cd`, the app
listening on `0.0.0.0`, config through environment variables, and knowing that
EXPOSE does not publish a port.
