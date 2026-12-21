### Q: Write a Dockerfile for a small Python web app that reads its port from PORT. Talk through each line.
**Mode:** no-ai

```dockerfile
FROM python:3.12-alpine
WORKDIR /app
COPY app.py .
ENV PORT=8080
EXPOSE 8080
CMD ["python", "app.py"]
```

- `FROM python:3.12-alpine`: an official base with a pinned version, so builds
  are repeatable. Alpine keeps it small.
- `WORKDIR /app`: sets the directory for later lines and the container. Better
  than `RUN cd`, which is forgotten.
- `COPY app.py .`: copies the code from the build context.
- `ENV PORT=8080`: a default the app reads; ops can override it with `-e`.
- `EXPOSE 8080`: documents the port. Publishing is `-p` at run time.
- `CMD [...]` in JSON form: the app runs as PID 1 directly (no `sh -c`), so it
  gets signals like SIGTERM on `docker stop`. As PID 1 it must also handle
  SIGTERM itself (or run with `--init`), because the kernel ignores signals
  with no handler for PID 1 (lesson 08).

The app must listen on `0.0.0.0`, not `127.0.0.1`, or nothing outside the
container reaches it. With dependencies I would copy `requirements.txt` and
`RUN pip install` before copying the code, so the install layer stays cached.
For production I would add a non-root `USER` and a `HEALTHCHECK`.

**Follow-ups:**
- Why copy requirements.txt before the code? (Layer cache: code changes often, dependencies rarely.)
- What happens if you write CMD python app.py (shell form)? (It runs as /bin/sh -c "python app.py". Many shells exec a single simple command directly, so it often works, but add `|| echo crashed` or a second command and the shell stays PID 1, does not pass SIGTERM on, and docker stop waits 10 s then SIGKILLs. Lesson 08 shows both.)
- How would you pass a secret like a DB password? (At run time: env from a secret store, a mounted file, or a BuildKit secret mount for build-time needs. Never COPY it into the image.)

### Q: What is the difference between RUN, CMD and ENTRYPOINT?
**Mode:** no-ai

- `RUN` executes at **build time**. Its file changes become a layer. Used to
  install packages, compile, create users.
- `CMD` is the **default command** when a container starts. It is replaced by
  whatever you type after the image name in `docker run`.
- `ENTRYPOINT` is the **fixed program** the container runs. `CMD` then becomes
  its default arguments. `docker run image x y` replaces CMD with `x y` but keeps
  the ENTRYPOINT (unless `--entrypoint`).

Example: `ENTRYPOINT ["python", "app.py"]` + `CMD ["--port", "8080"]`, and
`docker run shop --port 9000` runs `python app.py --port 9000`.

**Follow-ups:**
- If a Dockerfile has two CMD lines, which one counts? (The last one.)
- Why is the JSON (exec) form preferred? (No shell in between, so signals reach the app and no surprise word splitting.)

### Q: Does EXPOSE open a port? What actually makes a container reachable?
**Mode:** no-ai

No. `EXPOSE` only writes "this image listens on 8080" into the image config.
Three things make a container reachable from the host:
1. The app listens on `0.0.0.0:8080` inside the container.
2. You publish the port: `docker run -p 8080:8080` (host:container), or `-P`
   to publish all EXPOSEd ports on random host ports.
3. Nothing else on the host already uses that host port.

Containers on the same user-defined network reach each other on the container
port without any publishing.

**Follow-ups:**
- What does -p 127.0.0.1:8080:8080 change? (Only the host itself can connect, not other machines.)
- What error do you get if the host port is taken? ("Bind for 0.0.0.0:8080 failed: port is already allocated".)

### Q: An AI assistant gave you this Dockerfile. Review it before you use it.
**Mode:** ai-pair

```dockerfile
FROM python
COPY . .
RUN cd /app
RUN pip install -r requirements.txt
ENV DB_PASSWORD=hunter2
CMD python app.py
```

Problems, most serious first:
1. `ENV DB_PASSWORD=hunter2`: the secret is baked into the image config and
   visible to anyone with `docker image inspect` or `docker history`. Pass it at
   run time from a secret store or a mounted file.
2. `FROM python` with no tag: `latest` changes over time, so builds are not
   repeatable. Pin `python:3.12-slim` or `-alpine`.
3. `COPY . .` with no WORKDIR copies into `/`, and with no `.dockerignore` it
   also copies `.git`, local `.env` files and caches.
4. `RUN cd /app` does nothing for later lines. Use `WORKDIR /app`.
5. `pip install` after copying all code means every code change reinstalls all
   packages. Copy `requirements.txt` first, install, then copy the code.
6. Shell-form `CMD` runs through `/bin/sh -c`; when the shell stays PID 1, `docker stop` waits 10 s and
   SIGKILLs the app. Use `CMD ["python", "app.py"]`.
7. Runs as root. Add a user and `USER app`.

Fixed version:

```dockerfile
FROM python:3.12-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
RUN useradd -r app
USER app
CMD ["python", "app.py"]
```

How I would verify: `docker build`, `docker run -d -p 8080:8080`, curl it,
`docker history` shows no secret, `docker exec ... id` shows the app user, and
`docker stop` returns in under a second.

**Follow-ups:**
- The AI says "delete the secret in a later RUN line". Is that enough? (No, the earlier layer still contains it.)
- How do you give pip a private index token at build time without leaking it? (`RUN --mount=type=secret,id=pip ...` with `docker build --secret`.)
