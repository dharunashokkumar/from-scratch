### Q: How do you harden a Docker image and container? Give me your checklist.
**Mode:** no-ai

Build time:
1. **Minimal, pinned base**: alpine, distroless or scratch, with a version tag
   (and digest in production). Fewer packages, fewer CVEs, no shell to abuse.
2. **Multi-stage build**: compilers and build tools stay in the build stage;
   only the artifact is copied into the final image.
3. **Non-root numeric USER** (`USER 10001`), files the app does not need to
   change owned by root.
4. **No secrets in layers**: nothing in ENV, ARG, COPY or the context;
   `.dockerignore` for `.env`, `.git`, keys. Build-time secrets only through
   `RUN --mount=type=secret`.
5. **Scan** in CI (Trivy / Docker Scout), fail on fixable CRITICALs, rescan
   regularly.

Run time:
6. `--read-only` plus `--tmpfs /tmp` or volumes for write paths.
7. `--cap-drop ALL`, add back only what is needed.
8. `--security-opt no-new-privileges`.
9. Never `--privileged`, never mount `/var/run/docker.sock` into an app.
10. Resource limits (lesson 17) and run-time secrets from a secret store.

**Follow-ups:**
- Your app must listen on port 80 as non-root. Options? (Listen on 8080 and publish 80:8080; or `--cap-add NET_BIND_SERVICE`.)
- What does a read-only root filesystem break? (Apps writing temp files, PID files or caches; give them a tmpfs or a volume for exactly those paths.)

### Q: A developer deleted a secret file in a later Dockerfile line. Is the image safe?
**Mode:** no-ai

No. Each instruction creates an immutable layer. The `COPY` layer still
contains the file; the `RUN rm` layer only adds a whiteout entry
(`.wh.<name>`) that hides it in the merged view. Anyone with the image can run
`docker save image | tar -x`, list each layer blob with `tar -tf`, and extract
the file with `tar -xOf`. ENV and ARG values are even easier: `docker history`
and `docker image inspect` show them.

What to do: treat the secret as leaked and **rotate it**; rebuild without it
(BuildKit `--mount=type=secret` for build needs, run-time injection for app
config); delete the old image from registries; add a check in CI (secret
scanners like gitleaks/trufflehog on the context, or Trivy's secret scanning
on the image).

**Follow-ups:**
- Does `docker build --squash` or a multi-stage build help? (Multi-stage helps if the secret was only in the build stage and never copied to the final stage; but the build stage image/cache may still have it, so secret mounts are the clean answer.)
- Is a build arg safer than ENV? (No. ARG values used in RUN lines appear in the image history.)

### Q: Explain Linux capabilities and why `--cap-drop ALL` matters for containers.
**Mode:** no-ai

Traditionally root (UID 0) could do everything. Linux splits that power into
about 40 **capabilities**: `CAP_CHOWN` (change owners), `CAP_NET_BIND_SERVICE`
(ports below 1024), `CAP_NET_RAW` (raw sockets, ping, packet spoofing),
`CAP_SYS_ADMIN` (mount and much more), and so on. Docker starts containers with
a reduced default set of 14. If the app does not need any, `--cap-drop ALL`
makes even a root process inside close to powerless: `/proc/1/status` shows
`CapEff: 0000000000000000`. Combined with `no-new-privileges` (setuid binaries
cannot raise privileges) and a non-root user, an exploit in the app gains very
little.

**Follow-ups:**
- What does `--privileged` do? (Gives all capabilities, access to all devices and disables most confinement: effectively root on the host.)
- How do you find which capabilities an app needs? (Drop all, run the tests, read the permission errors, add back one at a time.)

### Q: An AI assistant suggested this Dockerfile for a Node API "with security best practices". Review it.
**Mode:** ai-pair

```dockerfile
FROM node:latest
WORKDIR /app
ARG NPM_TOKEN
COPY . .
RUN echo "//registry.npmjs.org/:_authToken=${NPM_TOKEN}" > .npmrc && npm ci && rm .npmrc
ENV JWT_SECRET=change-me
USER node
EXPOSE 3000
CMD npm start
```

Problems:
1. `ARG NPM_TOKEN` used in RUN: the token is visible in `docker history`.
   The `.npmrc` is created and removed in the same RUN, so it is not in a
   layer, but the history line still leaks the value. Use
   `RUN --mount=type=secret,id=npmrc,target=/app/.npmrc npm ci`.
2. `ENV JWT_SECRET=change-me`: a secret in the image config, and a weak
   default that may reach production. Inject it at run time.
3. `COPY . .` with no `.dockerignore`: may copy `.env`, `.git`, local
   `node_modules`. Also kills the layer cache (copy `package*.json` first).
4. `node:latest`: unpinned and large (full Debian). Use `node:22-alpine` or a
   distroless node image, pinned.
5. `USER node` by name: fine on this base, but a numeric UID (`USER 1000`) is
   verifiable by Kubernetes `runAsNonRoot`.
6. Shell-form `CMD npm start`: sh as PID 1 plus npm in between, signals do not
   reach node cleanly. Use `CMD ["node", "server.js"]`.
7. Single stage: dev dependencies and build tools stay in the final image.

How I verify the fixed image: `docker history --no-trunc` shows no token;
`docker image inspect -f '{{json .Config.Env}}'` has no secrets;
`docker save img | grep -a <token>` finds nothing; `docker run ... id -u` is
not 0; `trivy image` shows no fixable CRITICALs; the app starts with
`--read-only --cap-drop ALL`.

**Follow-ups:**
- The AI says "the token is safe because we rm .npmrc". Correct it. (The file is gone from layers because it was removed in the same RUN, but the ARG value is in history; and if it had been a separate RUN, the file would be in a layer too.)
- How do you pass the token in CI? (`docker build --secret id=npmrc,src=$HOME/.npmrc` or `--secret id=npmrc,env=NPM_RC` from the CI secret store.)

### Q: How would you add image scanning to a CI pipeline?
**Mode:** no-ai

1. After `docker build`, run `trivy image --severity HIGH,CRITICAL
   --ignore-unfixed --exit-code 1 app:$SHA` (or `docker scout cves`). A
   non-zero exit fails the job.
2. Cache the vulnerability database between runs so scans are fast.
3. Keep an allow-list file (`.trivyignore`) for accepted findings, each with a
   reason and an expiry date.
4. Scan the base image choice too: `docker scout recommendations` suggests a
   smaller or patched base.
5. Rescan images already deployed on a schedule (new CVEs are published for old
   packages) and rebuild on patched bases automatically (Renovate/Dependabot
   for base image tags).
6. Optionally sign the scanned image (cosign) and only allow signed digests to
   deploy.

**Follow-ups:**
- A CRITICAL finding is in a package your app never uses. What do you do? (Prefer removing the package with a smaller base; otherwise document and accept with an expiry.)
- Why is "Fixed version: (empty)" important? (No upstream fix exists yet; failing the build on it blocks every release, so most teams gate only on fixable findings.)
