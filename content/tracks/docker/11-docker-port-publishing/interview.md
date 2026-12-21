### Q: A container is running but curl from the host gets "connection refused" or "connection reset". Debug it out loud.
**Mode:** no-ai

I go from the outside in:

1. `docker ps`: is it running (not restarting), and does PORTS show a mapping
   with an arrow (`0.0.0.0:5000->5000/tcp`)? Only `5000/tcp` means exposed but
   not published: add `-p`. "Connection refused" on the host port usually
   means nothing is published there.
2. `docker port <name>`: am I curling the right host port, and is it bound to
   `127.0.0.1` or `0.0.0.0`?
3. `docker logs <name>`: did the app start, and on which address and port does
   it say it listens?
4. `docker exec <name> netstat -ltn` (or `ss -ltn`): `0.0.0.0:5000` is good;
   `127.0.0.1:5000` means it only listens on the container's own loopback;
   nothing on 5000 means I mapped the wrong container port.
5. `docker exec <name> wget -qO- localhost:5000`: if it works inside but not
   outside, it is the mapping or the bind address, not the app.

The classic answer is the app binding `127.0.0.1` inside the container
("connection reset by peer"): fix it to listen on `0.0.0.0`.

**Follow-ups:**
- Same symptom but only from another machine, localhost works. (Published to 127.0.0.1, or a cloud security group / firewall in front of the host.)
- Can another container reach it without -p? (Yes, on the same user-defined network by name and container port.)

### Q: What is the difference between EXPOSE, -p and -P?
**Mode:** no-ai

- `EXPOSE 80` in a Dockerfile writes "this image listens on 80/tcp" into the
  image config. It opens and publishes nothing.
- `-p host:container` (e.g. `-p 8080:80`) at run time publishes one container
  port on a host port, optionally on one host IP (`-p 127.0.0.1:8080:80`) and
  for UDP with `/udp`.
- `-P` publishes every EXPOSEd port to random free high host ports;
  `docker port` tells you which.

EXPOSE still matters as documentation and for `-P`. Containers on the same
network talk to each other on container ports without any publishing.

**Follow-ups:**
- Two containers both listen on 80. Conflict? (No, each has its own network namespace. Only host ports conflict.)
- How do you publish the same container port twice? (`-p 8082:80 -p 8083:80`.)

### Q: Why is `-p 6379:6379` for Redis on a cloud VM dangerous, and what do you do instead?
**Mode:** no-ai

Without a host IP Docker binds `0.0.0.0`, so the port is open on every
interface, including the public one. Docker also inserts its own iptables
rules for published ports, which can bypass host firewall setups such as ufw's
defaults, so "the firewall blocks it" is not a safe assumption. Open Redis
instances get wiped or used for crypto-mining within hours.

Instead:
1. Do not publish it at all if only other containers need it: put them on one
   user-defined network and use `redis:6379` by name.
2. If the host needs it: `-p 127.0.0.1:6379:6379`.
3. Defence in depth: auth on Redis, cloud security groups, and checking
   `ss -ltnp` on the host to see what is really exposed.

**Follow-ups:**
- How do you verify from the host what is listening publicly? (`ss -ltnp`, and a scan from outside, e.g. from another VM.)
- How do you limit published ports in Compose? (`ports: ["127.0.0.1:6379:6379"]`, or `expose:` / no ports for internal-only services.)

### Q: An AI assistant suggests these fixes for "my Flask container is unreachable on port 5000". Review them.
**Mode:** ai-pair

```
1. Add EXPOSE 5000 to the Dockerfile.
2. Run with --network host to avoid port problems.
3. Disable the firewall: sudo ufw disable.
4. Run: docker run -d -p 5000 myapp
```

The app logs say `Running on http://127.0.0.1:5000`.

Review:
1. `EXPOSE` documents the port and publishes nothing. It will not help.
2. `--network host` hides the real bug, removes network isolation, and makes
   every port the app opens public on the host. Not a fix.
3. Turning off the host firewall is dangerous and unrelated: the request
   reaches the container and is reset there.
4. `-p 5000` (one number) publishes container port 5000 on a **random** host
   port, so `curl localhost:5000` still fails. Write `-p 5000:5000`.

The real cause is in the log line: Flask listens on `127.0.0.1` inside the
container. Fix: `flask run --host=0.0.0.0` (or `app.run(host="0.0.0.0")`) and
`docker run -d -p 5000:5000 myapp` (or `-p 127.0.0.1:5000:5000` if only the
host needs it).

How I verify: `docker exec <c> netstat -ltn` shows `0.0.0.0:5000`,
`docker port <c>` shows `5000/tcp -> 0.0.0.0:5000`, and `curl localhost:5000`
from the host returns 200.

**Follow-ups:**
- Is listening on 0.0.0.0 inside a container a security risk? (Inside the container it only means "all of the container's interfaces"; exposure to the world is decided by how you publish.)
- When is --network host a reasonable choice? (Rare cases needing raw host networking or extreme performance, on Linux, accepting the lost isolation.)
