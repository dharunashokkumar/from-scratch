### Q: How do two containers talk to each other in Docker?
**Mode:** no-ai

Put them on the same **user-defined bridge network** and use the **container
name** as the host name:

```
docker network create shopnet
docker run -d --name redis --network shopnet redis:7-alpine
docker run -d --name shop  --network shopnet -p 8080:8080 shop:1.0
```

The shop app connects to `redis:6379`. Docker's embedded DNS server
(`127.0.0.11` inside every container on that network) resolves `redis` to its
current IP, for example `172.19.0.2`. Points I would make:

1. Use the **container port** (6379). Publishing (`-p`) is only for traffic
   from outside the host, so the database stays unpublished.
2. Inside a container, `localhost` is the container itself, never another
   container.
3. The **default bridge** has no name lookup. Containers there can only use IPs,
   which change when a container is recreated.
4. Compose does all of this for you: it creates a project network and each
   service name becomes a DNS name.

**Follow-ups:**
- Why not just hard-code the IP? (It changes when the container is recreated; names are stable.)
- How do you give a container a second name? (`--network-alias cache`, or `aliases:` in Compose.)
- How does the app reach a database on the host machine itself? (The bridge gateway IP, or `host.docker.internal` with `--add-host host.docker.internal:host-gateway`.)

### Q: Explain bridge, host and none network modes. When would you pick each?
**Mode:** no-ai

- **bridge**: the container gets its own network namespace and a private IP on a
  virtual switch (`docker0` or `br-<id>`). Outgoing traffic is NATed
  (MASQUERADE) to the host's IP; incoming traffic needs `-p`, which adds a DNAT
  rule. Default and right for almost everything. Prefer a user-defined bridge
  for DNS and isolation.
- **host**: no separate network namespace; the app binds the host's ports
  directly. No NAT overhead and real client IPs, but no isolation, port clashes
  between containers, and `-p` is ignored. Used for network-heavy agents
  (monitoring exporters, some load balancers).
- **none**: only loopback. For jobs that must never touch the network (batch
  processing of sensitive files).

**Follow-ups:**
- Why does host mode behave differently on Docker Desktop for Mac? (The "host" is the hidden Linux VM, not the Mac.)
- What is an overlay network? (A network that spans several hosts, used by Swarm; VXLAN under the hood.)

### Q: Container A cannot reach container B. Walk me through your debugging.
**Mode:** no-ai

1. Both running? `docker ps`, `docker logs B` (B may have crashed).
2. Same network? `docker inspect -f '{{json .NetworkSettings.Networks}}' A B`.
   If one is on the default bridge, there is no DNS and no path between
   different networks.
3. Name resolves? `docker exec A nslookup B` or `getent hosts B`. "bad address"
   or "Name does not resolve" means wrong network or wrong name.
4. Right address? Container name plus **container** port, not `localhost`, not
   the published host port.
5. B listening on `0.0.0.0`? `docker exec B netstat -tln` (or `ss -tln`). An
   app bound to `127.0.0.1` refuses connections from other containers.
6. Port open from A? `docker exec A nc -zv B 6379`.
7. Still stuck: `docker network inspect`, check `--internal`, check host
   firewall rules (`iptables -S`).

**Follow-ups:**
- Connection refused vs timeout: what does each tell you? (Refused: the host is reachable but nothing listens on that port. Timeout: packets are dropped, e.g. different networks or a firewall.)
- What if B only starts listening 10 seconds after it starts? (Retry with backoff in A, or a healthcheck plus depends_on condition in Compose.)

### Q: An AI assistant suggested this to "make the app reach Redis". Review it.
**Mode:** ai-pair

```
docker run -d --name redis -p 6379:6379 redis:7-alpine
docker run -d --name shop -p 8080:8080 -e REDIS_HOST=172.17.0.2 shop:1.0
```

Problems:
1. Both containers are on the **default bridge**, so there is no DNS; the AI
   works around it by hard-coding `172.17.0.2`. That IP is whatever Docker
   handed out this time. After a restart or recreate Redis may get `.3`, and
   the app silently breaks.
2. `-p 6379:6379` publishes Redis on every host interface. Redis has no
   password by default, so anyone who can reach the server can read and wipe
   it. Containers do not need publishing to talk to each other.
3. The default bridge also mixes these containers with every other container
   started without `--network`, so there is no isolation.

Fix:

```
docker network create shopnet
docker run -d --name redis --network shopnet redis:7-alpine
docker run -d --name shop  --network shopnet -p 8080:8080 -e REDIS_HOST=redis shop:1.0
```

How I verify: `curl localhost:8080` counts up; `docker exec shop getent hosts
redis` resolves; `docker port redis` prints nothing (not published);
`docker rm -f redis` and start it again: the app still works because the name
follows the new IP.

**Follow-ups:**
- If Redis really must be reachable from the host for debugging, how would you publish it safely? (`-p 127.0.0.1:6379:6379`, only the host itself can connect.)
- How would you also stop the shop container from reaching the internet? (Put Redis and the app on an `--internal` network, and only a proxy on a second, normal network.)

### Q: What happens at the packet level when a client hits `-p 8080:8080` on the host?
**Mode:** no-ai

1. The packet arrives on the host's NIC for port 8080.
2. iptables `nat` table, chain `DOCKER` (reached from `PREROUTING`): a DNAT rule
   rewrites the destination to the container's IP and port, for example
   `172.19.0.3:8080`.
3. The host routes the packet to the bridge `br-<id>`, through the veth pair,
   into the container's `eth0`.
4. The reply goes back the same way; connection tracking (conntrack) rewrites
   the source back to the host's address so the client sees a normal answer.
5. Traffic the container starts itself goes out through `POSTROUTING
   MASQUERADE`, which swaps the container's private source IP for the host's.

For connections from the host itself to localhost, Docker also uses a
userland proxy (`docker-proxy`) in many setups.

**Follow-ups:**
- Why might a published port bypass the host's ufw firewall? (Docker's DNAT rules run before ufw's INPUT rules; the traffic is forwarded, not delivered to the host.)
- What is the veth pair? (A virtual Ethernet cable: one end in the container namespace as eth0, the other attached to the bridge.)
