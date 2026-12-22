---
id: docker-volumes
title: Volumes, bind mounts and tmpfs
track: docker
level: 1
minutes: 40
prerequisites: [docker-first-container, linux-disks-mounts, linux-permissions]
skills: [named-volumes, bind-mounts, tmpfs, mount-flags, volume-backup, volume-permissions]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A container's own files are **thrown away** when the container is removed.
That is a feature for stateless apps, and a disaster for a database: upgrade
Ravi's Redis or Postgres container by "remove and run the new image", and every
order is gone. Volumes are how you keep data alive across container restarts,
upgrades and crashes, how two containers share files, and how you back data up.
Interviewers ask "where does container data live?", "volume or bind mount?",
"why does my container get Permission denied on a mounted folder?" and "how do
you back up a volume?". Getting them wrong in production means lost data.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A container is a **hotel room**. You can write on
the room's notepad (the container's writable layer), but when you check out
(`docker rm`) housekeeping throws the notepad away, and the next guest gets a
fresh room from the same plan (the image). If you want to keep things, you use
one of three kinds of storage:

- **a locker in the hotel's basement** (named volume): the hotel manages it,
  it has a name, it stays after you leave, and any later room can be given the
  key.
- **your own suitcase brought into the room** (bind mount): a folder from the
  host itself, opened inside the room. You see the same files from outside.
- **a whiteboard in the room** (tmpfs): fast, lives in memory, wiped the moment
  the room is closed, never written to disk.

Term to picture:

- writable layer = the room's notepad (thrown away on `docker rm`)
- named volume = a basement locker with a name tag (`shopdata`), managed by Docker
- mount point = the door in the room where the locker appears (`/data`)
- bind mount = your own suitcase (`/lab/notes` on the host -> `/notes` inside)
- tmpfs mount = the whiteboard (RAM only, gone on stop)
- `:ro` / `readonly` = a glass door: you may look at the locker, not change it
- volume driver = who runs the basement (`local` = a folder on this machine)
- throwaway backup container = a porter who opens the locker, packs it into a box (tar), and leaves
- UID = the number on a guest's key card; the locker only checks the number, not the name

The three kinds side by side:

```
kind          -v form                      --mount form                                    lives where                         survives docker rm?
------------  ---------------------------  ----------------------------------------------  ----------------------------------  -------------------
named volume  -v shopdata:/data            --mount type=volume,src=shopdata,dst=/data      /var/lib/docker/volumes/shopdata/   yes
anon volume   -v /data                     --mount type=volume,dst=/data                   same place, random 64-char name     yes (but --rm deletes it)
bind mount    -v /lab/notes:/notes         --mount type=bind,src=/lab/notes,dst=/notes     the host path you named             yes (it is the host's folder)
tmpfs         --tmpfs /scratch             --mount type=tmpfs,dst=/scratch                 RAM                                 no, gone on stop
read-only     -v shopdata:/data:ro         --mount ...,readonly                            same, writes fail: Read-only file system

-v with a missing host path   creates an empty root-owned folder on the host (silent surprise)
--mount with a missing path   fails: "bind source path does not exist"   (safer, explicit)
```

🎬 **What Ravi's cache does, step by step.** `redis:7-alpine` keeps keys in
memory and writes them to `/data/dump.rdb` when told to `SAVE`.

```
command                                          state after it
-----------------------------------------------  ---------------------------------------------------
docker run --name tmp1 busybox sh -c             tmp1's notepad: /orders.txt = "order-1001"
  "echo order-1001 > /orders.txt"
docker rm tmp1                                   notepad thrown away
docker run --rm busybox cat /orders.txt          "can't open '/orders.txt': No such file or directory"

docker volume create shopdata                    locker shopdata (empty), driver local
docker run -d --name cache                       cache running, /data = locker shopdata
  -v shopdata:/data redis:7-alpine
docker exec cache redis-cli set visits 42        memory: visits=42   locker: still empty
docker exec cache redis-cli save                 locker: /data/dump.rdb (104 bytes, owner uid 999 redis)
docker rm -f cache                               container gone; locker shopdata keeps dump.rdb
docker run -d --name cache2                      new container, same locker mounted at /data
  -v shopdata:/data redis:7-alpine               redis loads dump.rdb at start
docker exec cache2 redis-cli get visits          "42"   (survived the container)

docker run --rm -v shopdata:/data:ro             porter container: reads the locker (read-only),
  -v /lab/backup:/backup busybox                 writes /lab/backup/shopdata.tgz (238 bytes)
  tar czf /backup/shopdata.tgz -C /data .        on the host; porter removed (--rm)
tar tzf /lab/backup/shopdata.tgz                 ./  ./dump.rdb
```

What if Ravi had started Redis without `-v shopdata:/data`? Docker would give
`/data` a random anonymous volume, the next container would get a different
empty one, and `get visits` on the new container would print nothing: the 42
is stranded in an orphan volume nobody mounts.

## Learn

### 1. Where a container's files live

From lesson 05: a container is the image's read-only layers plus one thin
**writable layer** on top. Everything the app writes outside a mount goes into
that layer.

1. `docker stop` / `docker start`: the writable layer stays. Data survives.
2. `docker rm`: the writable layer is deleted. Data is gone.
3. A new container from the same image starts with a fresh, empty writable
   layer. It never sees what another container wrote.

Real output:

```
$ docker run --name tmp1 busybox:1.36 sh -c 'echo order-1001 > /orders.txt; cat /orders.txt'
order-1001
$ docker rm tmp1
$ docker run --rm busybox:1.36 cat /orders.txt
cat: can't open '/orders.txt': No such file or directory
```

So: anything you want to keep (database files, uploads, certificates) must be
on a **mount**, a place where a storage outside the container is attached
over a directory inside it.

### 2. Named volumes

A named volume is storage that Docker creates and manages, by name:

```
$ docker volume create shopdata
$ docker volume inspect shopdata
"Driver": "local",
"Mountpoint": "/var/lib/docker/volumes/shopdata/_data",
"Name": "shopdata",
```

Walkthrough with Ravi's Redis cache:

1. Start it with the volume on `/data` (where the redis image keeps its
   files): `docker run -d --name cache -v shopdata:/data redis:7-alpine`.
2. Write a key and force it to disk: `redis-cli set visits 42`, then
   `redis-cli save` (Redis writes `dump.rdb` only on SAVE, on its timer, or
   on a clean shutdown; `docker rm -f` is a SIGKILL, so no shutdown save).
3. Look: `docker exec cache ls -l /data` shows
   `-rw------- 1 redis redis 104 ... dump.rdb`.
4. Remove the container: `docker rm -f cache`. `docker volume ls` still lists
   `local shopdata`.
5. Start a new container on the same volume and ask:
   `docker exec cache2 redis-cli get visits` prints `42`.

`docker inspect -f '{{json .Mounts}}' cache2` shows the attachment:

```
[{"Type":"volume","Name":"shopdata","Source":"/var/lib/docker/volumes/shopdata/_data",
  "Destination":"/data","Driver":"local","Mode":"z","RW":true,"Propagation":""}]
```

Useful facts:

- `docker run -v newname:/path` creates the volume if it does not exist.
- An **empty** volume mounted over a folder that has files in the image gets
  a copy of those files first. Mounting `-v nginx-html:/usr/share/nginx/html`
  on `nginx:1.27-alpine` showed `50x.html index.html` inside the new volume.
  A bind mount does not do this: it hides the image's files.
- Volumes are deleted only on purpose: `docker volume rm shopdata` (refused
  with "volume is in use" while any container, even a stopped one, uses it),
  or `docker volume prune` (unused anonymous volumes only; `-a` takes unused
  named ones too). `docker run --rm` deletes **anonymous** volumes of
  that container, never named ones.

### 3. Bind mounts

A bind mount opens a host folder inside the container. Both sides see the same
files, live:

```
$ docker run --rm -v /lab/notes:/notes busybox:1.36 sh -c 'echo from-container > /notes/2.txt'
$ ls -ln /lab/notes
-rw-r--r-- 1 0 0  11 Dec 21 14:48 1.txt
-rw-r--r-- 1 0 0  15 Dec 21 14:48 2.txt
```

Use bind mounts for: source code during development (edit on the host, the
container sees it), config files (`-v /etc/shop/app.conf:/app/app.conf:ro`),
and sockets. Use named volumes for data that the app owns (databases), because
they do not depend on a host path existing and Docker can manage them.

Two traps:

1. With `-v`, a host path that does not exist is **created as an empty folder
   owned by root**. A typo becomes an empty data directory and the app starts
   "fresh". With `--mount` it fails loudly:
   `invalid mount config for type "bind": bind source path does not exist: /lab/nope2`.
2. A bind mount over a non-empty image folder hides what the image had there.

### 4. -v or --mount?

Both create the same mounts. `-v src:dst:options` is short; `--mount
type=...,src=...,dst=...,readonly` is longer but explicit, refuses missing bind
paths, and is the only way to pass some options. Compose files and docs use
both; read both, write `--mount` in scripts.

### 5. Read-only mounts and tmpfs

1. Add `:ro` (or `readonly` with `--mount`) when a container only needs to
   read: config, certificates, a backup job reading data.

   ```
   $ docker run --rm -v shopdata:/data:ro busybox:1.36 touch /data/x
   touch: /data/x: Read-only file system
   ```

   `docker inspect` shows `"RW":false` for that mount.
2. `--tmpfs /scratch` mounts a RAM-backed folder. It is fast, never touches
   the disk (good for secrets and scratch files) and disappears on stop.
   Combine it with `--read-only` (root filesystem read-only) to harden a
   container: the app can write only where you allowed it.

   ```
   $ docker run --rm --tmpfs /scratch:size=16m busybox:1.36 df -h /scratch
   Filesystem    Size   Used Available Use% Mounted on
   tmpfs        16.0M      0     16.0M   0% /scratch
   ```

### 6. Sharing a volume between containers

Two containers can mount the same volume at once. In the lab a `writer`
appends a line every second to `/logs/orders.log` on volume `shared-logs`,
and a `reader` mounts the same volume read-only:

```
$ docker run --rm -v shared-logs:/logs:ro busybox:1.36 tail -2 /logs/orders.log
order 3
order 4
```

This is the sidecar pattern (app writes logs, a shipper reads them). Docker
does no locking for you: two databases writing the same files will corrupt
them. One writer, many readers is the safe shape.

### 7. Backing up and restoring a volume

There is no `docker volume backup`. The standard trick is a **throwaway
container** that mounts the volume and a host folder, and runs `tar`:

```
docker run --rm -v shopdata:/data:ro -v /lab/backup:/backup busybox:1.36 \
    tar czf /backup/shopdata.tgz -C /data .
```

Restore into a fresh volume the same way, the other direction:

```
docker volume create shopdata-restore
docker run --rm -v shopdata-restore:/data -v /lab/backup:/backup busybox:1.36 \
    tar xzf /backup/shopdata.tgz -C /data
```

A Redis on `shopdata-restore` answered `42` for `get visits`. For a live
database prefer its own tool (`pg_dump`, `redis-cli save` first) so you do not
copy half-written files.

### 8. File ownership: numbers, not names

The kernel stores only numeric user IDs (UIDs). The container's root is UID 0,
the same UID 0 as on the host (unless user namespaces are configured), and
names come from each side's own `/etc/passwd`:

1. Files written by a root container into a bind mount are owned by `0 0` on
   the host (see `2.txt` above).
2. Redis runs as `redis` (UID 999) inside its image, so `dump.rdb` showed as
   `999` when busybox listed it: busybox has no user 999 in its passwd.
3. A container running `--user 1000:1000` cannot write to a host folder owned
   by root with mode 755:

   ```
   $ docker run --rm --user 1000:1000 -v /lab/notes2:/notes busybox:1.36 sh -c 'echo x > /notes/3.txt'
   sh: can't create /notes/3.txt: Permission denied
   ```

   Fix by giving the folder to that number on the host
   (`chown 1000:1000 /lab/notes2`), not with `chmod 777`.

## Do it
Open the lab: you will keep Redis data alive across a container replacement
with a named volume, write into a bind mount and see host ownership by UID,
share a volume between a writer and a read-only reader, back the volume up to
a tar file with a throwaway container and restore it, and run a read-only
container that can write only to a tmpfs.

## Check yourself
Take the quiz: what survives `docker rm`, named volume vs bind mount vs tmpfs,
`-v` vs `--mount` with a missing path, read-only mounts, how to back up a
volume, and why a mounted folder gives "Permission denied".

## Interview angle
Expect "how do you persist data for a database container?", "volume vs bind
mount?", "how do you back up a Docker volume?" and a debugging question about
permissions on a mounted folder. Strong answers: data on a named volume at the
image's data path, bind mounts for config and dev code, `:ro` where possible,
tmpfs for scratch and secrets, backups with the database's own dump tool or a
throwaway tar container, and "ownership is by UID, so match the container's
UID on the host folder".
