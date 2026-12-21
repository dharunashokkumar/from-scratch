# Interview questions: CDNs and HTTP caching

### Q: What is a CDN and how does a user's request end up at a nearby server?
**Mode:** no-ai

A CDN is a network of caching reverse proxies in many cities, called points of presence.
Users connect to a nearby PoP, which serves cached content directly or fetches it from my
origin once and keeps it. There are two ways to steer users. With DNS-based steering I
CNAME my hostname to the CDN, and the CDN's authoritative DNS returns the IP of a PoP close
to the user's resolver. With anycast, every PoP announces the same IP prefix over BGP, and
internet routing delivers the packets to the topologically nearest PoP; that also spreads a
DDoS attack across all PoPs. Many CDNs combine both. Besides caching, the PoP terminates
TLS close to the user and reuses warm connections to the origin, so even uncacheable API
calls get faster. I can check what I got with `dig www.example.com` (CNAME to the CDN) and
`curl -sI` to see the cache status header.

**Follow-ups:**
- Why is anycast mostly fine for TCP even though routes can change? : Routes are usually stable for the life of a connection; CDNs engineer for this and handle the rare reset.
- Downside of DNS-based steering? : It locates the resolver, not the user, so a user on a distant public resolver can get a far PoP (EDNS Client Subnet helps).

### Q: Explain no-cache, no-store, private, public, max-age and s-maxage.
**Mode:** no-ai

They are Cache-Control response directives. max-age=N means the response is fresh for N
seconds in any cache; s-maxage=N overrides that for shared caches like CDNs, so I can say
"browser 60 seconds, CDN one hour". public allows any cache to store it; private allows only
the user's own browser, never a CDN or proxy, which is what personalised pages need.
no-store means nobody stores it at all, for sensitive data. no-cache is the confusing one:
caches may store it, but must revalidate with the origin before each use, typically with
If-None-Match and an ETag, getting a cheap 304 if nothing changed. So no-cache is about
freshness, no-store is about storage. Caches report how old a copy is in the Age header;
fresh means Age below the max-age.

**Follow-ups:**
- What does stale-while-revalidate do? : Lets a cache serve a stale copy for a short window while it refreshes in the background, hiding origin latency.
- What does Vary do? : Adds request headers to the cache key; Vary: Accept-Encoding is fine, Vary: Cookie destroys the hit rate.

### Q: After a deploy, some users still get the old JavaScript. How do you debug it and fix it for good?
**Mode:** no-ai

First I confirm where the old file comes from: `curl -sI https://www.example.com/app.js` and
look at the CDN status header (X-Cache or CF-Cache-Status), Age and Cache-Control, and
compare with the origin directly. If the edge shows HIT with a large Age and a long max-age,
the CDN is doing exactly what we told it. It can also be the browser cache, so I check with a
fresh profile. The short-term fix is a purge of that path. The long-term fix is content-hashed
filenames: the build emits app.3f2a1c.js, served with a one-year max-age and immutable, while
the HTML that references it has a short max-age or no-cache. Every deploy then changes the
URL, which is a new cache key, so stale assets are impossible and purges become rare.

**Follow-ups:**
- Why not just set max-age=0 everywhere? : Every request then goes back to the origin (at least a revalidation), losing most of the CDN's latency and offload benefit.
- What about a query string like app.js?v=42? : It works if the CDN includes the query in the cache key, but hashed filenames are more reliable across CDNs and proxies.

### Q: An assistant generated these response headers for our endpoints. Review them.
**Mode:** ai-pair

```
# GET /static/logo.3f2a1c.png
Cache-Control: no-cache

# GET /api/me   (returns the logged-in user's profile)
Cache-Control: public, max-age=300

# GET /index.html
Cache-Control: public, max-age=86400
```

`/api/me` is the dangerous one: public with max-age=300 lets the CDN store one user's
profile and serve it to everyone who requests /api/me for five minutes. It must be
`private, no-store` (or at least private), and the CDN should bypass cache for requests
with a session cookie or Authorization header. The other two are backwards. The hashed logo
never changes, so it should be `public, max-age=31536000, immutable`; no-cache forces a
revalidation on every use for no reason. index.html changes on every deploy, so one day of
caching hides deploys; it should be short, like `max-age=60` or `no-cache`. To verify, I
would request /api/me twice with two different session cookies through the CDN and confirm
the cache status is never HIT and each user gets their own data.

**Follow-ups:**
- Which CDN log field would you alert on? : Any HIT on paths under /api or /account.

### Q: What is an origin shield and when would you enable it?
**Mode:** no-ai

An origin shield is one extra caching layer, usually a single PoP or region chosen close to
the origin, that every edge PoP goes through on a miss. Without it, a new or purged object
can cause a miss in every PoP at once, so the origin gets one request per PoP; with it, the
shield collapses those into one origin fetch and keeps a warm copy. I enable it when the
origin is small or expensive (a single server, a bucket with egress cost, an app that renders
slowly), when there are many PoPs, or before a big launch or purge. The cost is an extra hop
on misses and often an extra charge.

**Follow-ups:**
- What else protects the origin? : Request coalescing at the edge, stale-if-error / stale-while-revalidate, and rate limiting or a WAF at the edge.

### Q: What is the difference between a CDN and a load balancer? (campus round)
**Mode:** no-ai

A load balancer sits in front of my servers in one location or region and spreads requests
across healthy backends for scale and availability; every request still reaches one of my
servers. A CDN is a globally distributed set of caches in many cities; it answers many
requests itself from cache, close to the user, and only sends misses to my origin, which may
itself sit behind a load balancer. So a CDN reduces latency and origin load for cacheable
content and absorbs attacks at the edge, while a load balancer distributes the load that
does reach my servers. Big sites use both: users, then CDN, then load balancer, then app servers.

**Follow-ups:**
- Can a CDN help with dynamic, uncacheable APIs? : Yes, by terminating TLS near the user and reusing optimised connections to the origin, plus WAF and DDoS protection.
