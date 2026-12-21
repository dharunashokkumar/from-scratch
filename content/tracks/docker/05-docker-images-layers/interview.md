### Q: What is a Docker image layer, and how does a container use layers?
**Mode:** no-ai

An image is an ordered list of read-only **layers** plus a JSON **config**.
Each layer is a tar of file changes produced by one Dockerfile instruction that
touches files (`RUN`, `COPY`, `ADD`, plus the base image's layers); `ENV`,
`CMD`, `EXPOSE` only change config. Layers are content-addressed (sha256), so
identical layers are stored and pulled once and shared between images.

When a container starts, the storage driver (overlayfs) mounts the image layers
as read-only `lowerdir`s, adds a small init layer (`/etc/hosts`, `/etc/hostname`,
`/etc/resolv.conf`) and one empty writable `upperdir`. Reads fall through to the
topmost layer that has the file. Writes use **copy-on-write**: the file is
copied up into the upper dir and edited there. Deletes create a **whiteout**.
Removing the container deletes the upper dir; the image never changes.

**Follow-ups:**
- How do you see what a container changed? (`docker diff`: A, C, D.)
- Why should a database not write into the container layer? (Copy-up of big files is slow, overlay adds overhead, and the data dies with the container. Use a volume.)
- Where are layers stored? (Under /var/lib/docker: with the containerd image store, in containerd's snapshotter directory; with classic storage, /var/lib/docker/overlay2.)

### Q: My Dockerfile deletes a big file, but the image did not shrink. Why?
**Mode:** no-ai

Because each layer is immutable. The layer created by the line that added the
file still contains it; the later `rm` only adds a whiteout in a new layer.
`docker history` shows the big layer. Fixes:
1. Do the download, use and cleanup in **one** `RUN` (`&& rm ...`), so the file
   never lands in a committed layer.
2. Use a multi-stage build and copy only the result into a clean final stage
   (lesson 09).
3. Use `.dockerignore` so big files never enter the build context.

Same logic for secrets: a token copied in one layer and deleted in the next is
still extractable with `docker save` and tar.

**Follow-ups:**
- How do you find which layer is big? (`docker history --no-trunc image`, or a tool like dive.)

### Q: Tag vs image ID vs digest: what is the difference?
**Mode:** no-ai

- **Tag** (`shop:1.0`): a human-friendly, **movable** pointer. Pushing a new
  image with the same tag moves it. `latest` is just a default tag name.
- **Image ID**: a sha256 of the image content on this host; same content, same
  ID. With the classic store it is the config hash; with the containerd image
  store `docker images` shows the manifest/index digest.
- **Digest** (`shop@sha256:...`): the content hash of the image manifest in the
  registry. Immutable: it always means the same bytes.

In production I deploy by digest (or tag plus digest), so a re-pushed tag cannot
change what runs, and rollbacks are exact.

**Follow-ups:**
- How do you find an image's digest? (`docker images --digests`, `docker image inspect -f '{{.RepoDigests}}'`, or the push output.)
- Why is `FROM python:latest` bad? (Builds are not repeatable; a new major version can break you silently.)

### Q: Why not use docker commit to make images?
**Mode:** no-ai

It snapshots a container's writable layer into a new layer. Problems: nothing
records how the state was produced, so nobody can reproduce, review or rebuild
it (e.g. on a patched base image); it captures junk (caches, temp files, shell
history, maybe secrets); and it copies the container's runtime settings, for
example the command, so an image committed from `sleep 3600` gets
`Cmd [sleep 3600]`. Use a Dockerfile in git. `commit` is fine to freeze
evidence while debugging.

**Follow-ups:**
- What is the reproducible alternative for "I tweaked things by hand until it worked"? (Write those steps as RUN lines in a Dockerfile and rebuild.)

### Q: An AI assistant proposed this Dockerfile to "keep the image small and safe". Review it.
**Mode:** ai-pair

```dockerfile
FROM alpine:latest
COPY id_rsa /root/.ssh/id_rsa
RUN wget -O /tmp/tool.tar.gz https://example.com/tool.tar.gz
RUN tar -xzf /tmp/tool.tar.gz -C /opt
RUN rm /tmp/tool.tar.gz /root/.ssh/id_rsa
CMD ["/opt/tool/run"]
```

The AI claims: "The last RUN deletes the archive and the SSH key, so the final
image is small and contains no secrets."

What is wrong:
1. The claim is false. The key is in the `COPY` layer and the archive in the
   first `RUN wget` layer; the `rm` only adds whiteouts. Anyone with the image
   can extract the private key from that layer (`docker save` + tar).
2. Three separate `RUN` lines means three layers; the archive is shipped
   whole.
3. `alpine:latest` is unpinned; builds are not repeatable.
4. A private SSH key should never be in the build context or image at all.

Fix:
```dockerfile
FROM alpine:3.20
RUN wget -O /tmp/tool.tar.gz https://example.com/tool.tar.gz \
 && tar -xzf /tmp/tool.tar.gz -C /opt \
 && rm /tmp/tool.tar.gz
CMD ["/opt/tool/run"]
```
If the download needs credentials, use a BuildKit secret mount
(`RUN --mount=type=secret,id=token ...` with `docker build --secret`) so the
secret is never written to a layer. Also rotate the leaked key: an image that
was ever pushed with it must be treated as public.

How I would verify: `docker history --no-trunc` (no COPY of a key, one RUN
layer), `docker save image | tar -t` and list each layer's files to confirm no
`id_rsa` and no `tool.tar.gz`, and compare image sizes before and after.

**Follow-ups:**
- Would `docker build --squash` have fixed it? (It merges the new layers so deleted files disappear from the final image, but it only works with the legacy builder in experimental mode, not with BuildKit, it breaks layer sharing, and the key still sat in the build context. Secret mounts are the right fix.)
