---
id: net-http1
title: HTTP/1.1 from the wire up
track: networking
level: 1
minutes: 75
prerequisites: [net-tcp-handshake, net-dns]
skills: [http, http-status-codes, http-headers, http-caching, virtual-hosting, curl, nc, nginx]
interview_modes: [no-ai, ai-pair]
---

## Why it matters

HTTP is the protocol your APIs, health checks, webhooks and load balancers speak. Most incident tickets you will read say things like "spike of 502s", "504 from the gateway", "clients get 429", or "the new domain shows the default site". Knowing what is on the wire, line by line, lets you tell which hop is broken in minutes instead of guessing.

## Picture

![diagram](diagram.d2)

The left side is one request and one response exactly as the bytes travel, with each part labelled. The right side shows two requests reusing one TCP connection (keep-alive), so only the first one pays the handshake.

## 💡 Understand it simply

🏠 **Real-life picture.** A college canteen has one serving window, and behind it several stalls (dosa, juice, chaat). You walk up to the window (open a TCP connection) and hand over an order slip written in a fixed format: the first line says what you want, then labelled lines with details, then an empty line that means "my slip ends here". The counter person reads the stall name you wrote on the slip, gets your order, and hands back a reply slip in the same format plus a bag of items with the count written on it, so you know when the bag is complete. If you have more to order, you stay at the window instead of going to the back of the queue.

- the window = the TCP connection (192.168.1.20:52100 <-> 203.0.113.10:80)
- the counter person = the web server, nginx
- the order slip = the request (request line, headers, empty line, maybe a body)
- the first line of the slip = the request line `GET /index.html HTTP/1.1` (action, item, format version)
- the stall name written on the slip = the `Host` header (one window, many stalls = many sites on one IP and port)
- the reply slip = the response (status line, headers, empty line, body)
- the rubber stamp on the reply = the status code (200 here it is, 404 we do not make that, 304 you already have it)
- "16 items in this bag" = `Content-Length: 16` (read exactly 16 bytes, then the reply is over)
- several small bags, each with its own count, then an empty bag = `Transfer-Encoding: chunked`
- staying at the window for the next order = keep-alive (a persistent connection)
- the version stamp printed on the menu card = the `ETag` (a tag that changes when the content changes)
- "I already have menu card version 6b28dc80-10" = the `If-None-Match` header
- "same version, keep yours" (no bag) = `304 Not Modified`
- the counter person running to a kitchen in the back = a reverse proxy calling the upstream app: kitchen door locked = 502, waited too long = 504

Options you can write on the slip, and what they cause:

```
header / mode                     plain meaning                            consequence
-------------                     -------------                            -----------
Connection: keep-alive (default)  stay at the window                       next request skips the TCP handshake
Connection: close                 leave after this reply                   next request needs a new connection
Content-Length: 16                the bag has exactly 16 bytes             reader stops after byte 16
Transfer-Encoding: chunked        bags with sizes, last bag size 0         size not needed in advance
Cache-Control: max-age=3600       reuse this reply for 1 hour              no request at all for an hour
Cache-Control: no-cache           keep it, but ask before each use         conditional request -> 304 or 200
Cache-Control: no-store           do not keep it at all                    full download every time
If-None-Match: "<etag>"           "I have this version"                    304 if unchanged, 200 + body if changed
```

🎬 **What the system does, step by step**

A client at 192.168.1.20 fetches `http://www.example.com/index.html` from nginx at 203.0.113.10, then asks again 30 s later with the ETag it got. `\r\n` is the two bytes CR LF that end every line. Sequence numbers are relative (each side starts at 1), as tcpdump shows them. These byte counts were checked against nginx 1.24.

```
event                                          state after it
-----                                          --------------
TCP handshake (lesson net-tcp-handshake)       conn A 192.168.1.20:52100 <-> 203.0.113.10:80 ESTABLISHED
C->S  request 1: 88 bytes, seq 1:89
        GET /index.html HTTP/1.1\r\n             request line: method, path, version
        Host: www.example.com\r\n                which site (required in HTTP/1.1)
        User-Agent: curl/8.5.0\r\n
        Accept: */*\r\n
        \r\n                                     empty line = end of headers; a GET has no body
      nginx reads up to the empty line         Host matches server_name www.example.com -> root /srv/www
                                               file /srv/www/index.html: 16 bytes, modified 08:00:00 GMT
S->C  response 1: 245 header bytes + 16 body bytes = 261, seq 1:262 ack 89
        HTTP/1.1 200 OK\r\n                      status line
        Server: nginx/1.24.0 (Ubuntu)\r\n
        Date: Mon, 21 Dec 2026 08:35:10 GMT\r\n
        Content-Type: text/html\r\n
        Content-Length: 16\r\n                   the body is exactly 16 bytes
        Last-Modified: Mon, 21 Dec 2026 08:00:00 GMT\r\n
        Connection: keep-alive\r\n               the connection stays open
        ETag: "6b28dc80-10"\r\n                  nginx: hex(mtime)-hex(size); 0x10 = 16
        Accept-Ranges: bytes\r\n
        \r\n                                     end of headers
        hello from alpha                         client counts 16 bytes -> response 1 complete
      client                                   cache: /index.html = 16 bytes, ETag "6b28dc80-10"
                                               conn A idle but open; nginx starts its 75 s idle timer
t+30s C->S  request 2 on the SAME conn A: 118 bytes, seq 89:207 (no new handshake)
        (same 4 lines as request 1, then:)
        If-None-Match: "6b28dc80-10"\r\n         "I already have this version"
        \r\n
      nginx compares                           current ETag "6b28dc80-10" = sent ETag -> not modified
S->C  response 2: 188 bytes, seq 262:450 ack 207
        HTTP/1.1 304 Not Modified\r\n
        Server: nginx/1.24.0 (Ubuntu)\r\n
        Date: Mon, 21 Dec 2026 08:35:40 GMT\r\n
        Last-Modified: Mon, 21 Dec 2026 08:00:00 GMT\r\n
        Connection: keep-alive\r\n
        ETag: "6b28dc80-10"\r\n
        \r\n                                     a 304 never has a body -> response 2 complete here
      client                                   shows its cached 16 bytes; body not downloaded again
t+105s nothing sent for 75 s                   nginx keepalive_timeout (default 75 s) fires
      S->C FIN                                 nginx closes conn A; client closes its side too
```

Without keep-alive (`Connection: close`, or Python's HTTP/1.0 server), request 2 would first need a brand-new TCP handshake, one more round trip; and without `If-None-Match` it would download the whole body again, which is 16 bytes here but 2 MB for a large image.

## Learn

### Words you need first

- **Client**: the program that asks (browser, `curl`, your service calling another service). **Server**: the program that answers (nginx, your app).
- **Request** and **response**: one question and its one answer.
- **URL**: `http://www.example.com:80/index.html?lang=en` is scheme `http`, host `www.example.com`, port `80` (the default for http; 443 for https), path `/index.html`, query `lang=en`.
- **Header**: one `Name: value` line of extra information. Names are case-insensitive (`content-length` and `Content-Length` are the same).
- **Body**: the actual content (HTML, JSON, an image) after the headers. Many requests and some responses have none.
- **CRLF**: the two bytes `\r\n` (carriage return, line feed) that end every line in HTTP/1.1.

### HTTP is text over a TCP connection

HTTP/1.1 (RFC 9112 for the wire format, RFC 9110 for the meaning) is plain text. The client opens a TCP connection (port 80, or 443 with TLS) and sends:

```
GET /index.html HTTP/1.1          <- request line: method, path, version
Host: www.example.com             <- headers: "Name: value", one per line
User-Agent: curl/8.5.0
Accept: */*
                                  <- empty line: end of headers
```

After the empty line comes the **body**, if any. The server answers in the same shape:

```
HTTP/1.1 200 OK                   <- status line: version, code, reason
Content-Type: text/html
Content-Length: 16
                                  <- empty line
hello from alpha                  <- body, exactly 16 bytes
```

**HTTP is stateless**: each request carries everything the server needs. Logins and carts work through **cookies**: the server sends `Set-Cookie: session=abc`, and the browser sends `Cookie: session=abc` on later requests to that site.

### Step by step: what `curl http://www.example.com/index.html` does

1. **Split the URL.** Scheme `http`, so port 80 unless another port is given; host `www.example.com`; path `/index.html`.
2. **Find the IP.** Ask the system resolver (lesson net-dns): `www.example.com` -> 203.0.113.10.
3. **Open TCP.** SYN, SYN-ACK, ACK to 203.0.113.10:80 from an ephemeral port such as 52100. This costs one round trip.
4. **Write the request bytes.** The request line, the headers (curl adds `Host`, `User-Agent`, `Accept`), and the empty line: 88 bytes in the trace.
5. **Server reads up to the empty line.** It now knows the method, path and headers. If there were a `Content-Length` it would read that many more bytes as the body.
6. **Server picks the site.** nginx compares the `Host` value with each `server_name` on that port. No match means the default server for the port.
7. **Server builds the response.** It finds the file, works out its size (16) and its ETag, and writes the status line, headers, empty line, then the 16 body bytes.
8. **Client reads the status line and headers**, then decides how to find the end of the body: `Content-Length: 16` means "read 16 bytes".
9. **Reuse or close.** HTTP/1.1 keeps the connection open by default. curl reports "left intact", and a second request in the same run goes over the same connection with no new handshake.

### Common headers

| Header | Sent by | Meaning |
|---|---|---|
| Host | client | which site on this IP and port; required in HTTP/1.1 |
| User-Agent | client | what client software is asking |
| Accept | client | which content types it can use, `*/*` = anything |
| Authorization | client | credentials, for example `Bearer <token>` |
| Content-Type | both | what the body is: `text/html`, `application/json` |
| Content-Length | both | body size in bytes |
| Location | server | where to go, for redirects and 201 Created |
| Set-Cookie / Cookie | server / client | store a value / send it back |
| Cache-Control, ETag, Last-Modified | server | caching rules and version tags |
| X-Forwarded-For | proxy | the original client IP, added by proxies and load balancers |

### Methods: safe and idempotent

| Method | Use | Safe (read-only) | Idempotent (repeat = same effect) |
|---|---|---|---|
| GET | read a resource | yes | yes |
| HEAD | like GET, headers only | yes | yes |
| POST | create, or trigger an action | no | no |
| PUT | replace a resource | no | yes |
| PATCH | change part of a resource | no | not guaranteed |
| DELETE | delete | no | yes |
| OPTIONS | ask what is allowed (CORS preflight) | yes | yes |

Why care: proxies and clients may **retry** idempotent requests after a network error. Retrying a POST can charge a card twice; that is why payment APIs use idempotency keys.

### Status codes

Classes: **1xx** informational, **2xx** success, **3xx** redirect or "use your cache", **4xx** the client did something wrong, **5xx** the server side failed.

| Code | Meaning |
|---|---|
| 200 OK | success, body follows |
| 201 Created | new resource made (often with `Location` header) |
| 204 No Content | success, no body |
| 301 / 302 | moved permanently / temporarily, see `Location` (307/308 are the same but keep the method) |
| 304 Not Modified | your cached copy is still valid, no body |
| 400 Bad Request | malformed request |
| 401 Unauthorized | not authenticated: send credentials |
| 403 Forbidden | authenticated (or not) but not allowed |
| 404 Not Found | no such resource |
| 413 Content Too Large | the request body is bigger than the server accepts |
| 429 Too Many Requests | rate limited; may include `Retry-After` |
| 500 Internal Server Error | the app itself failed |
| 502 Bad Gateway | a proxy got an **invalid response or none** from the upstream (connection refused, reset, garbage) |
| 503 Service Unavailable | temporarily cannot serve: overloaded, maintenance, no healthy backends |
| 504 Gateway Timeout | a proxy **waited too long** for the upstream to respond |

502 and 504 are **gateway** codes: they are produced by the proxy or load balancer in front of your app, not by your app. 502 says "the upstream answered badly or refused"; 504 says "the upstream did not answer in time". So a 502 sends you to "is the app process up and on the right port?", and a 504 to "is the app slow, stuck, or is the proxy timeout too short?".

### Host header and virtual hosting

One IP and port can serve many sites. In HTTP/1.1 the `Host` header is **required** (a request without it gets 400), and the server picks the site by it. In nginx each site is a `server` block with a `server_name`. If no `server_name` matches, nginx uses the **default server** for that port (the one marked `default_server`, or the first one defined). This is why a new domain whose config was not loaded shows "the wrong site", and why `curl http://203.0.113.10/` (Host is then the IP) often shows the default site rather than the one you meant. Test a site before DNS points to it with `curl -H 'Host: shop.example.com' http://203.0.113.10/`.

### Keep-alive, Content-Length and chunked

HTTP/1.1 connections are **persistent** by default: after a response, the same TCP connection can carry the next request. `Connection: close` ends it after this response. HTTP/1.0 closes after each response unless both sides agree otherwise. Servers close idle connections after a while: nginx's `keepalive_timeout` is 75 s by default.

To reuse a connection the reader must know exactly where each body ends. Three ways:

- `Content-Length: 16`: exactly 16 bytes follow.
- `Transfer-Encoding: chunked`: the body comes in chunks, each prefixed by its size **in hexadecimal** and a CRLF, ending with a chunk of size 0. Used when the size is not known in advance (streamed output).
- No length at all: the body ends when the server closes the connection. Only possible when the connection will not be reused (the HTTP/1.0 way).

Worked chunked example. The body `hello world, from chunks` is sent in two chunks:

```
HTTP/1.1 200 OK
Transfer-Encoding: chunked

6\r\n
hello \r\n                 <- 6 bytes: h e l l o space
12\r\n
world, from chunks\r\n     <- 0x12 = 18 bytes
0\r\n
\r\n                       <- size 0 = end of body
```

The reader takes `6`, reads 6 bytes, skips the CRLF, takes `12` (hex, so 18), reads 18 bytes, then sees `0` and knows the body is complete: 24 bytes in total. If a front proxy and a backend disagree about where a body ends (for example when both `Content-Length` and `Transfer-Encoding` are present), an attacker can hide a second request inside the first; this is called **request smuggling**, and it is why RFC 9112 says `Transfer-Encoding` wins and servers should treat such a message as suspicious.

### Caching headers

- `Cache-Control: max-age=3600` lets caches reuse the response for an hour; `no-store` forbids storing; `no-cache` means "store, but check with the server before using".
- `ETag: "6b28dc80-10"` is a version tag of the content. nginx builds it from the file's modification time and size in hex (0x6b28dc80 = 1797840000 seconds since 1970 = 21 Dec 2026 08:00:00 UTC; 0x10 = 16 bytes). `Last-Modified` is the date version.
- A client with a cached copy sends `If-None-Match: "6b28dc80-10"` (or `If-Modified-Since`). If nothing changed, the server replies **304 Not Modified** with no body. If the file changed, the ETag no longer matches and the server sends a normal 200 with the new body and the new ETag.

### Head-of-line blocking and the six connections

On one HTTP/1.1 connection, requests are answered **one at a time, in order**. A slow response blocks everything queued behind it: **head-of-line (HoL) blocking**. Pipelining (sending several requests without waiting) exists in the spec but browsers do not use it. So browsers open **about six connections per host** in parallel, each paying its own TCP (and TLS) setup. HTTP/2 fixes this at the HTTP layer (next lesson).

### Reading curl -v, line by line

Trimmed: real output has a few more response headers.

```
$ curl -v http://www.example.com/
* Host www.example.com:80 was resolved.
* IPv6: (none)
* IPv4: 203.0.113.10
*   Trying 203.0.113.10:80...
* Connected to www.example.com (203.0.113.10) port 80
> GET / HTTP/1.1
> Host: www.example.com
> User-Agent: curl/8.5.0
> Accept: */*
>
< HTTP/1.1 200 OK
< Server: nginx/1.24.0 (Ubuntu)
< Content-Type: text/html
< Content-Length: 16
< Connection: keep-alive
<
* Connection #0 to host www.example.com left intact
```

- `*` lines are curl's own notes, `>` lines are what it sent, `<` lines are what it got.
- "was resolved" and `IPv4:`: the DNS step. If this fails you get `curl: (6) Could not resolve host`.
- `Trying` then `Connected to`: the TCP handshake worked. If not, you see `(7) Failed to connect ... Connection refused` (nothing listening) or `(28)` a timeout (packets dropped).
- The lone `>` is the empty line that ends the request headers; the lone `<` ends the response headers.
- `Connection #0 ... left intact`: the connection can be reused.

More switches: `curl -I` sends HEAD, `-H 'Host: x'` sets a header, `-o /dev/null -s` hides the body, and `-w '%{http_code} %{time_connect} %{time_starttransfer}\n'` prints the status code, when TCP connected and when the first response byte arrived (time to first byte, TTFB). If `time_connect` is small but `time_starttransfer` is large, the network is fine and the server is slow.

### Reading nginx logs

The default access log line (format `combined`):

```
192.168.1.20 - - [21/Dec/2026:14:05:10 +0530] "GET /index.html HTTP/1.1" 200 16 "-" "curl/8.5.0"
```

Client IP, two placeholder fields (`-`; the second would be the HTTP auth user), the time, the request line in quotes, the status, the body bytes sent (16), the Referer header (`-` = none) and the User-Agent. Behind a load balancer the client IP is the load balancer's, unless you log `X-Forwarded-For`.

The error log explains gateway errors in plain words:

```
connect() failed (111: Connection refused) while connecting to upstream, ... upstream: "http://127.0.0.1:9000/"
upstream timed out (110: Connection timed out) while reading response header from upstream, ...
```

The first produces a 502 (nothing listens on 127.0.0.1:9000); the second a 504 (the app accepted the connection but did not answer within `proxy_read_timeout`, 60 s by default).

### Troubleshooting HTTP

| Symptom | Command | What you might see | Meaning |
|---|---|---|---|
| wrong site shown | `curl -sv -H 'Host: name' http://IP/` | default site's content | no `server_name` matches; config not loaded or typo |
| 400 Bad Request | `curl -v` or `nc` with the raw request | a request with no Host, or a garbled request line | malformed request from the client |
| 404 | access log | path as received | wrong path or wrong `root`; check which server block answered |
| 413 | error log | "client intended to send too large body" | raise nginx `client_max_body_size` (default 1m) |
| 502 | error log | "Connection refused" | app down or on another port: `ss -ltnp` on the app host |
| 504 | error log, `curl -w '%{time_total}'` | "upstream timed out" | app slower than the proxy timeout |
| 499 in nginx log | access log | status 499 | nginx's own code: the client gave up and closed before the reply |
| `curl: (52) Empty reply from server` | `curl -v` | connected, then nothing | the server closed without any response: a crashed worker, or the port is not an HTTP server |
| slow first byte | `curl -w '%{time_connect} %{time_starttransfer}'` | 0.02 then 2.5 | network fine, server-side work is slow |

### Common mistakes

- Blaming the app for a 502 or 504 without checking which hop generated it (look at the `Server` header and the proxy's error log).
- Using 401 when you mean 403, or 302 for a permanent move.
- Retrying POSTs automatically.
- Testing a virtual host with `curl http://IP/` and forgetting that the Host header decides the site.
- Forgetting that a file written with `echo` ends with a newline, so "hello from alpha" is 17 bytes, not 16.

## Do it

Open the lab for this lesson. You will set up nginx with two sites on one port, speak raw HTTP to it with `nc`, trigger 400, 404 and 304 responses, watch curl reuse one connection (and fail to with Python's HTTP/1.0 server), and time the connect and first byte.

## Check yourself

Take the quiz: status codes (especially 502 vs 504), idempotency, caching and a virtual hosting scenario.

## Interview angle

- Write a raw HTTP request and response from memory; what ends the headers, how the client knows where the body ends.
- 502 vs 503 vs 504, and 401 vs 403; which component produced the error.
- Idempotency and safe retries; how idempotency keys work.
- Caching: Cache-Control, ETag and 304; keep-alive and why connection reuse matters.
- HoL blocking in HTTP/1.1 and why browsers open several connections; this sets up HTTP/2.

**No-AI rounds**: you may be asked to type a request into `nc` or draw the exchange. **AI-pair rounds**: assistants confuse 502 and 504 and write nginx configs with the wrong default server; catch and test it with curl.
