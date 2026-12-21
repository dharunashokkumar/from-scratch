### Q: Why do teams use containers? What problem do they solve?
**Mode:** no-ai

The problem is **environment drift**. An app depends on a runtime version,
libraries, system packages, config files and environment variables. Each
machine (laptop, CI runner, staging, prod) ends up with slightly different
versions, so the app behaves differently: "works on my machine".

A container image packs the app **with its whole userland**: the exact Python
or Go runtime, the libraries, the files. The image is immutable and has a name
and version (`shop:1.0`). You build it once and run the same image everywhere,
so what you tested is exactly what runs in prod. Side benefits:
1. Two apps with conflicting dependencies run side by side on one host.
2. Containers start in well under a second and are megabytes, not gigabytes,
   so you can pack many on one server and scale quickly.
3. Rollback is "run the previous tag".

Limits I would mention: containers share the host kernel (Linux images need a
Linux kernel), images are built for one CPU architecture unless multi-arch, and
data inside a container is lost when it is removed unless it is in a volume.

**Follow-ups:**
- Is a container a lightweight VM? (No: it is a normal process isolated by namespaces and limited by cgroups, sharing the host kernel. Lesson 02 and 04.)
- How do you run a Linux container on a Mac? (Docker Desktop runs a small Linux VM and the containers run inside it.)
- What does "immutable image" buy you in a deploy? (Repeatable deploys and easy rollback: the artifact never changes after the build.)

### Q: What is the difference between an image and a container?
**Mode:** no-ai

An **image** is a read-only template on disk: a stack of filesystem layers plus
config (default command, environment, exposed ports). A **container** is an
instance created from an image: the image's layers plus a thin writable layer,
and one or more running processes with their own isolated view of the system.

Analogy: image = class, container = object. One image can back many containers;
`docker run` twice gives two independent containers. Stopping a container keeps
its writable layer (`docker ps -a` still lists it); `docker rm` deletes it. The
image is untouched either way.

**Follow-ups:**
- If you change a file inside a running container, does the image change? (No, only that container's writable layer. Lesson 05.)
- How do you list stopped containers? (`docker ps -a`.)

### Q: Describe what happens when you type `docker run nginx`.
**Mode:** no-ai

1. The `docker` CLI turns the command into a REST API call and sends it to the
   daemon over `/var/run/docker.sock` (or a remote `DOCKER_HOST`).
2. `dockerd` looks for `nginx:latest` locally. If missing, it pulls it from the
   registry (Docker Hub by default), layer by layer.
3. It creates the container: a writable layer on top of the image, a network
   interface on the default bridge, a name and an ID.
4. It hands the container to containerd, which uses runc to ask the kernel for
   new namespaces and cgroups and start the image's command (here nginx).
5. Since there is no `-d`, the client stays attached and streams the output.

**Follow-ups:**
- Why is `nginx` without a tag risky? (It means `nginx:latest`, which changes over time. Pin `nginx:1.27-alpine`.)
- What changes with `-d`? (The client prints the container ID and returns; the container keeps running in the background.)

### Q: Why is access to /var/run/docker.sock considered root access?
**Mode:** no-ai

The daemon runs as root and does whatever the socket's client asks. A user who
can write to the socket can run `docker run -v /:/host alpine chroot /host`
and get a root shell on the host filesystem. So adding someone to the `docker`
group is effectively giving them root, and mounting the socket into a container
gives that container control of the host.

**Follow-ups:**
- How can you reduce that risk? (Rootless Docker, or Podman; never mount the socket into untrusted containers; restrict the docker group.)

### Q: An AI assistant explains Docker to a new teammate. Review its answer.
**Mode:** ai-pair

The AI wrote:
> "A container is a lightweight virtual machine with its own small kernel.
> `docker ps` lists all your containers. When you run `docker run alpine`, the
> docker command downloads the image and starts it. Images and containers are
> the same thing; a container is just an image you have started."

What is wrong:
1. "Own small kernel": wrong. Containers share the host kernel. They are
   processes isolated with namespaces and limited with cgroups. Proof:
   `uname -r` inside a container equals `uname -r` on the host.
2. "`docker ps` lists all": it lists only **running** containers. `docker ps -a`
   lists all.
3. "The docker command downloads and starts it": the CLI is only a client; the
   **daemon** pulls and starts. This matters when debugging ("Cannot connect to
   the Docker daemon" means the client is fine and the daemon is not).
4. "Images and containers are the same": an image is the read-only template, a
   container is an instance with its own writable layer and process. Removing a
   container does not remove the image.

Corrected version: "A container is a normal Linux process that Docker isolates
(its own files, process list, network) and limits, sharing the host kernel. It
is started from an image, a read-only package of the app and its dependencies.
The docker CLI asks the dockerd daemon to pull images and run containers.
`docker ps` shows running ones, `docker ps -a` all."

How I would verify: `docker run --rm alpine:3.20 uname -r` vs `uname -r`;
`docker run alpine:3.20 true` then `docker ps` (empty) vs `docker ps -a`
(Exited (0)); stop the daemon or point `DOCKER_HOST` at a bad socket and watch
the client fail on its own.

**Follow-ups:**
- The AI then says "use Docker so the app is fully isolated from the host, like a VM". What do you add? (Weaker isolation than a VM: shared kernel, root in the container is root on the host unless user namespaces are used.)
