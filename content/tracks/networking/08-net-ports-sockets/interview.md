# Interview questions: Ports and sockets

### Q: What is a port, and what is the difference between a port and a socket?
**Mode:** no-ai

A port is a 16-bit number (0 to 65535) in the TCP or UDP header that picks which
program on a host gets the data; the IP address picks the host. TCP and UDP have
separate port spaces. A socket is the kernel object a program uses to communicate,
a file descriptor. A listening socket is bound to a local address and port and only
accepts new connections. Each accepted TCP connection gets its own socket, identified
by the 5-tuple: protocol, source IP and port, destination IP and port. So one port
can have one listening socket and thousands of established sockets. Ports below 1024
are well-known and need root or CAP_NET_BIND_SERVICE on Linux; outgoing connections
use ephemeral ports, 32768 to 60999 by default on Linux.

**Follow-ups:**
- Can TCP and UDP use the same port number at once? : Yes, they are separate spaces (DNS uses both 53s).
- How many connections can one server port accept? : Not limited by the port; by memory, file descriptor limits and the 5-tuple variety.

### Q: My service works with curl localhost on the server, but other hosts cannot reach it. Walk me through debugging it.
**Mode:** no-ai

First `ss -ltnp` on the server. If the Local Address is 127.0.0.1:PORT, the app is
bound to loopback only; remote clients get "Connection refused" because no socket
listens on the real address. Fix the bind setting to 0.0.0.0 or the server's IP. If it
listens on 0.0.0.0, I test from a remote host with `curl -v` or `nc -vz host port`: an
instant refusal points to the wrong port or host; a timeout points to something
dropping packets, so I check the host firewall (`iptables -S` or `nft list ruleset`),
the cloud security group, and routing back to the client. `tcpdump -ni any port PORT`
on the server shows whether SYNs arrive and whether SYN-ACKs leave. In containers,
also check the published port mapping and that the app inside binds to 0.0.0.0.

**Follow-ups:**
- Refused vs timeout: what does each tell you? : Refused means the host answered with RST (nothing listening); timeout means packets or replies are being dropped.
- Why bind admin ports to 127.0.0.1 on purpose? : To keep them off the network; reach them with an SSH tunnel.

### Q: Name the default ports for common services.
**Mode:** no-ai

SSH 22/tcp, SMTP 25, DNS 53 on both UDP and TCP, DHCP 67 and 68/udp, HTTP 80, NTP
123/udp, HTTPS 443/tcp and 443/udp for HTTP/3, MySQL 3306, PostgreSQL 5432, Redis
6379, MongoDB 27017, Kubernetes API server 6443, Prometheus 9090 and node_exporter
9100, and 8080 as the usual alternate HTTP port for app servers and proxies. These
are conventions registered with IANA, not rules; anything can run on any port, which
is why I confirm with `ss -ltnp` on the box rather than assuming from the number.

**Follow-ups:**
- What is the well-known port range? : 0 to 1023.
- Which ports does Linux use for outgoing connections? : The ephemeral range, 32768 to 60999 by default (ip_local_port_range).

### Q: A service fails to start with "Address already in use". What do you do?
**Mode:** no-ai

Something already has a listening socket on that address and port. I run
`ss -ltnp 'sport = :8080'` (or `lsof -i :8080`) to get the PID and process name.
Usually it is the old version that did not stop, a second copy started by a different
unit, or a container publishing the same host port. I stop the right process cleanly
rather than killing at random. If nothing is listening but the error still appears right
after a restart, the old connections may be in TIME_WAIT and the app does not set
SO_REUSEADDR; most frameworks set it, and that is the fix in code. For two processes
deliberately sharing a port, SO_REUSEPORT exists, but that is a design choice, not a fix.

**Follow-ups:**
- What does `ss -p` need to show other users' processes? : Root.
- How does systemd socket activation relate? : systemd holds the listening socket and passes it to the service.

### Q: An AI assistant wrote this Dockerfile and run command for a Flask API. The container starts, but curl http://host:8080 from another machine fails. Find the bug.
**Mode:** ai-pair

```dockerfile
FROM python:3.12-slim
WORKDIR /app
COPY . .
RUN pip install flask
EXPOSE 8080
CMD ["flask", "run", "--port", "8080"]
```
```bash
docker run -d -p 8080:5000 api
```

Two bugs. `flask run` binds to 127.0.0.1 by default, so inside the container it
listens only on the container's loopback, which published traffic never reaches; the
CMD needs `--host 0.0.0.0`. Second, the app listens on 8080 inside the container, but
`-p 8080:5000` forwards host 8080 to container port 5000, where nothing listens; it
should be `-p 8080:8080`. EXPOSE is only documentation and publishes nothing. To
verify: `docker logs <id>` should show Flask running on all addresses (0.0.0.0) port 8080,
`docker port <id>` shows `8080/tcp -> 0.0.0.0:8080`, and `curl -v http://host:8080/`
from another machine returns 200. Also, `flask run` is a development server; for
production I would use gunicorn bound to 0.0.0.0:8080.

**Follow-ups:**
- How would you publish only to the host's loopback? : `-p 127.0.0.1:8080:8080`.
- What does EXPOSE actually do? : Records metadata; `-P` uses it to publish to random host ports.

### Q: What is TIME_WAIT, and how can it cause ephemeral port exhaustion?
**Mode:** no-ai

When a TCP connection closes, the side that sends the first FIN keeps the socket in
TIME_WAIT for twice the maximum segment lifetime, 60 seconds on Linux, so late packets
from the old connection are not mistaken for a new one using the same 5-tuple. A
client that opens and closes many short connections to the same destination IP and
port needs a fresh source port for each, and each closed one holds its port for a
minute. With about 28,000 ephemeral ports, a few hundred new connections per second
can exhaust them, and connect fails with "Cannot assign requested address". `ss -tan
state time-wait | wc -l` shows it. The real fix is connection reuse: HTTP keep-alive
and connection pools. Widening `ip_local_port_range`, adding destination IPs, or
`net.ipv4.tcp_tw_reuse` for outgoing connections help at the margins.

**Follow-ups:**
- Which side gets TIME_WAIT? : The side that closes first (the active closer).
- Is TIME_WAIT a bug? : No, it protects new connections; it only hurts at very high connection churn.
