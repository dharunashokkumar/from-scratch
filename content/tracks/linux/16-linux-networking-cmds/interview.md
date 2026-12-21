### Q: Service A gets "connection timed out" calling service B on port 8080. Walk me through your debugging.
**Mode:** no-ai

Scope first: is it every caller or only A, every B instance or one? Then follow
the request from A's box:
1. Name: `getent hosts service-b` (what the app sees) and `dig service-b`
   (what DNS says). Different answers mean an `/etc/hosts` entry.
2. Route: `ip route get <ip>` and `ping -c 3 <ip>` (ICMP may be blocked, so a
   failed ping alone proves little).
3. Port: `nc -zv <ip> 8080`. A timeout (not refused) means packets are dropped:
   a firewall or security group, a wrong IP, or no route back.
4. On B: `ss -tlnp | grep 8080`. Is it listening, and on `0.0.0.0` or only
   `127.0.0.1`?
5. Only then the app: `curl -v http://<ip>:8080/health`.

Fix the layer that failed, then verify from A with the same name the app uses.

**Follow-ups:**
- What is the difference between "refused" and "timed out"? (Refused: the host answered with a reset, nothing listens. Timed out: no answer, usually a drop.)
- B listens on 127.0.0.1:8080. What changes, and what do you check before exposing it? (Bind to 0.0.0.0 or the private IP, then firewall rules and auth.)

### Q: How do you find which process is listening on a port, and which connections it has?
**Mode:** no-ai

`ss -tlnp` lists TCP listening sockets with numeric ports and the owning
process (`users:(("nginx",pid=812,fd=6))`); run it as root to see other
users' processes. `ss -tanp` shows every TCP connection and its state
(ESTAB, TIME-WAIT, SYN-SENT...). Filter with `ss -tanp state established
'( dport = :5432 )'`. `lsof -i :8080` gives the same answer. `netstat -tlnp`
is the old tool and is not installed by default anymore.

**Follow-ups:**
- Lots of SYN-SENT to one IP: what does it mean? (We send connects that are never answered: a drop or a dead host.)
- Thousands of TIME-WAIT: is that a problem? (Usually normal for many short connections; a problem only if ports run out.)

### Q: getent and dig disagree about a hostname. Explain.
**Mode:** no-ai

Programs resolve names through the C library, which follows
`/etc/nsswitch.conf` (`hosts: files dns`): `/etc/hosts` first, then DNS (and on
systemd hosts, `resolve` via systemd-resolved). `getent hosts name` uses that
same path. `dig` is a DNS client: it sends a query straight to the server in
`/etc/resolv.conf` (or `@server`) and ignores `/etc/hosts`. So a stale hosts
entry shows up in getent and curl but not in dig. Check with
`grep name /etc/hosts`.

**Follow-ups:**
- Why might a container have a different /etc/hosts than the host? (Docker and Kubernetes write their own, per container.)
- How do you see the DNS TTL of a record? (`dig name` shows it in the answer section.)

### Q: What does `ip route` tell you, and what is a default route?
**Mode:** no-ai

`ip route` prints the routing table: which network goes out of which interface,
and through which gateway. `default via 10.0.0.1 dev eth0` is the default route:
anything not matched by a more specific line goes to the gateway 10.0.0.1.
`ip route get 8.8.8.8` shows the choice for one destination, including the
source IP. No default route means the box can reach its own subnet but not the
internet.

**Follow-ups:**
- How do you add a temporary route? (`ip route add 10.20.0.0/16 via 10.0.0.254`; it is lost on reboot unless saved in netplan or similar.)
- `ip -br a` shows an interface DOWN. What next? (`ip link set eth0 up`, then check the cable or the VM's NIC, then DHCP.)

### Q: An AI assistant wrote this health check for a cron job. Review it: `curl http://api.internal:8080/health && echo healthy || systemctl restart api`
**Mode:** ai-pair

Problems:
- `curl` exits 0 on HTTP 500 or 404. It only fails on network errors, so a
  broken app reports "healthy". Use `-f` (fail on HTTP >= 400) or read the
  status code.
- No timeout: if packets are dropped, curl can hang for minutes and cron jobs
  pile up. Add `--max-time 5`.
- It prints the body and progress into cron mail. Use `-s -o /dev/null`.
- Restarting on the first failure hides the cause and can loop; log it and
  alert, or retry a few times first.

Better:
```
code=$(curl -s -o /dev/null --max-time 5 -w '%{http_code}' http://api.internal:8080/health)
if [ "$code" != 200 ]; then logger -t healthcheck "api unhealthy: code=$code"; fi
```
Verify by pointing it at a port with nothing listening (code 000) and at
`/missing` (404), and confirm both are reported.

**Follow-ups:**
- Why check through the name and not the IP? (The name is what clients use; a wrong DNS or hosts entry is a real outage.)
- What does code 000 mean in -w output? (No HTTP response at all: DNS, connect or timeout failure.)
