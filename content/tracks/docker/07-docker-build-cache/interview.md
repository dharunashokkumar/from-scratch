### Q: Our CI build reinstalls every Python package on each commit, even when only code changed. Why, and how do you fix it?
**Mode:** no-ai

The Dockerfile almost certainly copies the whole project before installing:

```dockerfile
COPY . .
RUN pip install -r requirements.txt
```

Docker's cache key for `COPY` includes a checksum of every copied file, so any
code change makes `COPY . .` miss. The `RUN` line has the same text, but its
parent layer is new, so it misses too, and every line after a miss runs again.

Fix: copy only the manifest, install, then copy the code:

```dockerfile
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
```

Now a code change misses only the last `COPY`. In my lab this took a rebuild
from 8.7 s to 2.0 s; with a real dependency tree it is minutes to seconds. In
CI, where each job may start on a fresh machine, I would also reuse the cache
between runs with `docker buildx build --cache-from/--cache-to` (registry or
CI cache backend).

**Follow-ups:**
- What exactly is in a cache key? (Instruction text, checksums of copied files, the parent layer's key; for FROM the image digest.)
- Does touching a file without changing it break the cache? (No, BuildKit hashes content, not mtime.)
- How would you do the same for Go? (`COPY go.mod go.sum ./`, `RUN go mod download`, then `COPY . .`.)

### Q: What is the build context, and what goes wrong without a .dockerignore?
**Mode:** no-ai

The build context is the folder you pass to `docker build` (usually `.`). The
client packs it and sends it to the daemon; `COPY` and `ADD` can only see files
inside it. Without a `.dockerignore`:

1. Slow builds: a `.git` folder, `node_modules` or data dumps travel on every
   fresh build (my lab sent 62.93 MB for an app of a few KB).
2. Secret leaks: `COPY . .` copies `.env`, keys or credentials into a layer
   that everyone with pull access can read.
3. Needless cache misses: editing a log file or README changes the checksum of
   `COPY . .`.

A `.dockerignore` at the context root with `.git`, `.env`, `*.log`, local build
output and dumps fixes all three. I also prefer copying explicit paths over
`COPY . .` for anything sensitive.

**Follow-ups:**
- Is a secret safe if a later RUN deletes it? (No, the earlier layer still contains it; rotate the secret.)
- Where must the .dockerignore file live? (In the root of the build context, or as `<Dockerfile>.dockerignore` next to a custom Dockerfile.)

### Q: Why do people write long RUN lines joined with && instead of one command per line?
**Mode:** no-ai

Each `RUN` creates a layer, and layers only add files. If one line downloads a
40 MB archive and a later line deletes it, the 40 MB stays in the image (I
measured 43.6 MB vs 3.6 MB for the same result). Doing download, use and
clean-up in one `RUN` means the temporary file never lands in a layer.

The classic case is `apt-get update && apt-get install -y pkg && rm -rf
/var/lib/apt/lists/*` on one line. It also avoids a stale cached `update` layer
serving an old package index to a changed `install` line.

But do not merge everything: lines that change often should stay separate and
low in the file so they do not drag slow steps into their cache misses.

**Follow-ups:**
- How do you see which layer is fat? (`docker history <image>` shows size per line.)
- What else avoids shipping build junk? (Multi-stage builds: build in one stage, copy only the result.)

### Q: When would you use --no-cache, and what does it not refresh?
**Mode:** no-ai

`--no-cache` runs every line again. I use it when a `RUN` fetches "latest"
of something (the line text did not change, so the cache would keep the old
result), when I suspect a bad cached layer, and in a scheduled CI build that
proves the Dockerfile still works from zero and picks up security updates.

It does not pull a newer base image by itself: `FROM python:3.12-alpine` uses
whatever is local. Add `--pull` to check the registry for a newer digest.

**Follow-ups:**
- How can you bust the cache from one line down without --no-cache? (Change that line, for example an `ARG CACHE_BUST` used by it.)
- Why not always build with --no-cache in CI? (Slow and wasteful; reproducibility should come from pinned versions, not from refusing the cache.)

### Q: An AI assistant rewrote your Dockerfile "for speed". Review it.
**Mode:** ai-pair

```dockerfile
FROM python:3.12-alpine
WORKDIR /app
COPY . .
RUN pip install -r requirements.txt
RUN rm -rf /root/.cache/pip
RUN rm .env
CMD ["python", "app.py"]
```

The assistant says: "the two rm lines make the image smaller and remove the
secret".

What is wrong:
1. `COPY . .` before the install: every code change reinstalls everything, the
   opposite of "for speed".
2. `RUN rm -rf /root/.cache/pip` in its own line saves nothing: the cache is
   already stored in the install layer. Use `pip install --no-cache-dir` in the
   same line.
3. `RUN rm .env` does not remove the secret: it is still in the `COPY . .`
   layer and anyone can extract it. The secret must never enter the context:
   put `.env` in `.dockerignore` and rotate the leaked password.

Fixed:

```dockerfile
FROM python:3.12-alpine
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
CMD ["python", "app.py"]
```

plus `.dockerignore` with `.env`, `.git`, `__pycache__`, `*.log`.

How I verify: build twice with a one-line code change in between and check
that the `pip install` step says `CACHED`; `docker run --rm img ls -a /app`
shows no `.env`; `docker history img` shows no big leftover layers; compare
`docker image inspect -f '{{.Size}}'` before and after.

**Follow-ups:**
- The secret already shipped in an image that was pushed. What now? (Rotate it immediately, delete the tags, and assume it is public.)
- How would you give pip a private index token during the build? (`RUN --mount=type=secret,id=pip ...` with `docker build --secret`, so it never lands in a layer.)
