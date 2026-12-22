---
id: cicd-docker-image-pipeline
title: "A pipeline that builds, checks and pushes an image"
track: cicd
level: 2
minutes: 35
prerequisites: [cicd-versions-releases]
skills: [docker, container-registry, image-scanning, image-tags]
interview_modes: [no-ai]
---

## Why it matters
Most job offers for DevOps name Docker and CI/CD in one sentence. The usual product
of a pipeline today is a **container image**: one package that runs the same way on
your laptop, on the test server and in the cloud. The steps are always the same:
build, test, scan, push. The questions behind them are always the same too: why is
the build slow, who may push, and what exactly runs in production?

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of **ready meals** from a central kitchen.

- image = a sealed, frozen meal with everything inside (app, language, libraries)
- container = one meal that is heated and on the table (a running copy of the image)
- Dockerfile = the recipe
- layer = one tray that is put on the others; a tray that did not change is reused
- registry = the cold store from which all restaurants order
- login = the staff card for the cold store
- scan = the lab that looks for spoiled ingredients
- tag = a paper label, such as 1.5.0; somebody can stick it on another meal
- digest = the number burned into the box, which belongs to this content only

How you can name an image:

```
name                          points to                    can it change?
----------------------------  ---------------------------  -----------------------
tea-app:latest                whatever was pushed last     yes, all the time
tea-app:1.5.0                 the image for this version   it should not, but can
tea-app:7f8984a               the image of one commit      it should not, but can
tea-app@sha256:9c1e...        exactly this content         no
```

🎬 **What the system does, step by step.** Ravi merges a change into `main`.

```
step                    on the runner          in the registry        production
----------------------  ---------------------  ---------------------  ----------
start                   empty                  6b2f801                6b2f801
build                   image 7f8984a          6b2f801                6b2f801
test inside the image   green                  6b2f801                6b2f801
scan                    no serious finding     6b2f801                6b2f801
login and push          image 7f8984a          6b2f801, 7f8984a       6b2f801
deploy by digest        thrown away            6b2f801, 7f8984a       7f8984a
```

If the push came before the test, a broken meal would already lie in the cold store,
and another restaurant could order it.

## Learn

### 1. Image, container and recipe

New to Docker? Two lines are enough for this lesson. An **image** is a package with
your program and everything it needs to run. A **container** is a running copy of an
image, separated from the rest of the machine.

The recipe is a text file with the name `Dockerfile`:

```
$ cat Dockerfile
FROM python:3.14-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
USER 1000
CMD ["python3", "app.py"]
```

Start from a small system with Python 3.14, go to the folder `/app`, copy the package
list, install the packages, copy the rest, run as a normal user, and start the app.
`docker build -t tea-app:test .` makes the image, `docker run tea-app:test` starts it.

`COPY . .` takes the whole folder. The file `.dockerignore` says what must stay out:
`.git`, local settings, and above all files with passwords. Whoever gets the image can
read every file in it.

### 2. Layers make the second build fast

Most lines of the recipe make a **layer**, and Docker keeps it in a cache. On the next
build it goes from top to bottom and asks: is this line, and what it copies, the same
as before? At the first difference it builds this layer and **all layers after it**.

So the order decides about your waiting time. Suppose only `app.py` has changed:

```
good order                    bad order
----------------------------  ----------------------------
COPY requirements.txt  reuse  COPY . .               build
RUN pip install        reuse  RUN pip install        build, 60 s
COPY . .               build
```

The rule: what changes rarely stands at the top, what changes often stands at the
bottom.

A runner of GitHub starts empty, so it has no layers from yesterday. The action
`docker/build-push-action` can keep them in the cache of GitHub with `cache-from:
type=gha` and `cache-to: type=gha,mode=max`. `mode=max` also stores the layers in
between, not only those of the final image.

### 3. Test the image, not only the code

Green unit tests on the runner do not prove that the **image** works. Perhaps a file is
missing in it, or a library. So start the image itself, exactly the one you will push:

```
      - run: docker build -t "$IMAGE:$GITHUB_SHA" .
      - run: docker run --rm "$IMAGE:$GITHUB_SHA" python3 -m unittest
      - name: Does it answer?
        run: |
          docker run -d --name app -p 8080:8080 "$IMAGE:$GITHUB_SHA"
          curl --fail --retry 10 --retry-all-errors --retry-delay 1 \
            http://localhost:8080/health
```

The first check runs the unit tests inside the image. The second starts the app and
asks whether it is alive. `--fail` gives a red exit code for an error page, and
`--retry` gives the app some seconds to start.

`$GITHUB_SHA` is the hash of the commit. As a tag it connects image and code: from any
running image you find the exact commit.

### 4. Scan for known holes

An image contains hundreds of packages that you did not write. A **scanner** compares
their versions with public lists of known security holes. Each entry has a number that
starts with **CVE**, and a level from LOW to CRITICAL.

**Trivy** is a widely used free scanner:

```
trivy image --severity HIGH,CRITICAL --ignore-unfixed --exit-code 1 "$IMAGE:$GITHUB_SHA"
```

`--exit-code 1` makes the step red when something is found. `--ignore-unfixed` hides
findings for which no repaired version exists yet, because you cannot act on them now.

What do you do with a red scan? Usually you take a newer base image or a newer library
and build again. A small base image helps, because what is not inside cannot have a
hole. If a finding does not concern you, write down the exception with a reason and an
end date.

Scan the images in production regularly as well. Nothing changes in the image, but
tomorrow a new hole may be published.

### 5. Login and push, only from main

A **registry** is the store for images: Docker Hub, or the GitHub Container Registry
with the address `ghcr.io`. For that one, the token of the job is enough:

```
    permissions:
      contents: read
      packages: write
    env:
      IMAGE: ghcr.io/ravi/tea-app
```
```
      - name: Login and push
        if: github.event_name == 'push' && github.ref == 'refs/heads/main'
        env:
          TOKEN: ${{ secrets.GITHUB_TOKEN }}
        run: |
          echo "$TOKEN" | docker login ghcr.io -u "$GITHUB_ACTOR" --password-stdin
          docker push "$IMAGE:$GITHUB_SHA"
```

`--password-stdin` reads the password from the pipe, so it does not stand in the
command line. The condition is important: a pull request builds, tests and scans, but
it does not push. The name of an image must be in small letters.

For Docker Hub you make an access token and store it as a secret. Do not use your
password.

### 6. Tags move, digests do not

A **tag** is only a note: "1.5.0 is that image over there". Anybody with the right to
push can change the note. We can play a registry with files. The content is stored
under its hash, and a tag is a small file with this hash:

```
$ store ~/a 1.5.0
$ cat tags/1.5.0
7e2dab5dbb0c
$ cat "$(cat tags/1.5.0)"
tea app, tested
$ store ~/b 1.5.0
$ cat tags/1.5.0
b2121ef655fd
$ cat "$(cat tags/1.5.0)"
tea app, quick change
```

(`store` is a small helper of ours.) The same tag now gives another content. The first
image still exists under its hash. In a real registry this hash is called the
**digest**. It is written after an `@`: `ghcr.io/ravi/tea-app@sha256:...`.

So people use the tag to talk, and the deploy uses the digest. After the push you get
it with `docker inspect --format '{{index .RepoDigests 0}}'` and the image name. Some
registries can also forbid that a tag is changed.

Never deploy `latest`. You cannot say what runs, and a rollback to "latest" makes no
sense.

## Do it
Open the lab. Docker does not run inside it, so small programs play the builder and the
registry. You repair the order of the layers, keep a key out of the image, write a scan
gate and a workflow, and pin a deploy to a digest.

## Check yourself
Take the quiz: layers, the order of the stations, and tag or digest.

## Interview angle
"Describe a pipeline for a container image." Say: build once, test this image, scan it,
push only from main with the commit hash as tag, deploy by digest. Add how you keep it
fast: order of the layers and a cache.
