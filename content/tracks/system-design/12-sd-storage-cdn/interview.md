### Q: Design photo upload and display for TiffinBox's restaurant menus.
**Mode:** no-ai

1. Storage: one bucket (`tiffinbox-media`, Mumbai region) with versioning; keys chosen by the server (`menus/{restaurant_id}/{uuid}.jpg`). Postgres holds only `photo_key, bytes, content_type, status`.
2. Upload: `POST /v1/uploads` checks the user owns the restaurant, type image/*, size at most 10 MB, writes a `pending` row, and returns a presigned PUT URL valid 15 minutes. The phone uploads directly; API servers carry no bytes.
3. Processing: the bucket's object-created event goes to a queue. Workers scan for viruses, strip EXIF location, make 3 thumbnail sizes with hashed names, set `status = ready`. Failed scans delete the object and set `rejected`. A dead-letter queue catches jobs that keep failing.
4. Display: a CDN in front of the bucket. Thumbnails are immutable with hashed names: `Cache-Control: public, max-age=31536000, immutable`. A new photo gets a new key, so no purge is needed.
5. Numbers (estimate): 50,000 restaurants x 40 photos x 2 MB = 4 TB of originals; 30 million thumbnail views a day x 200 KB = 180 TB a month; at a 95% hit ratio the origin sends 9 TB and sees about 17 requests per second.
6. Lifecycle: delete originals that never became `ready` after 1 day; abort incomplete multipart uploads after 3 days.

**Follow-ups:**
- How does the phone know the photo is ready? (Poll `GET /v1/uploads/{id}` or get a push; the app shows "processing" until then.)
- What if the CDN has an outage? (Fail over to a second CDN or straight to the origin with rate limits; the origin must be sized for some of that traffic.)
- Why does the server pick the key? (A client-chosen key can overwrite another restaurant's file or use path tricks.)

### Q: Explain Cache-Control, ETag and 304. How would you cache index.html, app bundles and a user's profile?
**Mode:** no-ai

`Cache-Control` tells browsers and CDNs whether they may keep a copy and for how long. `ETag` is a fingerprint of the content; with `If-None-Match` the cache asks "still e1?" and gets `304 Not Modified` with no body if so.
- App bundles with a content hash in the name: `public, max-age=31536000, immutable`. New build = new names.
- `index.html`: `no-cache` (store but revalidate every time) plus an ETag. Every visit costs a tiny 304 until a deploy, and then users get the new HTML pointing at the new bundles at once.
- A user's profile JSON: `private, no-cache` or `no-store` for sensitive data, so no shared CDN copy is ever served to another user.
- Menu JSON that may lag a little: `max-age=60` at the CDN (`s-maxage=60`), with ETags.

**Follow-ups:**
- Difference between no-cache and no-store? (no-cache stores and revalidates; no-store never stores.)
- Why prefer ETag over Last-Modified? (Last-Modified has one-second precision and changes when a file is rewritten with the same content.)

### Q: Your CDN hit ratio dropped from 95% to 60% after a release. How do you find out why?
**Mode:** no-ai

1. Confirm and scope: CDN dashboard by path and by edge. Is it all content or one prefix (`/assets/`, `/thumbs/`)? Origin requests per second jumped about 8x (from 5% to 40% of traffic), so watch the origin's load first and rate-limit it if needed.
2. Check the cache key: did the release add a query string (`?v=` with a timestamp, a tracking parameter), a `Vary: Cookie` or `Vary: User-Agent` header, or a cookie forwarded to the origin? Any of those splits one file into thousands of cache entries.
3. Check headers on a sample with `curl -I`: did `Cache-Control` change to `no-store` or `private`, or did a `Set-Cookie` appear on static files (many CDNs do not cache responses that set cookies)?
4. Check names: did the build stop hashing file names, so a purge is now needed every deploy?
5. Fix, then watch hit ratio and origin egress recover; add an alert on hit ratio below 90%.

**Follow-ups:**
- What does an origin shield change? (All edges ask one cache layer first, so a cold file causes about one origin fetch instead of one per edge.)
- How do you measure hit ratio cheaply? (CDN logs or its cache-status header such as HIT, MISS, REVALIDATED on each response.)

### Q: An AI assistant wrote this presigned URL verifier for TiffinBox's storage gateway. Review it.
**Mode:** ai-pair

```python
def verify(method, url, now, secret):
    q = parse_qs(urlsplit(url).query)
    expires, sig = q["expires"][0], q["sig"][0]
    msg = urlsplit(url).path + "\n" + expires
    good = hashlib.sha256((secret + msg).encode()).hexdigest()
    if sig == good and now < int(expires) + 3600:
        return True
    return False
```

Flaws:
1. The method is not signed: a GET (download) URL can be used for a PUT and overwrite the object. Sign `METHOD\nPATH\nEXPIRES`.
2. `sha256(secret + msg)` is not a MAC. With SHA-256 this "secret prefix" construction is open to length-extension attacks: someone can append data and compute a valid hash without the secret. Use `hmac.new(secret, msg, sha256)`.
3. `==` on signatures leaks timing; use `hmac.compare_digest`.
4. `+ 3600` silently extends every URL by an hour of "grace": a 15-minute URL lives 75 minutes.
5. Missing `expires` or `sig`, or a non-number expiry, raises `KeyError` / `ValueError` instead of returning False, which becomes a 500 that callers may retry.
6. The host is not checked, so a URL made for one bucket or service is accepted by another that shares the secret.

Fix: the lab's version (HMAC over method, path and expiry, `now >= expires` rejects, `compare_digest`, all parsing inside try/except returning False). I verify with fixed-time tests: valid URL at T0 passes; at `expires` and an hour later fails; changed path, pushed expiry, changed or missing sig, wrong method and wrong secret all fail and none raises.

**Follow-ups:**
- Why not just make the bucket public and skip signing? (Anyone could upload anything or overwrite photos; presigning limits one method, one key, a short time.)
- How do you rotate the secret? (Accept the old and new keys for one max-expiry window, sign only with the new one, then drop the old.)
