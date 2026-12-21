# Interview questions: TCP handshake and teardown

### Q: Walk me through the TCP three-way handshake. Why three steps and not two?
**Mode:** no-ai

The client sends SYN with a random initial sequence number x and moves to SYN-SENT. The server, in LISTEN, replies SYN-ACK: its own ISN y and ack = x+1, and moves to SYN-RECEIVED. The client sends ACK with ack = y+1; both sides are ESTABLISHED. Three steps because each direction has its own byte stream, and each side must both announce its ISN and get proof that the other side received it. Two steps would confirm the client's number but never confirm the server's, and the server could not tell a fresh SYN from an old duplicate. The SYN counts as one sequence number, which is why the ack is ISN+1. The cost is one round trip before any data, which is why we reuse connections. To see it I would run `tcpdump -nS -i any 'tcp port 443'` and look for `[S]`, `[S.]`, `[.]`.

**Follow-ups:**
- Why are ISNs random? : So attackers cannot guess sequence numbers to inject segments, and old segments from a previous connection on the same ports are not accepted as new data.
- What is in the SYN besides seq? : Options such as MSS, window scale, SACK permitted and timestamps.
- What if the final ACK is lost? : The server stays in SYN-RECEIVED and retransmits SYN-ACK; client data that arrives with a valid ack also completes the handshake.

### Q: What is TIME_WAIT, who gets it, and when does it become a problem?
**Mode:** no-ai

TIME_WAIT is the last state of the side that closed first. After sending the final ACK it keeps the 4-tuple for 2 x MSL, which Linux fixes at 60 seconds. It exists so a lost final ACK can be resent when the peer retransmits its FIN, and so delayed segments from the old connection expire before the same 4-tuple is reused. It is normal and costs little memory. It becomes a problem when one client opens many short connections to the same destination IP and port: each parks an ephemeral port for 60 s, and at a few hundred connections per second you can exhaust the default range (`net.ipv4.ip_local_port_range`, about 28,000 ports) and get "Cannot assign requested address". I check with `ss -tan state time-wait | wc -l`. The fix is connection reuse: keep-alive, pooling. `tcp_tw_reuse` helps outgoing connections; I would not touch the removed `tcp_tw_recycle` advice found in old blog posts.

**Follow-ups:**
- Can the server end up with TIME_WAIT? : Yes, whenever the server closes first, for example an HTTP server closing idle keep-alive connections.
- Does SO_REUSEADDR fix it? : It lets a server re-bind its listening port while old connections are in TIME_WAIT; it does not fix client port exhaustion.
- Why not just set TIME_WAIT to 1 second? : You lose its protection against delayed segments; on Linux the 60 s is a kernel constant anyway, not a sysctl.

### Q: Our Java service's pods show thousands of sockets in CLOSE_WAIT and eventually fail with "too many open files". Walk me through it.
**Mode:** no-ai

CLOSE_WAIT means the peer sent FIN, our kernel ACKed it, and our application has not called close(). The kernel will never clean it up, so a growing count is an application leak. First I confirm and find the owner and the peer: `ss -tanp state close-wait` shows the process and the remote address, so I know which dependency these connections go to (say a payment API on 10.0.0.30:443). Then `ls /proc/<pid>/fd | wc -l` against `ulimit -n` shows how close we are to the limit. Common causes: an HTTP client response body never closed on an error path, a connection taken from a pool and not returned, or an exception before a finally block. A thread dump and code search around the client for that host usually finds it. Short term a restart frees the sockets; the real fix is closing in a finally or try-with-resources, and adding a metric or alert on CLOSE_WAIT count.

**Follow-ups:**
- What is the peer side's state meanwhile? : FIN-WAIT-2; Linux times out orphaned FIN-WAIT-2 sockets after tcp_fin_timeout (60 s by default).
- What does Recv-Q on a CLOSE_WAIT socket mean? : Bytes the peer sent that our app never read, plus 1 on Linux for the FIN itself (so 1 means no unread data).
- Would raising the file descriptor limit fix it? : It only delays the failure.

### Q: Explain the difference between FIN and RST, and between "connection refused" and "connection timed out".
**Mode:** no-ai

FIN is a graceful close of one direction: "I have no more data", queued data is still delivered, and the other side can keep sending until it closes too. RST aborts the whole connection immediately and discards data in flight. "Connection refused" is the client receiving an RST in reply to its SYN: the host is reachable but nothing listens on that port, or a firewall rule actively rejects with a reset. "Connection timed out" means no reply at all: the SYN was dropped (firewall with DROP, wrong route, host down), and the client retransmitted SYN several times before giving up. So refused points me at the service or the port, and a timeout points me at the network path or security groups. I would confirm with `tcpdump -n 'tcp port 5432'` on both ends and `ss -ltn` on the server.

**Follow-ups:**
- When do you see "connection reset by peer"? : An RST arrived on an established connection, for example the server crashed, an idle timeout on a load balancer, or SO_LINGER 0.
- What is a SYN flood and how does Linux defend? : Many SYNs that never complete fill the half-open queue; SYN cookies encode state in the ISN so no queue slot is needed.

### Q: An AI assistant wrote this runbook entry for "too many TIME_WAIT on our API gateway". Review it.
**Mode:** ai-pair

```text
Symptom: ss shows 40,000 sockets in TIME_WAIT on the gateway's upstream side.
Cause: the backend servers are not closing connections (CLOSE_WAIT bug on the backends).
Fix:
  sysctl -w net.ipv4.tcp_tw_recycle=1
  sysctl -w net.ipv4.tcp_fin_timeout=5   # shortens TIME_WAIT to 5 seconds
```

Three problems. First, the cause is backwards: TIME_WAIT sits on the side that closed first, so here the gateway is actively closing its upstream connections, typically because it does not use keep-alive to the backends and opens a new connection per request. A CLOSE_WAIT bug on the backend would leave CLOSE_WAIT on the backend, not TIME_WAIT on the gateway. Second, `tcp_tw_recycle` was removed in Linux 4.12; on older kernels it broke clients behind NAT, and on current kernels the sysctl does not exist. Third, `tcp_fin_timeout` controls orphaned FIN-WAIT-2, not TIME_WAIT, which is fixed at 60 s on Linux. My fix: enable upstream keep-alive and a connection pool on the gateway (for nginx, `keepalive` in the upstream block plus `proxy_http_version 1.1` and an empty Connection header), optionally `tcp_tw_reuse=1`. I verify with `ss -tan state time-wait | wc -l` before and after, and by checking that `ss -tn dst <backend>` shows a stable set of long-lived connections.

**Follow-ups:**
- What error would clients see if ports ran out? : "Cannot assign requested address" (EADDRNOTAVAIL) on connect.
- Name one more way to get more ports. : Widen `ip_local_port_range` or spread across more destination IPs or source IPs; reuse is still better.

### Q: Define the TCP connection states a socket passes through on the server side of a normal connection. (Campus round)
**Mode:** no-ai

On the server, when the client closes first: LISTEN (waiting for connections), SYN-RECEIVED (got a SYN, sent SYN-ACK), ESTABLISHED (handshake done, data flows), CLOSE-WAIT (client sent FIN, server app has not closed yet), LAST-ACK (server sent its own FIN, waiting for the final ACK), then CLOSED. The listening socket itself stays in LISTEN the whole time; each accepted connection is a separate socket with its own state. On the client the path is SYN-SENT, ESTABLISHED, FIN-WAIT-1, FIN-WAIT-2, TIME-WAIT, CLOSED. I can see them all with `ss -tan`, which prints the state in the first column.

**Follow-ups:**
- What does Send-Q mean on a LISTEN socket in `ss -ltn`? : The backlog size; Recv-Q is how many established connections are waiting for accept().
- Which state appears briefly when both sides close at the same time? : CLOSING (simultaneous close).
