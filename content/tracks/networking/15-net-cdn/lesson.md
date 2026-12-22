---
id: net-cdn
title: CDNs and HTTP caching
track: networking
level: 2
minutes: 65
prerequisites: [net-load-balancers, net-dns]
skills: [cdn, http-caching, cache-control, cache-invalidation, anycast, nginx, curl]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A CDN makes your site fast for users far from your servers and absorbs traffic spikes and
attacks. It is also a classic source of incidents: a deploy that "did not work" because
users still get the old JavaScript, or worse, one user's account page cached and shown to
other users. Knowing Cache-Control and cache keys lets you avoid both, and it comes up in
system design interviews every time.

## Picture
![diagram](diagram.d2)

The Chennai user's file is already cached at the nearby PoP: a HIT, answered in
milliseconds. The London PoP does not have it, asks the origin shield, which also misses and
fetches once from the origin; both caches keep a copy for the next user.

## 💡 Understand it simply

🏠 **Real-life picture.** A big dairy in Mumbai makes the products, but you do not go to
Mumbai to buy milk: you go to the shop at the end of your street. The shop keeps copies of
popular items on its shelf. Each item has a "good until" sticker that the dairy decided.
When the sticker runs out, the shopkeeper does not throw the item away at once: they phone
the dairy and ask "is batch a1 still the current one?". If yes, they put on a new sticker;
if not, they get the new batch. Some things are never kept on the open shelf, like your
personal prescription with your name on it.

- origin = the dairy (your own servers or storage bucket); the real source of every item
- CDN = the chain of street shops all over the country
- edge server / PoP (Point of Presence) = one street shop (PoP Chennai, PoP London)
- origin shield = the district wholesaler between the dairy and many shops, so the dairy
  gets one order instead of a hundred
- cache = the shelf
- cache key (scheme + host + path + query) = the product code on the shelf label;
  `/app.css?v=2` and `/app.css` are two different products
- HIT = the item is on the shelf: you get it at once
- MISS = not on the shelf: the shop orders it from the dairy while you wait, then keeps one
- `Cache-Control: max-age=300` = the "good for 300 seconds" sticker the dairy prints
- Age = how many seconds ago the shop got this copy from the dairy
- stale = sticker ran out (Age reached max-age); the item may still be fine, but must be checked
- revalidation (`If-None-Match` + `304 Not Modified`) = the phone call: "still batch a1?"
  "yes" (no new goods shipped, just a new sticker)
- ETag = the batch number printed on the item
- `private` / `no-store` = personal items: never on the shop's shelf
- purge = the dairy phones every shop: "throw out batch a1 now"
- versioned filename (`app.3f2a1c.css`) = new product code for the new recipe, so no shop
  can hand out the old one by mistake
- DNS-based routing / anycast = the directory that gives you your nearest shop's address /
  one helpline number that always rings the nearest shop

Instructions the origin can print on the sticker (Cache-Control) and what the shop reports
(cache status):

```
directive / status         plain meaning                                 consequence
------------------         -------------                                 -----------
max-age=300                fresh for 300 s in any cache                  edge and browser skip the origin for 5 min
s-maxage=86400             fresh for 1 day, shared caches only           CDN keeps it longer than browsers do
public                     any cache may store it                        even responses to logged-in requests
private                    only the user's own browser may store it      CDN must not keep a copy
no-cache                   may store, but ask origin before every use    always a revalidation (cheap 304s)
no-store                   nobody stores it, ever                        every request goes to origin
stale-while-revalidate=60  after expiry serve old copy up to 60 s        user never waits; refresh in background
immutable                  will never change at this URL                 browsers do not revalidate on reload

MISS                       no copy; fetched from origin                  slow path, then stored if allowed
HIT                        fresh copy served from the edge               fast path, origin not contacted
EXPIRED                    stale copy, origin sent a new full body       like a MISS, but the entry existed
REVALIDATED                stale copy, origin said 304 Not Modified      body reused, only headers travel
BYPASS                     a rule said "do not use the cache"            always goes to origin
```

🎬 **What the system does, step by step**

One cache entry at PoP Chennai over 10 minutes. The origin (Mumbai) answers
`/static/app.css` with `Cache-Control: public, max-age=300` and an ETag (batch number).
Status names are the ones nginx and several CDNs use; real CDNs also add the Age header.
This sequence (MISS, HIT, REVALIDATED, HIT, EXPIRED, HIT) was checked against nginx with
`proxy_cache_revalidate on`.

```
time   event                                          cache entry: key https://www.example.com/static/app.css
----   -----                                          -----------------------------------------------------
t=0    user A: GET /static/app.css                    (no entry)
         lookup -> nothing -> MISS
         edge -> origin: GET /static/app.css
         origin -> edge: 200, body v1, ETag "a1",     STORED: body v1, ETag "a1", fetched t=0,
           Cache-Control: public, max-age=300           fresh until t=300
         edge -> A: 200, x-cache-status: MISS
t=120  user B: GET                                    Age 120 < 300: fresh
         edge -> B: 200, x-cache-status: HIT,         origin not contacted
           age: 120
t=299  user C: GET -> HIT, age: 299                   last fresh second
t=300  (nobody asks; the clock moves)                 Age 300 is not < 300: STALE (body kept on disk)
t=310  user D: GET                                    stale: must check with origin
         edge -> origin: GET + If-None-Match: "a1"
         origin -> edge: 304 Not Modified, no body,   REFRESHED: same body v1, fetched t=310,
           Cache-Control: public, max-age=300           fresh until t=610
         edge -> D: 200 with body from disk,
           x-cache-status: REVALIDATED, age: 0
t=400  DEPLOY: origin app.css is now v2, ETag "b2"    edge still holds v1, fresh until t=610
t=450  user E: GET -> HIT, age: 140, body v1          OLD css served; origin not asked
t=610  (clock)                                        STALE again
t=620  user F: GET                                    stale: check with origin
         edge -> origin: GET + If-None-Match: "a1"
         origin -> edge: 200, body v2, ETag "b2"      REPLACED: body v2, ETag "b2", fetched t=620,
           (batch changed, so a full body)              fresh until t=920
         edge -> F: 200 body v2, x-cache-status: EXPIRED, age: 0
t=621  user G: GET -> HIT, age: 1, body v2            new css everywhere this PoP serves
```

Between the deploy at t=400 and t=620, every user of this PoP got the old CSS, and other PoPs
switch over at their own times. With a long max-age (say a day) that window is a day: this
is why changing files keep fixed names only with short max-age, and long-lived files get a
new versioned name on every deploy.

Without a versioned name, users would keep the old CSS until max-age runs out, and you could not
reach into their browsers to remove it.

## Learn

### What a CDN is
A CDN (Content Delivery Network) is a large set of caching reverse proxies, called **edge
servers**, grouped in **PoPs** (Points of Presence) in many cities. Users connect to a
nearby PoP instead of your **origin** (your own servers or storage bucket). Light in fibre
adds roughly 1 ms of round-trip time per 100 km, so a nearby PoP shortens every round trip:
the TCP and TLS handshakes as well as the download.

Worked example. A user in London, origin in Mumbai: about 7,200 km in a straight line, so
at least 72 ms round-trip time, and real fibre routes are longer. A new HTTPS connection
needs about 3 round trips before the first byte (TCP, TLS 1.3, request): at least 216 ms.
If a London PoP is 5 ms away and has the file, the same 3 round trips take about 15 ms. Even
on a MISS, the handshakes finish in London and only the PoP-to-origin fetch crosses the
world, usually over a connection the PoP already has open.

### How users reach the nearest edge
- **DNS-based**: you point `www.example.com` with a CNAME at a CDN hostname. The CDN's
  DNS servers answer with the IP of a PoP near the user's resolver (net-dns lesson).
- **Anycast**: the same IP is announced from every PoP with BGP, the internet's routing
  protocol. Routers deliver packets to the nearest announcing PoP in network terms. One IP,
  many places. Cloudflare is the best-known anycast CDN; many CDNs combine both methods.

### One request through a CDN, step by step
1. **DNS**: `www.example.com` is a CNAME to the CDN; the CDN's DNS returns a PoP address.
2. **Connect**: TCP and TLS finish at that PoP. The PoP holds a certificate for your name.
3. **Build the cache key** from the request: scheme, host, path, query, plus any headers
   named in the stored response's `Vary`.
4. **Is the request cacheable?** Usually only GET and HEAD, with no bypass rule (for example
   "bypass if a session cookie is present").
5. **Look up the key.** Not found: MISS, go to step 7.
6. **Found: is it fresh?** Fresh if its Age is below `s-maxage` (or `max-age`). Fresh: HIT,
   answer from disk or memory, done. Stale: revalidate with the origin using the stored
   ETag or Last-Modified.
7. **Ask upstream**: the origin shield if there is one, else the origin. The PoP usually
   reuses a warm connection for this.
8. **Is the response storable?** Not if it says `private` or `no-store`, or (on many CDNs and
   nginx) if it sets a cookie. Storable: save it under the key with its freshness time.
9. **Answer the user**, adding a cache status header and `Age`.

![flow](diagram-flow.d2)

### Hit, miss and the cache key
| Term | Meaning |
|---|---|
| HIT | Edge had a fresh copy and answered itself |
| MISS | Edge had no copy and fetched from the origin (then maybe stored it) |
| EXPIRED / stale | Copy exists but is too old; edge must refetch or revalidate |
| BYPASS | A rule said do not use the cache for this request |

The **cache key** decides when two requests are "the same". By default it is roughly
scheme + host + path + query string. `/app.css?v=2` and `/app.css` are different objects.
Tracking parameters such as `?utm_source=...` therefore split one file into many cache
entries unless you strip them from the key.

Every CDN names its debug header differently: `CF-Cache-Status` (Cloudflare), `X-Cache: Hit
from cloudfront` (CloudFront), `X-Cache` (Fastly). In the lab nginx reports
`$upstream_cache_status` in a header you add yourself.

### Cache-Control: the origin decides
The origin tells caches what to do with the `Cache-Control` response header (HTTP caching
is defined in RFC 9111):

| Directive | Meaning |
|---|---|
| `max-age=3600` | Fresh for 3600 s in any cache (browser or CDN) |
| `s-maxage=86400` | Overrides max-age for **shared** caches (CDNs, proxies) only |
| `public` | Any cache may store it |
| `private` | Only the user's browser may store it, never a shared cache |
| `no-store` | Nobody may store it at all |
| `no-cache` | May be stored, but must be **revalidated** with the origin before each use (it does not mean "do not cache") |
| `stale-while-revalidate=60` | After expiry, serve the stale copy for up to 60 s while refetching in the background |

The **Age** header, added by caches, says how many seconds ago the copy came from the
origin; the copy is fresh while Age is below max-age. (nginx does not add Age; real CDNs
do.) **Revalidation** is cheap: the edge sends `If-None-Match: "<etag>"` and the origin
answers `304 Not Modified` with no body if nothing changed.

Worked example, two caches with different lifetimes. The origin sends
`Cache-Control: public, max-age=60, s-maxage=86400` for `/index.html`. The CDN keeps it for a
day (s-maxage wins for shared caches); every browser rechecks after 60 s, and that recheck is
answered by the CDN, not the origin. To change the HTML before the day is over, you must
purge the CDN: a common trap.

Worked example, freshness arithmetic. Response headers `max-age=600` and `age: 540`: the copy
has 600 - 540 = 60 s of freshness left at this cache. A browser that stores it also gets
only 60 s, because it counts the Age it received.

What if the response has no Cache-Control and no Expires? RFC 9111 lets a cache guess a
lifetime ("heuristic freshness", for example a fraction of the time since Last-Modified).
nginx does not guess: it stores nothing unless the response gives an expiry or you set
`proxy_cache_valid`. CDNs differ, so always send an explicit Cache-Control.

### Vary
`Vary` tells caches which request headers change the response, so they keep one copy per
value. `Vary: Accept-Encoding` (gzip vs brotli) is normal; `Vary: Cookie` or
`Vary: User-Agent` splits the cache into thousands of copies and kills the hit rate.

### Read this output: response headers from a CDN
```
$ curl -sI https://www.example.com/static/app.3f2a1c.js
HTTP/2 200
cache-control: public, max-age=31536000, immutable
age: 5321
x-cache: HIT
```
- `HTTP/2 200`: the edge spoke HTTP/2 to you and the answer is a success.
- `cache-control: public, max-age=31536000, immutable`: one year of freshness (31,536,000 s);
  `immutable` tells browsers not to revalidate it even on reload.
- `age: 5321`: this copy arrived at the edge 5321 s (about 89 minutes) ago.
- `x-cache: HIT`: served from the edge; the origin was not contacted.

And the same request in the lab, where nginx is the origin and talks to itself:

```
$ curl -sI http://127.0.0.1:9000/static/app.css
HTTP/1.1 200 OK
Last-Modified: Mon, 21 Dec 2026 14:17:43 GMT
ETag: "6b293507-1e"
Cache-Control: public, max-age=5
$ curl -sI -H 'If-None-Match: "6b293507-1e"' http://127.0.0.1:9000/static/app.css
HTTP/1.1 304 Not Modified
ETag: "6b293507-1e"
```
- `Last-Modified` and `ETag` are the two validators. nginx builds its ETag for static files
  from the file's modification time and size in hex (`1e` = 30 bytes).
- The second request is exactly what an edge sends to revalidate. `304` with no body means
  "your copy is still right".

### Where nginx keeps the cache
With `proxy_cache_path /var/cache/nginx/edge levels=1:2 keys_zone=edge:10m inactive=24h`,
the cached `app.css` from the lab is the file
`/var/cache/nginx/edge/1/7c/157c72d54581b892c1a967ee6c1f87c1`:
- the file name is the MD5 hash of the cache key `http://127.0.0.1:9000/static/app.css`;
- `levels=1:2` makes two directory levels from the end of that hash: `1` (last character),
  then `7c` (the two before it), so no directory holds millions of files;
- `keys_zone=edge:10m` is shared memory for the keys and metadata;
- `inactive=24h` deletes entries nobody requested for 24 hours, even if still fresh.
Deleting that file is a crude purge of one URL.

### Invalidation: purges vs versioned filenames
After a deploy, the edge keeps serving the old file until it expires. Two fixes:
- **Purge** (invalidate): ask the CDN to drop a URL or tag. Works, but takes time to reach
  every PoP, can be rate-limited or billed, and does not touch copies already in browsers.
- **Versioned filenames**: build tools name files by content hash, `app.3f2a1c.js`. The
  HTML points to the new name, which is a new cache key, so it can never be stale. Give such
  files a very long max-age, and give the HTML itself a short one (or `no-cache`).
  This is the reliable pattern.

A safe deploy, step by step:
1. Build: assets get hashed names (`app.9d41e0.js`) and the HTML references them.
2. Upload the new assets to the origin first; old ones stay, so old HTML still works.
3. Switch the HTML (short max-age or `no-cache`).
4. Once each cached copy of the old HTML expires, users get the new HTML and fetch the new
   asset names: a MISS once per PoP, then HITs for a year.
5. Delete old assets only days later, after no cached HTML can point to them.

### What never to cache
Anything personal or authenticated: account pages, API responses with user data, responses
that set cookies. If a shared cache stores `/account` for user A, user B gets A's page.
This has happened in production (Steam in 2015 showed users other users' account pages
after a caching misconfiguration). Defences: origin sends `private` or `no-store` on such
responses, the CDN is set to bypass the cache for requests carrying a session cookie,
shared caches do not store responses to requests with an `Authorization` header unless the
response explicitly allows it, and you test all of this. nginx by default does not store
responses that carry `Set-Cookie` or `private`/`no-store`/`no-cache`.

### More than static files
- **TLS at the edge**: the handshake finishes at the nearby PoP; the PoP keeps warm,
  reused connections to the origin. This speeds up even uncacheable API calls (often
  called dynamic acceleration).
- **Origin shield**: an extra cache layer in one region in front of the origin, so a miss
  in 100 PoPs becomes one origin request.
- **DDoS absorption**: the attack is spread over huge, distributed capacity instead of
  hitting your servers.
- **WAF** (Web Application Firewall): rules at the edge that block malicious HTTP requests
  such as SQL injection or bad bots.

### Troubleshooting this layer
- **Symptom**: users see old JS or CSS after a deploy. **Command**:
  `curl -sI https://www.example.com/static/app.js` (twice). **You see**: `HIT`, a large
  `age`, `max-age=86400` on a fixed filename. **Meaning**: the edge copy is still fresh;
  purge now, move to versioned filenames for good.
- **Symptom**: the origin is overloaded although a CDN is in front. **Command**: repeat
  `curl -sI` and read the cache status. **You see**: always `MISS` or `BYPASS`. **Meaning**:
  the response is not storable (`private`, `no-store`, `Set-Cookie`, no expiry), or the cache
  key includes something that changes on every request (a random query string, a cookie).
- **Symptom**: hit rate dropped after a release. **Command**: compare response headers
  before and after. **You see**: a new `Vary: Cookie` or `Vary: User-Agent`. **Meaning**: one
  copy per cookie or browser; remove it or normalise the header.
- **Symptom**: user B saw user A's data. **Command**: `curl -sI` on the page with a session
  cookie. **You see**: `HIT` or `public`. **Meaning**: an emergency: purge, set
  `private, no-store` at the origin, add a bypass rule for session cookies.
- **Symptom**: "is it the CDN or the origin?" **Command**: request the origin directly
  (or with `curl --resolve www.example.com:443:<origin IP>`) and compare body and headers.
  **Meaning**: if the origin already has the new file, the stale copy is in a cache.

Common mistakes:
- Caching HTML for a day, so a deploy is invisible for a day.
- Reading `no-cache` as "do not store"; use `no-store` for that.
- Adding the full query string or cookies to the cache key by accident (hit rate drops),
  or leaving out something that changes the response (wrong content served).
- Forgetting the browser cache: a CDN purge does not clear copies already in browsers.

## Do it
Open the lab for this lesson. You will build a mini CDN in one container: an nginx origin
that sends Cache-Control headers and an nginx edge cache in front of it. You will see MISS
then HIT, prove personal pages are never cached, watch the edge serve a stale file after a
deploy, and fix it with a versioned filename and with a purge.

## Check yourself
Take the quiz. One question gives you response headers and asks what a CDN will do with
them; read each directive carefully.

## Interview angle
- How a request reaches the nearest PoP (DNS CNAME vs anycast) and what happens on a hit vs
  a miss.
- Cache-Control details: `no-cache` vs `no-store`, `private` vs `public`, `s-maxage`, Age,
  revalidation with ETag and 304.
- Invalidation strategy: versioned assets with long TTLs plus short-TTL HTML, and when you
  still need a purge.
- Safety: how you guarantee personal data is never cached, and how you would debug "users
  see old JS after deploy" with `curl -sI` and the CDN's cache status header.
- No-AI rounds: draw users, PoPs, shield and origin and walk a request through. AI-pair
  rounds: an assistant writes caching headers or CDN rules; you catch the cached personal
  endpoint or the wrong directive and say how you would test it.
