### Q: What is the difference between an image tag and an image digest?
**Mode:** no-ai

- A **tag** (`ravi/shop:1.0`) is a human-friendly, **mutable** pointer stored in
  the registry. Anyone with push rights can move it to a different image.
- A **digest** (`ravi/shop@sha256:cb5ad994...`) is the SHA-256 hash of the
  image manifest. The manifest lists the config and layer digests, so any change
  to any byte gives a new digest. It is **immutable** and content-addressed.

Pull or run by digest and you get exactly the bytes you tested, forever. In
practice: tag for humans (`1.4.2`, plus the git SHA), deploy by digest.

**Follow-ups:**
- Can two tags point to the same digest? (Yes, `1.4.2` and `latest` often do. Re-tagging and pushing uploads no layers.)
- Is the image ID the same as the digest? (With the containerd image store in recent Docker the ID is the manifest/index digest; with the old store the ID was the config hash. Use RepoDigests to be sure.)
- What is an image index? (A manifest list: one entry per platform, so amd64 and arm64 machines each pull their own image under one tag.)

### Q: How do you guarantee production runs the exact image that passed CI?
**Mode:** no-ai

1. CI builds **once**, runs tests against that image, and pushes it.
2. CI records the digest that `docker push` printed (or `docker buildx build
   --push --metadata-file`).
3. Deploy manifests (Compose, Helm values, Kubernetes) reference
   `registry/app@sha256:...`, often with the tag kept as a comment for humans.
4. Promote between environments (staging -> prod) by **copying the same
   digest**, not by rebuilding: a rebuild can pull a newer base image and
   produce different bytes.
5. Turn on tag immutability in the registry so a release tag cannot be
   overwritten, and optionally sign images (cosign) and verify signatures at
   deploy time.

**Follow-ups:**
- Why not just rebuild from the same git commit in each environment? (Base images and package mirrors change; the build is not reproducible byte for byte.)
- How do you roll back? (Deploy the previous digest, which is still in the registry.)

### Q: Walk me through what happens on `docker push localhost:5000/ravi/shop:1.0`.
**Mode:** no-ai

1. The CLI asks the daemon to push. The daemon parses the name: registry
   `localhost:5000`, repository `ravi/shop`, tag `1.0`.
2. It checks credentials for that registry (from `docker login`, if needed).
3. For each layer blob (by digest) it asks the registry "do you have this?"
   (HEAD request). Missing blobs are uploaded; existing ones print
   "Layer already exists".
4. It uploads the config blob, then PUTs the manifest (or index) under the tag
   `1.0`.
5. The registry answers with the digest of that manifest, printed as
   `1.0: digest: sha256:... size: 856`.

**Follow-ups:**
- Why is the first push slow and the next ones fast? (Only changed layers are uploaded; base layers are shared.)
- Why does `docker push` to `myregistry:5000` fail with an HTTPS error? (Only localhost may use plain HTTP; others need TLS or an insecure-registries entry.)

### Q: An AI assistant wrote this CI deploy script. Review it.
**Mode:** ai-pair

```bash
docker login -u admin -p S3cretPass registry.company.in
docker build -t registry.company.in/shop:latest .
docker push registry.company.in/shop:latest
ssh prod1 "docker pull registry.company.in/shop:latest && docker run -d -p 80:8080 registry.company.in/shop:latest"
ssh prod2 "docker pull registry.company.in/shop:latest && docker run -d -p 80:8080 registry.company.in/shop:latest"
```

Problems:
1. Password on the command line (`-p S3cretPass`): it lands in shell history,
   process lists and CI logs. Use a short-lived token from the CI secret store
   with `--password-stdin`, and a robot account, not `admin`.
2. Only `:latest`: no version, no way to know what runs where, no rollback
   target. If another pipeline pushes between the two `ssh` lines, prod1 and
   prod2 run different code.
3. Deploys by tag: should capture the digest from the push and run
   `registry.company.in/shop@sha256:...` on every server.
4. `docker run -d` without removing the old container: the second deploy fails
   with "port is already allocated" (or name clash); needs a stop/replace step
   or Compose.
5. No test step between build and push.

Fixed sketch:

```bash
echo "$REGISTRY_TOKEN" | docker login -u ci-bot --password-stdin registry.company.in
TAG=registry.company.in/shop:1.4.2-$GIT_SHA
docker build -t "$TAG" . && ./run-tests.sh "$TAG"
DIGEST=$(docker push "$TAG" | awk '/digest:/ {print $3}')
for h in prod1 prod2; do
  ssh "$h" "docker pull registry.company.in/shop@$DIGEST && docker rm -f shop; docker run -d --name shop -p 80:8080 registry.company.in/shop@$DIGEST"
done
```

How I verify: `docker inspect -f '{{.Config.Image}}' shop` on both servers
shows the same digest; the registry tag list has the versioned tag; the CI log
has no password.

**Follow-ups:**
- Where else could the digest come from? (`docker image inspect -f '{{json .RepoDigests}}'`, the registry API's Docker-Content-Digest header, or buildx metadata.)
- How would you stop someone overwriting 1.4.2? (Tag immutability in the registry, restricted push rights.)

### Q: You need a registry inside an air-gapped network. What do you set up?
**Mode:** no-ai

Run a registry inside the network (`registry:2` for a small setup, Harbor or
Nexus for teams: they add a UI, users, scanning, replication). Put TLS on it
(internal CA, distribute the CA cert to every Docker host under
`/etc/docker/certs.d/<host:port>/ca.crt`), persist `/var/lib/registry` on a
volume, and mirror the base images you need (`docker pull` outside,
`docker save`/`load` or `skopeo copy` across the gap, then push inside).
Optionally configure it as a pull-through cache (`registry-mirrors`) where some
outbound access exists.

**Follow-ups:**
- How do you clean up old images in registry:2? (Delete manifests through the API with deletion enabled, then run garbage-collect; Harbor has retention policies.)
- Why not just use `insecure-registries`? (Plain HTTP lets anyone on the path read or swap images.)
