### Q: How do you persist data for a database running in a container?
**Mode:** no-ai

Put the database's data directory on a **named volume**:

```
docker volume create pgdata
docker run -d --name db -v pgdata:/var/lib/postgresql/data postgres:17
```

The container's own writable layer is deleted with `docker rm`, so anything
not on a mount is lost on upgrade or replacement. A named volume is managed by
Docker (`/var/lib/docker/volumes/pgdata/_data` with the local driver), survives
any number of container replacements, and is removed only with
`docker volume rm` or `prune`.

Details I check: mount it exactly at the path the image uses (its `VOLUME`
line, e.g. `/data` for redis), flush or stop cleanly before replacing (Redis
writes `dump.rdb` on SAVE or clean shutdown; `docker rm -f` is a SIGKILL), and
never run two database containers on the same data volume at once. In a real
setup I also want backups and, for serious databases, a managed service or a
storage class with snapshots.

**Follow-ups:**
- What happens if you forget the -v but the image declares VOLUME /data? (An anonymous volume with a random name is created; the next container gets a new empty one, so data looks lost.)
- How would you upgrade postgres 16 to 17 with a volume? (Not by just switching the image: dump/restore or pg_upgrade; test on a copy of the volume.)

### Q: Named volume, bind mount or tmpfs: when do you use each?
**Mode:** no-ai

| | Named volume | Bind mount | tmpfs |
|---|---|---|---|
| Where | Docker-managed folder | any host path you name | RAM |
| Use for | app-owned data: databases, uploads | dev source code, config files, sockets | scratch files, secrets |
| Survives rm | yes | yes (it is the host's folder) | no, gone on stop |
| Watch out | back it up | host path must exist; hides image files; UID ownership | memory limit |

I prefer named volumes for data because they do not depend on host layout and
an empty one is pre-filled from the image. I add `:ro` to anything the
container only reads. In scripts I write `--mount`, because `-v` silently
creates a missing host folder while `--mount` fails with "bind source path does
not exist".

**Follow-ups:**
- Which is faster on Docker Desktop for Mac? (Named volumes: bind mounts cross the VM file-sharing layer.)
- How do you make the root filesystem read-only but still allow /tmp? (`--read-only --tmpfs /tmp`.)

### Q: How do you back up and restore a Docker volume?
**Mode:** no-ai

There is no built-in backup command. The standard pattern is a throwaway
container that mounts the volume (read-only) and a host folder:

```
docker run --rm -v shopdata:/data:ro -v "$PWD/backup":/backup busybox \
    tar czf /backup/shopdata.tgz -C /data .
```

Restore into a new volume:

```
docker volume create shopdata-restore
docker run --rm -v shopdata-restore:/data -v "$PWD/backup":/backup busybox \
    tar xzf /backup/shopdata.tgz -C /data
```

For a live database a file copy can catch half-written pages, so I use the
database's own tool first (`pg_dump`, `redis-cli save` / BGSAVE) or stop the
container briefly. And a backup is only real once a restore has been tested:
in my lab I started Redis on the restored volume and read the key back.

**Follow-ups:**
- Why mount the volume read-only in the backup container? (The backup job must never change the data it copies.)
- How would you schedule it? (cron or a systemd timer on the host, or a sidecar/job; ship the tar off the machine.)

### Q: A container running as UID 1000 gets "Permission denied" writing to a bind-mounted folder, but `ls` inside the container shows the folder. Why?
**Mode:** no-ai

Permissions are checked on **numeric UIDs/GIDs**, and the container shares the
host kernel. The host folder is owned by root (UID 0) with mode 755, so UID
1000 may read and enter it but not create files. The user names inside and
outside the container do not matter; only the numbers do.

Fix: on the host, `chown 1000:1000 /srv/notes` (or a group with write
permission that the container's user is in), or run the container with the UID
that owns the folder. Not `chmod 777`, which lets every user on the host write
there.

Related: files a root container writes into a bind mount are owned by root on
the host, which then annoys the developer who cannot delete them. Running dev
containers with `--user $(id -u):$(id -g)` avoids that.

**Follow-ups:**
- Why did dump.rdb show as owner 999 from a busybox container? (It belongs to the redis user, UID 999, in the redis image; busybox has no name for 999.)
- What do user namespaces (userns-remap, rootless Docker) change? (Container UID 0 maps to an unprivileged host UID, so ownership on the host is shifted.)

### Q: An AI assistant suggests this Compose snippet "so the database survives restarts". Review it.
**Mode:** ai-pair

```yaml
services:
  db:
    image: redis:7-alpine
    volumes:
      - ./data:/var/lib/redis
  backup:
    image: busybox:1.36
    volumes:
      - ./data:/data
    command: sh -c "rm -rf /data/old && tar czf /data/backup.tgz -C /data ."
```

Problems:
1. Wrong path: the redis image stores data in `/data` (its `VOLUME`), not
   `/var/lib/redis`. The bind mount sits on an unused folder and the real data
   goes to an anonymous volume, so it is lost on replacement.
2. Bind mount `./data` for database files: works, but ownership and host path
   coupling issues; a named volume is the better default for app-owned data.
3. The backup container mounts the data **read-write** and runs `rm -rf`, and
   writes the backup **into the same folder it backs up** (the tar can include
   itself, and losing the volume loses the backup).
4. No flush: Redis may not have written its latest state; run `redis-cli save`
   first.

Fixed:

```yaml
services:
  db:
    image: redis:7-alpine
    volumes:
      - shopdata:/data
  backup:
    image: busybox:1.36
    volumes:
      - shopdata:/data:ro
      - ./backup:/backup
    command: tar czf /backup/shopdata.tgz -C /data .
volumes:
  shopdata:
```

How I verify: `docker inspect -f '{{json .Mounts}}'` on the db shows the named
volume at `/data`; set a key, save, `docker compose down` (without `-v`) and
`up` again, the key is still there; restore the tar into a fresh volume and
read the key from a Redis started on it.

**Follow-ups:**
- What does `docker compose down -v` do? (Removes the named volumes too: the data is gone.)
- How do you find which path an image expects for data? (`docker image inspect -f '{{json .Config.Volumes}}' redis:7-alpine` gives `{"/data":{}}`, plus the image docs.)
