---
id: net-tls
title: "TLS: encryption, certificates and the chain of trust"
track: networking
level: 2
minutes: 75
prerequisites: [net-http1]
skills: [tls-handshake, x509-certificates, chain-of-trust, sni, acme, mtls, openssl, curl]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every HTTPS request runs over TLS, and certificate problems are among the most common
causes of outages: a certificate expires at 3 a.m., a new server forgets to send its
intermediate certificate, or a hostname is missing from the certificate. As a backend,
DevOps or SRE engineer you will read `curl: (60) SSL certificate problem` errors, renew
certificates, and decide where TLS ends (load balancer or app). This lesson gives you the
model to debug all of that.

## Picture
![diagram](diagram.d2)

Read it top to bottom. One round trip of plaintext hellos sets up shared keys; everything
in `{curly braces}` after ServerHello is encrypted. The client sends its first request
right after its own Finished, so TLS 1.3 costs one round trip on top of TCP.

## 💡 Understand it simply

🏠 **Real-life picture.** You want to talk privately with the manager of your bank branch,
but the only way is to pass postcards through a crowded post office where every clerk can
read every postcard. So, on postcards everyone can read, the two of you first agree on a
secret lock combination in a clever way that onlookers cannot copy. Then the manager shows an
ID card stamped by the regional office, whose stamp is vouched for by head office, and you
carry a small list of head-office stamps you trust in your wallet. The manager also signs your
conversation with a personal seal that matches the ID card, which proves they are the card's
owner and not someone with a photocopy. From then on every message travels in a locked box,
and when you finish, you both forget the combination.

- TLS = the whole routine for turning readable postcards into locked boxes
- client (browser, curl) = you
- server (app.example.com) = the bank manager
- routers, Wi-Fi, ISP on the path = post office clerks who can read postcards
- ClientHello / ServerHello = the first two postcards, readable by everyone
- ECDHE key share = the clever "mix your secret into a public sample" trick: both sides end up
  with the same combination, onlookers only saw the mixed samples
- session (traffic) keys = the lock combination used for the rest of the talk
- certificate = the manager's ID card (name, photo = public key, stamp = issuer's signature)
- intermediate CA = the regional office that stamped the ID card
- root CA = head office; its stamp is on the list in your wallet
- trust store (`/etc/ssl/certs`) = that list of trusted head-office stamps in your wallet
- CertificateVerify = the manager sealing this conversation with the private seal matching the
  card: proof they own the card, not just a copy of it
- Finished = both read back a summary of everything said so far; any change shows up
- SNI = "for: the app.example.com manager" written on the outside of the first postcard, so the
  front desk fetches the right manager (everyone can read it)
- forward secrecy = burning the combination after the talk: a stolen seal next year cannot
  open boxes recorded today

Ways the talk can start:

```
variant                 plain meaning                                consequence
-------                 -------------                                -----------
TLS 1.3 full            hellos, then ID card + seal, then talk       1 round trip before data; cert is encrypted
TLS 1.3 + HRR           server asks: "use another mixing recipe"     HelloRetryRequest adds 1 more round trip
TLS 1.3 resumption      "we met before": show a ticket from last     no cert sent, still 1 round trip, less CPU
                        time instead of the ID card
TLS 1.3 0-RTT           ticket + first request in the first postcard 0 extra round trips, but the request can be
                                                                     replayed: only for safe GETs
TLS 1.2 full            older routine, more postcards                2 round trips; cert travels readable
mTLS                    the bank also checks YOUR ID card            server sends CertificateRequest; client
                                                                     sends its own cert + signature
```

🎬 **What the system does, step by step**

Trace 1: one TLS 1.3 handshake. Laptop 192.168.1.20 opens https://app.example.com
(203.0.113.10). Round-trip time 40 ms (20 ms each way). C = client, S = server.

```
time / event                              what each side knows or has computed after it
------------                              ----------------------------------------------
t=0     SYN, t=40 SYN-ACK arrives         TCP 192.168.1.20:51514 <-> 203.0.113.10:443 open
C: prepare                                C: client_random Rc (32 bytes), X25519 secret a,
                                             public A = a*G. S: nothing yet.
t=40    C -> S  ClientHello (readable)    sends Rc, supported_versions [TLS 1.3],
                                             suites [AES_128_GCM_SHA256, AES_256_GCM_SHA384,
                                             CHACHA20_POLY1305_SHA256], groups [x25519, P-256],
                                             key_share x25519 = A, SNI app.example.com,
                                             ALPN [h2, http/1.1]
t=60    S receives it                     S: knows Rc, A, wanted name, C's options
S: choose                                 S: cert for app.example.com (picked by SNI),
                                             suite AES_128_GCM_SHA256, group x25519, ALPN h2;
                                             makes server_random Rs, secret b, public B = b*G
S: compute                                S: shared = X25519(b, A)
                                             handshake keys = HKDF(shared, hash(CH + SH))
        S -> C  ServerHello (readable)    sends Rs, chosen suite, key_share x25519 = B
        S -> C  {EncryptedExtensions}     ALPN = h2        (locked with server hs key)
        S -> C  {Certificate}             [0] app.example.com  [1] Example Intermediate CA
        S -> C  {CertificateVerify}       ECDSA signature by the leaf PRIVATE key over
                                             hash(ClientHello .. Certificate)
        S -> C  {Finished}                HMAC over hash(ClientHello .. CertificateVerify)
                                          S: also derives application keys now
t=80    C receives the whole flight
C: compute                                C: shared = X25519(a, B) = same value as S
                                             -> same handshake keys; decrypts the flight
C: check chain + name                     chain ends at a trusted root, SAN matches (trace 2)
C: check CertificateVerify                signature valid with leaf PUBLIC key -> S owns key
C: check server Finished                  HMAC matches -> no message was changed on the way
                                          C: derives the same application keys
t=80    C -> S  {Finished}                locked with client hs key
        C -> S  [GET / HTTP/2]            locked with client app key, same flight, no wait
t=100   S checks client Finished          OK: both sides ESTABLISHED; a and b are erased
        S -> C  [NewSessionTicket] x2     C stores tickets for a later resumption
        S -> C  [HTTP/2 200 + body]       arrives at C at t=120 ms (3 round trips in total)
Wi-Fi eavesdropper has seen               IPs, ports, sizes, timing, Rc, Rs, A, B, SNI.
                                          Without a or b it cannot compute "shared".
```

Trace 2: how the client checks the certificate chain it received (step "check chain"
above). Date today: 2026-12-21.

```
step                                      state after it
----                                      --------------
received in Certificate message           [0] subject CN=app.example.com
                                              issuer  CN=Example Intermediate CA
                                              SAN DNS:app.example.com, DNS:www.app.example.com
                                              valid 2026-11-01 .. 2027-01-30, CA:FALSE,
                                              extendedKeyUsage serverAuth
                                          [1] subject CN=Example Intermediate CA
                                              issuer  CN=Example Root CA
                                              valid 2024-03-01 .. 2029-03-01, CA:TRUE, pathlen:0
1  who signed [0]?                        issuer name "Example Intermediate CA"
     search certs the server sent         found [1]: its subject matches (key IDs match too)
2  who signed [1]?                        issuer name "Example Root CA"
     search certs the server sent         not there (normal: servers do not send the root)
     search trust store /etc/ssl/certs    found "Example Root CA", self-signed (subject = issuer)
                                          path = [0] -> [1] -> root. A trusted root: stop climbing
3  signature on [1] with root public key  valid: the root really signed the intermediate
4  signature on [0] with [1] public key   valid: the intermediate really signed the leaf
5  dates against now                      root OK, [1] OK, [0] OK (expires in 40 days)
6  may each issuer sign certificates?     root CA:TRUE; [1] CA:TRUE + keyCertSign,
                                              pathlen:0 = no further CA below it; [0] is a leaf: OK
7  may [0] be used by a TLS server?       extendedKeyUsage serverAuth: OK
8  name: user typed app.example.com       SAN contains DNS:app.example.com: match (CN ignored)
9  CertificateVerify (from trace 1)       valid with [0]'s public key: server holds the key
RESULT                                    trusted. openssl: "Verify return code: 0 (ok)"

Same server, misconfigured to send only [0]:
1' who signed [0]? "Example Intermediate CA"
     search certs the server sent         nothing but [0]
     search trust store                   no such subject (stores hold roots, not this one)
                                          STOP: error 20 "unable to get local issuer certificate"
                                          openssl s_client ends with code 21
                                          "unable to verify the first certificate"
```

If nginx points `ssl_certificate` at the leaf-only `cert.pem` instead of `fullchain.pem`,
step 1 finds nothing: Chrome may quietly fetch the intermediate and load the page, but curl,
Python and Java stop with "unable to get local issuer certificate".

## Learn

### What TLS gives you
TLS (Transport Layer Security, current version 1.3, RFC 8446) sits between TCP and HTTP.
HTTP over TLS is HTTPS. It gives three things:

| Property | Meaning | What breaks without it |
|---|---|---|
| Confidentiality | Nobody on the path can read the data | Wi-Fi sniffers read passwords |
| Integrity | Nobody can change the data unnoticed | An ISP injects ads into pages |
| Server authentication | You talk to the real `example.com`, not an impostor | A fake server steals logins |

TLS does not hide which IP you talk to, and the server name is visible too (see SNI below).

### Where TLS sits in one HTTPS request
When you run `curl https://app.example.com/`, these happen in order:

1. **DNS**: `app.example.com` resolves to `203.0.113.10`.
2. **TCP handshake**: SYN, SYN-ACK, ACK to port 443. One round trip. No crypto yet.
3. **TLS handshake**: hellos, keys, certificate checks. One round trip in TLS 1.3.
4. **HTTP**: the request and response travel inside encrypted TLS **records**.
5. **Close**: each side should send a TLS `close_notify` alert, then TCP closes.


### Two kinds of crypto, in plain words
- **Symmetric**: one shared secret key encrypts and decrypts. Fast. Examples: AES-GCM,
  ChaCha20-Poly1305. Problem: how do two strangers agree on the key?
- **Asymmetric** (public key): a key pair. What the public key locks, only the private key
  opens, and a signature made with the private key can be checked by anyone with the
  public key. Slow, but solves key exchange and identity.

TLS uses asymmetric crypto only in the handshake: **ECDHE** (elliptic-curve
Diffie-Hellman, ephemeral) lets both sides compute the same secret without ever sending it,
and a **signature** proves the server owns its certificate. Then all data uses fast
symmetric keys.

How ECDHE works in one paragraph: each side picks a random secret number (`a` on the
client, `b` on the server) and computes a public value from it (`A` and `B`). They swap
only `A` and `B`. The client computes `X25519(a, B)`, the server `X25519(b, A)`, and the math
guarantees both results are identical. An eavesdropper has `A` and `B` but no known fast
way to get the shared value without `a` or `b`. "Ephemeral" means fresh `a` and `b` for every
handshake, deleted afterwards.

### The TLS 1.3 handshake, step by step
1. **ClientHello** (plaintext). Contains a 32-byte random value, the cipher suites the
   client supports, a `key_share` (its ECDHE public value, a guess at the group the server
   will accept, usually x25519), **SNI** (the hostname it wants), **ALPN** (application
   protocols it speaks, e.g. `h2`, `http/1.1`) and the signature algorithms it accepts.
   Oddity: its old version field says TLS 1.2 (`0x0303`) for compatibility with old
   middleboxes; the real offer, TLS 1.3, is in the `supported_versions` extension.
2. **ServerHello** (plaintext). The chosen cipher suite and the server's `key_share`. If the
   server does not support the client's guessed group, it sends a **HelloRetryRequest**
   instead, and the client tries again: one extra round trip.
3. **Both sides derive handshake keys.** They feed the ECDHE shared value and a hash of the
   two hellos into **HKDF** (a standard key-derivation function) and get one key for each
   direction. From here on everything is encrypted.
4. **EncryptedExtensions**: settings that do not need to be in the clear, such as the chosen
   ALPN protocol.
5. **Certificate**: the leaf certificate plus intermediates.
6. **CertificateVerify**: a signature over a hash of every handshake message so far, made
   with the certificate's private key. Only the real owner of the key can make it.
7. **Finished** (server): a MAC (a keyed checksum) over the whole handshake. If anyone
   changed one byte of a hello on the way, this does not match.
8. **Application keys**: both sides derive the traffic keys for data from the same secret
   chain, now including the hash of the full handshake.
9. **Client checks** the chain, the hostname, the signature and the Finished, then sends
   its own **Finished** and, in the same flight, the HTTP request.
10. **NewSessionTicket**: after the handshake the server usually sends one or more tickets
    the client can present next time to skip the certificate (resumption).

A TLS 1.3 suite name like `TLS_AES_128_GCM_SHA256` means: data encrypted with AES-128-GCM,
SHA-256 used in key derivation. Group and signature are negotiated separately.

### Worked example: what one round trip costs
Say the round-trip time (RTT) to the server is 40 ms. Time until the first byte of the
response, ignoring server think time:

| Setup | Round trips | Time at 40 ms RTT |
|---|---|---|
| Plain HTTP over TCP | TCP 1 + request 1 = 2 | 80 ms |
| HTTPS, TLS 1.3 full | TCP 1 + TLS 1 + request 1 = 3 | 120 ms |
| HTTPS, TLS 1.2 full | TCP 1 + TLS 2 + request 1 = 4 | 160 ms |
| HTTPS, TLS 1.3 0-RTT resumption | TCP 1 + request sent with the hello 1 = 2 | 80 ms |

This is why TLS 1.3 and connection reuse (keep-alive, HTTP/2) matter, and why CDNs finish
TLS close to the user. 0-RTT early data can be **replayed** by an attacker who copies it, so
servers only accept it for idempotent requests such as a GET.

**Forward secrecy**: the ECDHE keys are thrown away after the handshake. If an attacker
records your traffic today and steals the server's private key next year, they still cannot
decrypt it. TLS 1.3 removed the old RSA key exchange, so a full 1.3 handshake always has it.
TLS 1.2 has it only with ECDHE (or DHE) cipher suites.

### After the handshake: records
Data travels in **records**. Each has a 5-byte header (content type, a legacy version
`0x0303`, and the length) followed by encrypted bytes and an authentication tag (16 bytes for
AES-GCM and ChaCha20-Poly1305). A record carries at most 16 KB of plaintext. In TLS 1.3 every
encrypted record is labelled "application data" on the outside, so tcpdump or Wireshark
cannot tell a handshake message from an HTTP request once encryption has started; they see
only sizes and timing.

### Read this output: `curl -v` over TLS
Real output from the lab server (trimmed):

```
* Connected to app.lab (127.0.0.1) port 8443
* ALPN: curl offers h2,http/1.1
* TLSv1.3 (OUT), TLS handshake, Client hello (1):
* TLSv1.3 (IN), TLS handshake, Server hello (2):
* TLSv1.3 (IN), TLS handshake, Encrypted Extensions (8):
* TLSv1.3 (IN), TLS handshake, Certificate (11):
* TLSv1.3 (IN), TLS handshake, CERT verify (15):
* TLSv1.3 (IN), TLS handshake, Finished (20):
* TLSv1.3 (OUT), TLS change cipher, Change cipher spec (1):
* TLSv1.3 (OUT), TLS handshake, Finished (20):
* SSL connection using TLSv1.3 / TLS_AES_256_GCM_SHA384 / X25519 / id-ecPublicKey
* ALPN: server accepted http/1.1
* Server certificate:
*  subject: CN=app.lab
*  expire date: Mar 21 14:14:50 2027 GMT
*  subjectAltName: host "app.lab" matched cert's "app.lab"
*  issuer: CN=Lab Intermediate CA
*  SSL certificate verify ok.
> GET / HTTP/1.1
* TLSv1.3 (IN), TLS handshake, Newsession Ticket (4):
< HTTP/1.1 200 OK
```

- `Connected ... port 8443`: TCP is done. `ALPN: curl offers`: the ClientHello's ALPN list.
- `(OUT)` / `(IN)`: direction. The number in brackets is the handshake message type:
  1 ClientHello, 2 ServerHello, 8 EncryptedExtensions, 11 Certificate, 15 CertificateVerify,
  20 Finished, 4 NewSessionTicket. They match the 10 steps above.
- `Change cipher spec`: a dummy message TLS 1.3 clients send only so old middleboxes do not
  get confused. It means nothing in TLS 1.3; ignore it.
- `SSL connection using TLSv1.3 / TLS_AES_256_GCM_SHA384 / X25519 / id-ecPublicKey`:
  version / cipher suite / ECDHE group / type of the certificate's key (EC here).
- `ALPN: server accepted http/1.1`: this nginx has no HTTP/2 enabled, so it picked 1.1.
- `subjectAltName: host "app.lab" matched` / `verify ok`: name check and chain check passed.
- `Newsession Ticket`: resumption tickets, arriving after the request was already sent.

### Read this output: `openssl s_client`
```
$ openssl s_client -connect 127.0.0.1:8443 -servername app.lab -CAfile ca.pem -showcerts </dev/null
depth=2 CN = Lab Root CA
verify return:1
depth=1 CN = Lab Intermediate CA
verify return:1
depth=0 CN = app.lab
verify return:1
Certificate chain
 0 s:CN = app.lab
   i:CN = Lab Intermediate CA
   v:NotBefore: Dec 21 14:14:50 2026 GMT; NotAfter: Mar 21 14:14:50 2027 GMT
 1 s:CN = Lab Intermediate CA
   i:CN = Lab Root CA
Peer signature type: ECDSA
Server Temp Key: X25519, 253 bits
SSL handshake has read 1206 bytes and written 389 bytes
New, TLSv1.3, Cipher is TLS_AES_256_GCM_SHA384
Verify return code: 0 (ok)
```
(trimmed: the PEM blocks and some lines are removed)

- `-servername app.lab` sets SNI. Forget it and many servers return their default
  certificate, a classic false alarm.
- `</dev/null` makes s_client exit right after the handshake instead of waiting for input.
- `depth=2 .. depth=0`: the verified path, root (2) down to leaf (0). `verify return:1`
  means that link passed.
- `Certificate chain`: what the **server actually sent**. ` 0 s:` is the subject of cert 0
  (the leaf), `i:` its issuer, `v:` its validity. Two entries mean leaf + intermediate.
  Only ` 0` means the intermediate is missing.
- `Peer signature type: ECDSA`: the algorithm used in CertificateVerify.
- `Server Temp Key: X25519`: the ephemeral ECDHE group (OpenSSL prints 253 bits for X25519).
- `Verify return code: 0 (ok)`: the whole chain check passed. 20 or 21 mean a chain problem,
  10 means expired, 62 means hostname mismatch (when you pass `-verify_hostname`).

### Certificates (X.509)
A certificate binds a public key to names, signed by an issuer. Inspect one:

```
$ openssl x509 -in app.pem -noout -subject -issuer -dates -ext subjectAltName
subject=CN = app.lab
issuer=CN = Lab Intermediate CA
notBefore=Dec 21 13:57:46 2026 GMT
notAfter=Mar 21 13:57:46 2027 GMT
X509v3 Subject Alternative Name:
    DNS:app.lab, DNS:www.app.lab
```

| Field | Meaning |
|---|---|
| Subject | Who the cert is for. The CN (Common Name) is legacy. |
| SAN (Subject Alternative Name) | The hostnames (or IPs) the cert is valid for. Browsers check only SAN and ignore CN. |
| Issuer | Who signed it |
| Validity | `notBefore` and `notAfter` |
| Public key | The key the server proves it owns with CertificateVerify |
| Basic Constraints | `CA:TRUE` only on CA certs; `pathlen:0` means "may sign leaves, not more CAs" |
| Key Usage / Extended Key Usage | What the key may do: `keyCertSign` for CAs, `serverAuth` for TLS servers, `clientAuth` for mTLS clients |
| Signature | The issuer's signature over all of the above |

Worked example, wildcard matching. A cert has SAN `DNS:*.example.com, DNS:example.com`:

| Name typed | Matches? | Why |
|---|---|---|
| `api.example.com` | yes | `*` replaces exactly one label |
| `example.com` | yes | listed separately; the wildcard alone would not cover it |
| `a.b.example.com` | no | two labels where `*` allows one |
| `203.0.113.10` | no | an IP needs its own `IP:203.0.113.10` SAN entry |

### Chain of trust
![chain](diagram-chain.d2)

Your OS or browser ships a **trust store** of root CA certificates (on Ubuntu:
`/etc/ssl/certs/ca-certificates.crt`). Roots sign **intermediates**, intermediates sign
**leaf** certificates. The server must send the leaf **and** the intermediates; the client
supplies the root. Root keys are kept offline and used rarely; intermediates do the daily
signing, so a compromised intermediate can be replaced without changing every trust store.

Verification, in the order trace 2 shows it:
1. Build a path from the leaf upward by matching each certificate's issuer to the next one's
   subject, using certs the server sent, then the trust store.
2. The path must end at a root that is in the trust store.
3. Check each signature with the public key of the cert above it.
4. Check dates on every certificate.
5. Check that every issuer is a CA (`CA:TRUE`, `keyCertSign`) and respect path length limits.
6. Check the leaf is allowed for TLS servers (`serverAuth`).
7. Match the hostname against the SAN.
8. Revocation (has the CA cancelled this cert early?) differs by client; `openssl verify`
   and curl with OpenSSL do not check it unless asked.

Try it on files: `openssl verify -CAfile ca.pem -untrusted int.pem app.pem` prints
`app.pem: OK`. Drop `-untrusted int.pem` and it prints
`error 20 at 0 depth lookup: unable to get local issuer certificate`: the same failure as a
server that forgets its intermediate.

The classic bug: a server sends only the leaf. Many browsers repair this silently (they
cache known intermediates or download the missing one from a URL inside the cert), so the
site "works in the browser". curl, OpenSSL, Python and Java clients do not, so the API
call fails with `unable to get local issuer certificate`. Fix: configure the **full
chain** file (leaf first, then intermediates), e.g. `fullchain.pem` from Let's Encrypt.

### SNI: many certificates on one IP
The server must pick a certificate before any HTTP Host header arrives. SNI (Server Name
Indication) in the ClientHello tells it which hostname you want, so one IP:443 can serve
hundreds of sites with different certs. nginx matches the SNI against the `server_name` of
each server block listening on that port. SNI is sent in plaintext; a newer extension,
Encrypted Client Hello (ECH), hides it but is not deployed everywhere yet.

### ACME and Let's Encrypt
ACME (RFC 8555) is the protocol that automates certificates. A client such as `certbot` or
Kubernetes `cert-manager` proves you control the domain (HTTP-01: serve a token under
`/.well-known/acme-challenge/`; DNS-01: publish a TXT record, needed for wildcards), and the
CA issues a cert. Let's Encrypt certs are valid for 90 days, and public CAs keep shortening
maximum lifetimes, so renewal must be automatic and **monitored**. Expired certificates are
a top cause of outages: alert on days-to-expiry, not on the failure.

HTTP-01 step by step: (1) certbot asks the CA for `app.example.com` and gets a random token;
(2) it serves the token at `/.well-known/acme-challenge/<token>`; (3) the CA fetches that URL
over the internet; (4) if it matches, the CA signs the cert; (5) certbot saves `fullchain.pem`
and `privkey.pem` and runs your deploy hook, which must reload nginx.

### mTLS and where TLS ends
- **mTLS** (mutual TLS): the server adds a CertificateRequest to its flight, and the client
  answers with its own Certificate and CertificateVerify before its Finished. Used for
  service-to-service auth (service meshes like Istio and Linkerd do it automatically).
- **TLS termination**: often the load balancer decrypts TLS and forwards plain HTTP (or
  re-encrypts) to the app. The app then needs headers like `X-Forwarded-Proto` to know
  the original request was HTTPS. More in the next lesson, load balancers.

### Common errors

| curl / OpenSSL says | Chrome says | Cause |
|---|---|---|
| `certificate has expired` | `NET::ERR_CERT_DATE_INVALID` | Past `notAfter` (or client clock wrong) |
| `no alternative certificate subject name matches target host name` | `NET::ERR_CERT_COMMON_NAME_INVALID` | Hostname not in SAN |
| `unable to get local issuer certificate` | `NET::ERR_CERT_AUTHORITY_INVALID` | Unknown CA, or missing intermediate |
| `self-signed certificate` | `NET::ERR_CERT_AUTHORITY_INVALID` | Leaf signed by itself, not trusted |

### Troubleshooting this layer
- **Symptom**: `curl: (60) ... unable to get local issuer certificate`.
  **Command**: `openssl s_client -connect host:443 -servername host -showcerts </dev/null`.
  **You see**: only a ` 0 s:` entry and `Verify return code: 21`. **Meaning**: missing
  intermediate; serve the full chain. If both entries are there but the top issuer is your
  company's private CA, the client lacks that root: install it (Ubuntu: copy the `.crt` into
  `/usr/local/share/ca-certificates/` and run `update-ca-certificates`).
- **Symptom**: "certificate has expired", but the file on disk is new.
  **Command**: `echo | openssl s_client -connect host:443 -servername host 2>/dev/null | openssl x509 -noout -enddate`.
  **You see**: an old `notAfter`. **Meaning**: the server was never reloaded after renewal.
- **Symptom**: name mismatch for some clients only.
  **Command**: run s_client with and without `-servername`.
  **You see**: different subjects. **Meaning**: those clients send no SNI (very old clients,
  or connecting by IP), so they get the default certificate.
- **Symptom**: "certificate is not yet valid".
  **Command**: `date -u` on the client. **Meaning**: the client clock is wrong; fix NTP.
- **Symptom**: handshake fails with an alert such as "protocol version" or "handshake failure".
  **Command**: `openssl s_client -tls1_2 ...` and `-tls1_3 ...`. **Meaning**: client and server
  share no version or cipher suite; usually an old client against a TLS 1.2+ server.
- **Symptom**: you want expiry monitoring. **Command**:
  `openssl x509 -in cert.pem -noout -checkend 2592000`. **You see**: "Certificate will expire"
  and exit code 1 if it expires within 30 days (2592000 s), else exit code 0.

Common mistakes:
- Fixing errors with `curl -k` / `verify=False` in production. That turns off server
  authentication entirely.
- Putting only the CN in a new cert and no SAN.
- Renewing the cert but not reloading nginx, so the old cert is still served.
- Testing with s_client but forgetting `-servername`, then chasing the wrong certificate.

## Do it
Open the lab for this lesson. You will build your own root CA and intermediate CA with
`openssl`, issue a certificate for `app.lab`, serve it from nginx, and then break it on
purpose: unknown CA, wrong hostname, missing intermediate and an expired certificate, all on
one IP thanks to SNI. Finally you look at the real chain of `example.com`.

## Check yourself
Take the quiz. It has a scenario where an API call fails from a server but the site loads
in a browser; make sure you can explain why.

## Interview angle
- Walk through the TLS 1.3 handshake and say what each message proves. Bonus: 1-RTT vs
  TLS 1.2's 2-RTT, and why ECDHE gives forward secrecy.
- "Works in Chrome, fails in curl or Java": expect missing intermediate, and to show it
  with `openssl s_client -showcerts`.
- Certificate fields: why SAN and not CN, wildcard rules, and how chain verification works.
- Operations: how you automate renewal (ACME), how you monitor expiry, where you terminate
  TLS, when you would use mTLS.
- No-AI rounds: draw the handshake and the chain from memory. AI-pair rounds: an assistant
  writes an nginx TLS config or an openssl command; you must catch the missing chain, the
  missing SAN or the `-k` flag and explain the fix.
