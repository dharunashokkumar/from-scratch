---
id: sd-storage-cdn
title: Object storage, uploads and CDNs
track: system-design
level: 2
minutes: 50
prerequisites: [sd-api-design, sd-caching, net-cdn]
skills: [block-file-object-storage, object-storage, presigned-urls, multipart-upload, cdn, http-cache-control, etag-revalidation, cache-invalidation]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every product has files: dish photos, profile pictures, invoices, videos, app
bundles. Two bad answers come up again and again in design rounds: "store the
photo in a BLOB column in Postgres" and "the upload goes through our API
servers". Both work for a demo and both fall over at TiffinBox's scale: the
database grows to terabytes, backups take hours, and API servers spend their
CPU and bandwidth copying bytes. The answer interviewers expect: files go in
**object storage** (S3 or the like), phones upload **directly** with a
**presigned URL**, a **queue** does the slow work (scan, thumbnails), and a
**CDN** serves the result from a city near the user. This lesson explains each
piece with numbers, and in the lab you build the URL signer and make a CDN
origin send the right caching headers.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** TiffinBox keeps every photo in one huge **central
godown (warehouse) in Mumbai**. Each box has a **label** like
`menus/7/dosa.jpg`; boxes are **sealed**: to change what is inside, you put a
new box on the shelf, you never open and edit an old one. The godown
almost never loses a box, because it keeps copies in several buildings. A
restaurant owner does not carry the photo through TiffinBox's **office** (the
API servers). The office gives them a **gate pass** that says "drop one box
labelled `menus/7/dosa.jpg`, before 12:15, signed by the office". The gate
guard checks the signature and the time, and accepts the box. A helper then
**checks the box and makes a small copy** (a thumbnail). Customers do not walk
to Mumbai either: **small shops in every neighbourhood** keep copies of the
popular boxes. Each copy has a note: "good for 1 year" or "ask the godown
before every use". If the shop asks "is my copy with sticker e1 still the
latest?", the godown can just say **"yes, unchanged"** without sending the
box again.

- central godown = **object storage** (S3, Google Cloud Storage, Cloudflare R2, MinIO)
- label on the box = the **key** (`menus/7/dosa.jpg`; the `/` is just a character)
- one godown = a **bucket**; sealed box = an **immutable object** (replace, never edit in place)
- copies in several buildings = **durability** (S3 Standard is designed for 99.999999999%, "11 nines")
- the office = the **API servers** (decide who may upload what; never carry the bytes)
- gate pass = a **presigned URL** (method + key + expiry, signed with a secret the godown also knows)
- helper who checks and makes a small copy = **async worker** fed by a **queue** (virus scan, thumbnail)
- neighbourhood shop = a **CDN edge**; the godown, seen from the shop = the **origin**
- "good for 1 year" note = `Cache-Control: max-age=31536000, immutable`; "ask first" = `no-cache`
- sticker e1 = an **ETag**; "yes, unchanged" = **304 Not Modified** (headers only, no body)

Three kinds of storage, and when each fits:

```
kind     looks like                        example (AWS)       who can use it           fits
-------  --------------------------------  ------------------  -----------------------  ---------------------------------------
block    a raw disk: numbered blocks        EBS volume          one server at a time*    database files, the OS disk
file     folders and files, POSIX, locks   EFS (NFS)            many servers mount it    shared config, legacy apps that need a path
object   key -> whole object, over HTTPS   S3 bucket            anyone with permission   photos, videos, backups, logs, static sites

* io1/io2 volumes can multi-attach to a few servers, but the filesystem must be built for it.
```

🎬 **What the system does, step by step.** Ravi's restaurant 7 uploads a dosa
photo, then customers in Bengaluru view it. The bucket is in Mumbai; the CDN
edge is in Bengaluru (about 25 ms round trip to Mumbai).

```
time      event                                    state after it                                            result
--------  ---------------------------------------  --------------------------------------------------------  ------------------------------
12:00:00  app asks API for an upload URL           API signs "PUT\n/menus/7/dosa.jpg\n12:15:00" with secret   URL: ...dosa.jpg?expires=12:15&sig=9c1f..
                                                   bucket: {}  (no bytes have moved yet)
12:00:05  phone PUTs 2 MB to that URL              storage recomputes sig: match; 12:00 < 12:15: accept       200; API servers carried 0 bytes
                                                   bucket: {menus/7/dosa.jpg 2 MB}
12:00:06  bucket sends "object created" event      queue: [menus/7/dosa.jpg]
12:00:09  worker: virus scan ok, makes thumbnail   bucket: {menus/7/dosa.jpg 2 MB, thumbs/7/dosa.a41c.jpg 40 KB}  DB row: photo = thumbs/7/dosa.a41c.jpg
                                                   queue: []
12:01:00  user A GET thumbs/7/dosa.a41c.jpg        edge BLR: miss -> fetch from Mumbai -> keep 1 year          40 KB from origin
                                                   edge: {dosa.a41c.jpg}   requests 1, origin fetches 1
12:01:02  user B GET same thumb                    edge: hit                                                  0 KB from origin; requests 2, fetches 1
12:01:03  user C GET same thumb                    edge: hit                                                  0 KB from origin; requests 3, fetches 1
12:02:00  user A GET /index.html                   edge: miss -> origin answers 200, ETag "e1", no-cache      6 KB from origin; requests 4, fetches 2
                                                   edge: {dosa.a41c.jpg, index.html e1}
12:03:00  user B GET /index.html                   no-cache: edge asks origin "If-None-Match: e1"              origin 304, 0 body bytes; requests 5, fetches 3
                                                   edge serves its own copy of index.html
12:20:00  someone replays the 12:00 upload URL     storage: 12:20 >= 12:15: expired                            403; bucket unchanged
12:20:30  someone edits the path to /menus/8/...   storage recomputes sig over the new path: no match          403; bucket unchanged
```

Edge totals: 5 requests, 3 trips to the origin, only 46 KB of bodies sent by
the origin (40 KB + 6 KB), and the 2 MB upload never touched an API server.

What if Ravi uploads a new photo under the same name `dosa.a41c.jpg` with the
1-year `max-age`? Every edge that already holds the old photo keeps showing it
for up to a year unless someone purges that path, and browsers that cached it
keep the old photo even after the purge.

## Learn

### 1. Block, file and object storage

| | Block (EBS) | File (EFS, NFS) | Object (S3) |
|---|---|---|---|
| Unit | 512 B / 4 KB blocks on a volume | files in folders | whole objects under keys |
| Access | a disk attached to a server | mount over the network, POSIX | HTTPS API: PUT, GET, DELETE, LIST |
| Change part of it | yes, any block | yes, any byte range | no: write a new object |
| Shared by servers | normally no | yes | yes, by anyone you allow |
| Latency (rough) | sub-ms to a few ms | a few ms | tens to a couple of hundred ms for the first byte |
| Size limit | one volume (up to tens of TB) | grows on demand | practically unlimited per bucket |
| Price per GB | middle | highest | lowest |

Postgres keeps its data files on **block** storage. Photos, invoices and
backups go to **object** storage. **File** storage is for apps that insist on
a shared folder.

### 2. How object storage behaves

1. **Bucket + key.** `s3://tiffinbox-media/menus/7/dosa.jpg`: bucket
   `tiffinbox-media`, key `menus/7/dosa.jpg`. There are no real folders;
   `LIST` with a prefix `menus/7/` just filters keys.
2. **Whole objects.** You PUT the full object and GET it (or a byte range of
   it). To change it you write a new object. Turn on **versioning** and the
   old one is kept as an older version, which also protects against an
   accidental delete.
3. **Durability.** S3 Standard is *designed* for 99.999999999% durability per
   year by storing copies across several data centres (Availability Zones).
   AWS's own way to say it: store 10,000,000 objects and you can expect to
   lose one about every 10,000 years. That is a design target, not a promise
   against your own `DELETE` bug, which is why versioning and backups still
   matter.
4. **Consistency.** Since December 2020, S3 gives strong read-after-write
   consistency: after a successful PUT (new or overwrite), the next GET and
   LIST see it. Older articles that warn about "eventual consistency" on S3
   are out of date.
5. **Storage classes and lifecycle.** Hot objects live in Standard. A
   lifecycle rule moves them by age: for example invoices to an Infrequent
   Access class after 30 days and to Glacier (archive) after 1 year, and
   deletes raw uploads after 7 days once thumbnails exist. Colder classes cost
   less per GB stored but charge per retrieval and, for archive classes, may
   take minutes to hours to read back.

### 3. Never store files in the database

Worked example (estimate): 50,000 restaurants x 40 dish photos x 2 MB =
`4,000,000 MB = 4 TB`.

1. In Postgres, 4 TB of photos makes every backup, restore, and new replica
   copy 4 TB. A replica that would take 10 minutes to build now takes hours.
2. Photo reads fill the database's memory (buffer cache) and push out the hot
   order rows, so queries get slower.
3. Every photo view costs a database connection and query.

Instead: the file goes to object storage, and the database row keeps only the
key and facts about it: `photo_key = 'thumbs/7/dosa.a41c.jpg', bytes = 40960,
content_type = 'image/jpeg', status = 'ready'`. A row of about 100 bytes
instead of 2 MB.

### 4. The upload flow, step by step

1. App calls `POST /v1/uploads {restaurant_id: 7, file_name: "dosa.jpg",
   content_type: "image/jpeg", bytes: 2097152}`.
2. The API checks the user may edit restaurant 7, checks type and size (for
   example images only, at most 10 MB), picks the key itself (never trusts
   the client's file name as a key), and writes a row `status = 'pending'`.
3. The API returns a **presigned PUT URL** valid for 15 minutes. It is signed
   with HMAC over (method, key, expiry, and in real S3 SigV4 more fields, like
   the date and any required headers). For AWS SigV4, the longest allowed
   expiry is 7 days; keep yours short.
4. The phone PUTs the bytes straight to storage. The API servers carry
   nothing.
5. Storage emits an "object created" event to a **queue**. A worker scans it
   for viruses, strips location data (EXIF), makes thumbnails, and sets
   `status = 'ready'`. If the scan fails, it deletes the object and marks the
   row `rejected`.
6. Until then, the app shows "processing". Never show a file the worker has
   not checked.

For big files (videos, menu PDFs of 500 MB) use **multipart upload**: S3
takes at most 5 GB in a single PUT and recommends multipart from about 100 MB.
The file is cut into parts (each at least 5 MB except the last, at most 10,000
parts), uploaded in parallel, and joined by a final "complete" call. If part
37 fails on a weak network, only part 37 is sent again. Set a lifecycle rule
that aborts incomplete multipart uploads after a few days, or the abandoned
parts keep costing money.

For private downloads (invoices), the API makes a **presigned GET** URL that
expires in a few minutes.

### 5. What a CDN is

A **CDN** (content delivery network: Cloudflare, Akamai, CloudFront, Fastly)
is a set of servers called **edges** in many cities. Users talk to the
nearest edge. The edge serves from its cache, or on a miss fetches from your
**origin** (the bucket or your web servers) and keeps a copy.

Why it is worth it, in numbers (round trips are typical, not guaranteed):
1. A user in Bengaluru fetching from an origin in Mumbai pays about 20-30 ms
   per round trip; from a US origin about 200-250 ms. A new connection needs
   about 3 round trips before the first byte arrives (TCP handshake, TLS 1.3
   handshake, then the request), so a US origin costs 600-750 ms before any
   data shows up.
2. An edge in Bengaluru is a few ms away. Connections from the edge to the
   origin are kept open and reused.
3. The origin sees only misses. At a 95% hit ratio it serves 1 request in 20.

### 6. Cache key and TTL

The **cache key** decides when two requests are "the same file". By default
it is the host + path (+ query string). Keep it small: if you add cookies,
every user gets a private copy and the hit ratio falls to almost zero. If you
add a tracking query string (`?utm_source=...`), every campaign makes a new
copy.

The **TTL** comes from the origin's `Cache-Control` header:

| Header value | Meaning | Use for |
|---|---|---|
| `public, max-age=31536000, immutable` | anyone may cache for 1 year, never revalidate | files with a content hash in the name |
| `max-age=300` | fresh for 5 minutes, then revalidate | a menu JSON that may lag a little |
| `s-maxage=60` | shared caches (CDN) use 60 s; browsers use max-age | HTML from the CDN |
| `no-cache` | may store, but must ask the origin before every use | `index.html`, anything that must be current |
| `no-store` | never store anywhere | OTPs, account pages, payment pages |
| `private` | only the user's browser, not the CDN | a user's own profile JSON |

`no-cache` does NOT mean "do not cache"; that is `no-store`. This is a
classic interview trap.

### 7. Revalidation with ETag and 304

1. The origin sends `ETag: "e1"` (a fingerprint of the content, often a hash).
2. When the cached copy must be checked, the edge or browser sends
   `If-None-Match: "e1"`.
3. Unchanged: the origin answers `304 Not Modified` with headers and **no
   body**. A 200 KB file costs a few hundred bytes.
4. Changed: `200` with the new body and `ETag: "e2"`.

`Last-Modified` with `If-Modified-Since` does the same with a timestamp, but
only to one-second precision, so ETags are safer.

### 8. Invalidation and versioned file names

You changed `app.js`. Edges hold the old one until its TTL ends. Two ways out:
1. **Invalidation (purge)**: tell the CDN to drop paths. It takes seconds to
   minutes to reach every edge, providers limit or charge for it, and browsers
   that already cached the file are not touched at all.
2. **Versioned (hashed) file names**: the build puts a content hash in the
   name: `app.3f9a1c7e.js`. A new build makes `app.8d21b4c0.js`, and
   `index.html` (served with `no-cache`) points to the new name. Old and new
   never clash, so hashed files can be cached for a year, and you almost never
   purge. This is the standard answer.

Same for photos: a new dosa photo gets a new key (`dosa.b77e.jpg`), and the
database row points to it.

### 9. Origin shield, hit ratio and money

With 200 edges, one new file can cause 200 misses, one per edge. An **origin
shield** is one extra cache layer (say in Mumbai) that all edges ask first, so
the origin sees about one miss per file instead of 200.

Worked example (the lab's numbers; prices are assumptions for the exercise):
1. 30 million photo views a day x 200 KB x 30 days =
   `180,000,000,000 KB = 180 TB` a month.
2. Without a CDN the origin sends all 180 TB = 180,000 GB. At $0.09 per GB:
   `180,000 x 0.09 = $16,200` a month.
3. With a CDN at a 95% hit ratio, the origin sends 5%: `9 TB = 9,000 GB`, so
   `9,000 x 0.09 = $810`. The CDN charges for delivering all 180 TB, at an
   assumed $0.02 per GB: `180,000 x 0.02 = $3,600`. Total `$4,410`, about a
   quarter of the bill.
4. Origin load: `30,000,000 / 86,400 = 347` requests per second on average;
   at 95%, only `17.4` reach the origin.
5. Each extra point of hit ratio matters: at 99% the origin sends 1.8 TB.

| Choice | Hit ratio | Freshness | Cost |
|---|---|---|---|
| Long TTL + hashed names | very high | perfect (new name = new file) | lowest |
| Short TTL (60 s) | lower | at most 60 s stale | more origin traffic |
| `no-cache` + ETag | every use asks the origin, but 304s are tiny | always fresh | many small origin requests |
| No CDN | 0% | always fresh | highest egress, slowest for far users |

### 10. How to talk about storage and CDNs in a design round

When files appear in the design, say:
1. Files in object storage, key in the database, never bytes in the DB.
2. Upload: presigned PUT URL from the API (short expiry, key chosen by the
   server, size and type limits), multipart for big files.
3. A queue and workers for scan, thumbnails and transcoding; status
   `pending -> ready`.
4. A CDN in front, with hashed or versioned names and long TTLs, `no-cache`
   plus ETag for HTML, `private` or presigned GET for private files.
5. The numbers: monthly TB, hit ratio, origin requests per second and egress
   savings.
6. Failure: if the CDN has an outage, the origin must survive the full
   traffic for a while (or a second CDN), and if the scan worker is behind,
   uploads wait in `pending` but nothing unsafe is shown.

## Do it
Open the lab: you write `sign()` and `verify()` for presigned URLs with
HMAC-SHA256 and test them against expired, tampered and wrong-method URLs; then
you make a small static file server (the CDN origin) send `Cache-Control` for
hashed assets and HTML, add ETags with `304 Not Modified`, and finish with the
CDN egress arithmetic.

## Check yourself
Take the quiz: block vs file vs object, why not BLOBs in Postgres, what a
presigned URL signs, `no-cache` vs `no-store`, ETag and 304, versioned file
names, and hit-ratio arithmetic.

## Interview angle
The strong answer has three moves: the phone uploads straight to object
storage with a short-lived presigned URL, a queue does the slow checks, and a
CDN with versioned file names serves the result. Then give the numbers: TB per
month, the hit ratio and what it saves in origin traffic and money.
