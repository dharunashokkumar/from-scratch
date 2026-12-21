---
id: docker-registries
title: Registries, tags and digests - shipping images
track: docker
level: 2
minutes: 40
prerequisites: [docker-images-layers, docker-dockerfile-basics]
skills: [docker-registry, image-naming, image-tags, image-digests, docker-push-pull]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
An image on your laptop helps nobody. The CI server builds Ravi's `shop`
image, and ten production servers must run **exactly that image**. The thing
in the middle is a **registry**: a server that stores images and hands them
out. Docker Hub, GitHub Container Registry (ghcr.io), AWS ECR, Google Artifact
Registry and Harbor are all registries. Every deployment pipeline you will
ever touch does `build -> push -> pull -> run`, and interviews love the
follow-up: "how do you make sure production runs the image you tested?" The
answer is **digests**, and this lesson shows why tags alone are not enough.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A registry is a **library** of boxed lunch
recipes (images). Each **shelf** is one repository (`ravi/shop`). On the
shelf, boxes carry **sticky-note labels** like `1.0` or `latest` (tags). A
sticky note can be peeled off and stuck on a **different** box at any time.
Every box also has a **fingerprint** stamped into it, computed from its exact
contents (the digest, `sha256:cb5a...`). You cannot change a fingerprint
without changing the box. When you ask the librarian for "ravi/shop, the box
labelled 1.0", you get whatever box the sticky note is on **today**. When you
ask for "the box with fingerprint cb5a...", you get **exactly** the box you
tested, forever.

- registry = the library building (`localhost:5000`, `docker.io`, `ghcr.io`)
- namespace = the section of the library, often a person or team (`ravi`, `library`)
- repository = one shelf holding all versions of one image (`ravi/shop`)
- tag = a sticky-note label on a box (`1.0`, `1.1`, `latest`), movable
- digest = the fingerprint stamped from the box's content (`sha256:...`), cannot change
- `docker tag` = write a second label for a box you already have (no copy made)
- `docker push` = carry your box to the library and put it on the shelf (uploads missing layers)
- `docker pull` = borrow a box from the library (downloads missing layers)
- layers = the separate compartments of the box; the library stores each compartment once
- `docker login` = showing your library card before you may borrow or return
- `registry:2` = a small library you can run yourself in one container
- manifest = the packing list inside the box: "config sheet + compartments A, B, C" (JSON naming each layer by its digest)
- index = a list of packing lists, one per kind of machine (amd64, arm64), so each machine takes the right box
- blob = one compartment or the config sheet, stored by its own fingerprint, shared between boxes
- `/v2/_catalog` and `/v2/<repo>/tags/list` = the library's card catalogue you can read with curl

How you can point at an image:

```
reference                                        plain meaning                     safe for prod?
-----------------------------------------------  --------------------------------  ---------------------
nginx                                            docker.io/library/nginx:latest    no: "latest" moves
nginx:1.27-alpine                                that tag, today                   ok-ish: tag can move
localhost:5000/ravi/shop:1.0                     my registry, ravi/shop, tag 1.0   ok-ish: can be re-pushed
localhost:5000/ravi/shop@sha256:cb5ad994...      exact content, by fingerprint     YES: never changes
localhost:5000/ravi/shop:1.0@sha256:cb5ad994...  tag for humans + digest wins      YES (digest is used)
```

🎬 **What Docker and the registry do, step by step.** Ravi has `shop:1.0` on
his machine and a `registry:2` container on port 5000.

```
command                                          state after it
-----------------------------------------------  ----------------------------------------------------
docker run -d --name registry -p 5000:5000       empty library: /v2/_catalog -> {"repositories":[]}
  registry:2
docker tag shop:1.0 localhost:5000/ravi/shop:1.0 one image, two names (no bytes copied)
docker push localhost:5000/ravi/shop:1.0         7 layers "Pushed"; registry stores them once each
                                                 tag 1.0 -> sha256:cb5ad994... (digest printed)
                                                 catalog -> ["ravi/shop"], tags -> ["1.0"]
docker tag shop:1.0 ...ravi/shop:1.1; push       every layer "Layer already exists": nothing uploaded
                                                 tags -> ["1.1","1.0"], both -> sha256:cb5ad994...
docker run ... localhost:5000/ravi/shop@         container runs the exact cb5ad994 image
  sha256:cb5ad994...   (shop-pinned)             curl -> "shop 1.0 OK"
edit app.py, docker build -t ...ravi/shop:1.0    a NEW image with the OLD name
docker push localhost:5000/ravi/shop:1.0         sticky note 1.0 moved: 1.0 -> sha256:7e0ff888...
                                                 the cb5ad994 box is still on the shelf (by digest)
docker run ... localhost:5000/ravi/shop:1.0      gets the NEW box -> "shop 1.0 CHANGED"
  (shop-tag)                                     shop-pinned still answers "shop 1.0 OK"
docker pull ...ravi/shop:9.9                     "not found": no such sticky note, nothing changes

on a fresh server: docker pull                   asks "which box is 1.0?" -> index sha256:7e0ff888...
  localhost:5000/ravi/shop:1.0                   picks the linux/amd64 manifest from the index
                                                 downloads only compartments it does not have yet
                                                 (alpine base already there -> "Already exists")
on the same server: docker pull ...@sha256:      no question about labels: asks for cb5ad994... directly
  cb5ad994...                                    gets the old box, byte for byte
```

What if ten servers run `ravi/shop:1.0` and someone re-pushes `1.0` with a
bug? Every server that restarts or scales up pulls the new box, so half your
fleet runs old code and half runs the bug, under the same name; pinning the
digest would have kept them identical.

## Learn

### 1. What a registry is

A **registry** is an HTTP server that stores image **manifests** (the list of
layers and the config of an image) and **blobs** (the layer tarballs
themselves) and serves them through a standard API (the OCI Distribution API,
paths starting with `/v2/`). The Docker daemon is its client: `docker push`
uploads, `docker pull` downloads.

Common registries:

| Registry | Host name in the image name | Notes |
|---|---|---|
| Docker Hub | `docker.io` (the default, may be omitted) | official images live under `library/` |
| GitHub Container Registry | `ghcr.io` | `ghcr.io/anu/notes:2.3` |
| AWS ECR | `123456789012.dkr.ecr.ap-south-1.amazonaws.com` | login via `aws ecr get-login-password` |
| Your own | `localhost:5000`, `registry.company.in` | `registry:2`, Harbor, Nexus, Artifactory |

### 2. How an image name is built

`localhost:5000/ravi/shop:1.0` reads as **registry / namespace / repository : tag**.

1. **Registry**: the part before the first `/`, if it contains a `.` or a `:`
   or is `localhost`. Otherwise Docker assumes `docker.io`.
2. **Namespace**: the user or team. On Docker Hub, single names like `nginx`
   live in the special namespace `library`.
3. **Repository**: the image's name.
4. **Tag**: after the `:`. If you leave it out, Docker uses `latest`.

So these pairs are the same image reference:

```
nginx                     = docker.io/library/nginx:latest
redis:7-alpine            = docker.io/library/redis:7-alpine
anu/notes:2.3             = docker.io/anu/notes:2.3
localhost:5000/ravi/shop  = localhost:5000/ravi/shop:latest
```

The name tells `docker push` **where** to send the image. That is why you
must `docker tag` an image with the registry's host name before pushing.

### 3. Tags vs digests

A **tag** is a pointer the registry keeps: "`1.0` currently means manifest
X". Anyone with push rights can move it.

A **digest** is the SHA-256 hash of the manifest's bytes, written
`sha256:` + 64 hex characters. Change one byte of one layer, and the layer's
hash changes, so the manifest changes, so the digest changes. A digest can
never point at different content. You can see the digests of images you
pulled:

```
$ docker image inspect -f '{{json .RepoDigests}}' nginx:1.27-alpine
["nginx@sha256:65645c7bb6a0661892a8b03b89d0743208a18dd2f3f17a54ef4b76fb8e2f2a10"]
```

Rule of thumb: **humans read tags, machines deploy digests.** CI builds and
tags `shop:1.4.2`, records the digest the push printed, and the deployment
file says `ravi/shop@sha256:...`.

### 4. Run your own registry

1. Start it:

   ```
   $ docker run -d --name registry -p 5000:5000 registry:2
   $ curl -si localhost:5000/v2/ | head -1
   HTTP/1.1 200 OK
   ```

   `/v2/` answering `200` with body `{}` means "I speak the registry API".
2. It stores everything under `/var/lib/registry` inside the container. Mount a
   volume there (`-v registry-data:/var/lib/registry`) or the images vanish
   with the container.
3. `localhost:5000` is special: Docker allows plain HTTP to it. Any other host
   name must use HTTPS, or be listed under `insecure-registries` in
   `/etc/docker/daemon.json` (fine in a lab, never in production).

### 5. Push: tag first, then upload

```
$ docker tag shop:1.0 localhost:5000/ravi/shop:1.0
$ docker push localhost:5000/ravi/shop:1.0
The push refers to repository [localhost:5000/ravi/shop]
189f4ecc33d3: Pushed
1d83e59ecd21: Pushed
495664b00ea0: Pushed
fc31004c6efa: Pushed
da0a1c98e295: Pushed
c6d93be100dd: Pushed
09147f202fcb: Pushed
1.0: digest: sha256:cb5ad9945fd28b6b65dd39fe7fbaa907289e2cca26f19431957a3127c2a2543d size: 856
```

1. `docker tag` added a second name. `docker images` now lists both names with
   the same IMAGE ID; nothing was copied.
2. Each line is one layer (or config) blob. The last line is the **digest**:
   copy it, it is the image's permanent address.
3. Push the same image under another tag and nothing is uploaded again:

   ```
   $ docker tag shop:1.0 localhost:5000/ravi/shop:1.2
   $ docker push localhost:5000/ravi/shop:1.2
   189f4ecc33d3: Layer already exists
   495664b00ea0: Layer already exists
   ...
   1.2: digest: sha256:cb5ad9945fd28b6b65dd39fe7fbaa907289e2cca26f19431957a3127c2a2543d size: 856
   ```

   Same content, same digest. Layers are stored once per registry, which is
   why a small app on a shared base image pushes in a second.

### 6. Look inside with the registry HTTP API

The API is plain HTTP, so `curl` is enough:

```
$ curl -s localhost:5000/v2/_catalog
{"repositories":["anu/notes","ravi/shop"]}
$ curl -s localhost:5000/v2/ravi/shop/tags/list
{"name":"ravi/shop","tags":["1.1","1.0"]}
```

To get the digest a tag (here `1.1`) points to, ask for the manifest with `HEAD` and read
the `Docker-Content-Digest` header. You must say which manifest formats you
accept, otherwise this registry answers `404` for modern (OCI) images:

```
$ curl -sI -H "Accept: application/vnd.oci.image.index.v1+json" \
       -H "Accept: application/vnd.oci.image.manifest.v1+json" \
       localhost:5000/v2/ravi/shop/manifests/1.1
HTTP/1.1 200 OK
Content-Type: application/vnd.oci.image.index.v1+json
Docker-Content-Digest: sha256:cb5ad9945fd28b6b65dd39fe7fbaa907289e2cca26f19431957a3127c2a2543d
```

The content type says **index**: a small list that points to one manifest per
platform (here `linux/amd64`) plus an attestation entry. Multi-architecture
images (amd64 + arm64) use the same index to let each machine pick its own.

### 7. Pull, and pull by digest

1. By tag: `docker pull localhost:5000/ravi/shop:1.0`.
2. By digest:

   ```
   $ docker pull localhost:5000/ravi/shop@sha256:cb5ad9945fd28b6b65dd39fe7fbaa907289e2cca26f19431957a3127c2a2543d
   localhost:5000/ravi/shop@sha256:cb5ad994...: Pulling from ravi/shop
   Digest: sha256:cb5ad9945fd28b6b65dd39fe7fbaa907289e2cca26f19431957a3127c2a2543d
   Status: Downloaded newer image for localhost:5000/ravi/shop@sha256:cb5ad994...
   ```

3. `docker run` accepts the same form:
   `docker run -d -p 8080:8080 localhost:5000/ravi/shop@sha256:cb5ad994...`.
4. A tag that does not exist:

   ```
   $ docker pull localhost:5000/ravi/shop:9.9
   Error response from daemon: failed to resolve reference "localhost:5000/ravi/shop:9.9": localhost:5000/ravi/shop:9.9: not found
   ```

### 8. Worked example: the moving tag

1. `shop-pinned` runs `ravi/shop@sha256:cb5ad994...` on 8080.
2. Ravi edits `app.py`, rebuilds under the **same** name and pushes:

   ```
   $ docker push localhost:5000/ravi/shop:1.0
   1.0: digest: sha256:7e0ff888373c3de830f0e72acc28ea9291abc237e9abab9563f15e54c36e1a07 size: 855
   ```

3. The tag list still says `["1.0"]`. Nothing warns anyone.
4. A new container from `ravi/shop:1.0` now runs the new code. The pinned
   container and anything else using the old digest is unchanged, because the
   old manifest is still stored and reachable by its digest.

### 9. Why `:latest` is dangerous

1. `latest` is just the default tag name, not "the newest version". It is
   whatever someone last pushed without a tag.
2. Two servers that pulled `latest` a week apart may run different code.
3. `docker run nginx` on a machine that already has an old `nginx:latest`
   does **not** pull a newer one; on a fresh machine it does. Same command,
   different result.
4. Rollback is impossible if you do not know what `latest` was yesterday.

Use specific version tags for humans (`1.4.2`, `1.4.2-gitabc123`), digests
for deployment, and make release tags immutable where the registry supports it
(ECR, Harbor and ghcr all have a "tag immutability" setting).

### 10. Private registries and `docker login`

1. `docker login registry.company.in` asks for a user name and a password or
   **access token** and stores the credential in `~/.docker/config.json`
   (base64, not encrypted) or, better, in a credential helper (the OS
   keychain, `docker-credential-ecr-login`, `pass`).
2. After login, push and pull to that registry are authenticated. Kubernetes
   uses the same credential as an `imagePullSecret`.
3. In CI, log in with a short-lived token from the CI's secret store
   (`echo "$TOKEN" | docker login --password-stdin ...`), never a password
   typed into the pipeline file.
4. `docker logout registry.company.in` removes it.

## Do it
Open the lab: you will run your own `registry:2` on localhost:5000, push Ravi's
image, read the catalog and tag list through the HTTP API, record the digest,
run a container pinned to that digest, and then watch a re-pushed tag silently
change what `:1.0` means while the pinned container stays the same.

## Check yourself
Take the quiz: how an image name splits into registry/namespace/repo/tag,
what a digest is, why `latest` is risky, what `docker tag` copies (nothing),
and which API path lists repositories.

## Interview angle
Expect "what is the difference between a tag and a digest?" and "how do you
make sure production runs exactly the image you tested?" Strong answers: tags
are movable pointers, digests are content hashes; CI pushes once, records the
digest, and every environment deploys that digest; release tags are made
immutable; images are promoted between environments by digest, not rebuilt.
Knowing that pushes only upload missing layers, and how `docker login`
credentials are stored, shows real hands-on experience.
