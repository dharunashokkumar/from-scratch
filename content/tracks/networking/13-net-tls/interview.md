# Interview questions: TLS: encryption, certificates and the chain of trust

### Q: Walk me through a TLS 1.3 handshake. What does each step prove?
**Mode:** no-ai

After the TCP handshake the client sends a ClientHello: supported versions and cipher
suites, a key_share with an ephemeral ECDHE public key, SNI with the hostname, and ALPN with
the protocols it speaks such as h2. The server answers with ServerHello: the chosen suite and
its own key_share. Both sides now derive the same handshake keys without ever sending them,
so the rest is encrypted. The server sends EncryptedExtensions (the ALPN choice), its
Certificate chain, CertificateVerify, which is a signature over the transcript with the
certificate's private key and proves it owns that key, and Finished, a MAC over the whole
handshake that proves nothing was altered. The client validates the chain and hostname,
sends its Finished and immediately its first request. That is one round trip, versus two in
TLS 1.2. Because the key exchange is ephemeral, a stolen server key later cannot decrypt
recorded traffic: forward secrecy. I can see the result with
`openssl s_client -connect host:443 -servername host`.

**Follow-ups:**
- What is 0-RTT and its risk? : Resumed clients send early data in the first flight; it can be replayed, so only idempotent requests should use it.
- What if the server does not support the curve in key_share? : It sends HelloRetryRequest, costing an extra round trip.
- What is still visible to a network observer? : IPs, ports, timing, sizes, and the SNI unless ECH is used.

### Q: An API works in the browser but our Java service gets "PKIX path building failed" calling it. Walk me through it.
**Mode:** no-ai

That is a chain-building failure: Java could not link the server's certificate to a root in
its trust store. The two usual causes are a server that does not send its intermediate
certificate, or a private CA that is not in the Java trust store. Browsers hide the first
one because they cache intermediates or fetch them from the AIA URL. I would run
`openssl s_client -connect api.example.com:443 -servername api.example.com -showcerts </dev/null`
and count the certificates: if only depth 0 appears and verify says code 21 "unable to
verify the first certificate", the server must be configured with the full chain (leaf then
intermediates, e.g. fullchain.pem). If the chain is complete but ends at a private root, we
add that root to the client trust store (keytool for Java, update-ca-certificates on
Ubuntu), never disable verification.

**Follow-ups:**
- Should the server also send the root? : No need; the client must already trust it, and sending it only adds bytes.
- How would you catch this before release? : A synthetic check with curl or openssl from a non-browser client, plus a TLS scanner in CI.

### Q: What is a certificate? Name its important fields.
**Mode:** no-ai

An X.509 certificate binds a public key to identities and is signed by an issuer. The key
fields are: subject (legacy CN), Subject Alternative Name, which lists the DNS names or IPs it
is valid for and is the only name field browsers check; issuer; validity notBefore and
notAfter; the public key; extensions like basicConstraints (CA:TRUE only on CA certs),
keyUsage and extendedKeyUsage (serverAuth, clientAuth); serial number; and the issuer's
signature. A wildcard `*.example.com` matches one label only. I inspect one with
`openssl x509 -in cert.pem -noout -subject -issuer -dates -ext subjectAltName`.

**Follow-ups:**
- Difference between a root and an intermediate? : A root is self-signed and lives in trust stores; intermediates are signed by roots and sign leaves, so the root key can stay offline.
- What is a CSR? : A certificate signing request: your public key and requested names, signed with your private key, sent to a CA.

### Q: How would you make sure certificate expiry never causes an outage again?
**Mode:** no-ai

Automate issuance and renewal with ACME (certbot, cert-manager, or the load balancer's
managed certificates), renewing well before expiry; Let's Encrypt certs last 90 days and
public CAs keep shortening lifetimes, so manual renewal does not scale. Renewal must also
reload the server, since nginx only reads certs at start or reload. Then monitor what is
actually served, not the file on disk: a probe that runs
`openssl s_client ... | openssl x509 -noout -enddate` or a blackbox exporter, alerting at,
say, 21 and 7 days left. Keep an inventory of every certificate, including internal mTLS CAs
and client certs, which are the ones people forget.

**Follow-ups:**
- HTTP-01 vs DNS-01? : HTTP-01 serves a token on port 80; DNS-01 adds a TXT record and is required for wildcards and works for hosts not reachable from the internet.
- What else expires? : Intermediates and roots, internal CA certs, client certs, and signing keys.

### Q: Here is an nginx config an assistant wrote for HTTPS. Review it.
**Mode:** ai-pair

```nginx
server {
    listen 443 ssl;
    server_name api.example.com;
    ssl_certificate     /etc/letsencrypt/live/api.example.com/cert.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.example.com/privkey.pem;
    ssl_protocols TLSv1 TLSv1.1 TLSv1.2 TLSv1.3;
    location / { proxy_pass http://127.0.0.1:8000; }
}
```

Two problems. First, `cert.pem` from Let's Encrypt is the leaf only, so the intermediate is
never sent: browsers may still work, but curl, Python and Java clients fail with "unable to
get local issuer certificate". It should be `fullchain.pem`. Second, TLS 1.0 and 1.1 are
deprecated and should not be offered; `ssl_protocols TLSv1.2 TLSv1.3;` is the sane default.
I would also pass `proxy_set_header X-Forwarded-Proto $scheme;` so the app knows the request
was HTTPS. To verify: `nginx -t && nginx -s reload`, then
`openssl s_client -connect api.example.com:443 -servername api.example.com -showcerts </dev/null`
must show two certificates and "Verify return code: 0 (ok)", and a scanner such as
`nmap --script ssl-enum-ciphers -p 443 api.example.com` must list only TLS 1.2 and 1.3.

**Follow-ups:**
- Why not just tell clients to use `-k`? : It disables server authentication; anyone on the path could impersonate the API.

### Q: What is mTLS and when would you use it instead of API keys?
**Mode:** no-ai

In mutual TLS the server also asks for a client certificate (CertificateRequest) and the
client proves it owns the matching key, so both sides are authenticated at the transport
layer. It suits service-to-service traffic inside a platform: identities are issued and
rotated automatically (service meshes such as Istio or Linkerd do this with short-lived
certs), there is no shared secret to leak in logs, and authentication happens before any
request reaches the app. The trade-off is operating a private CA, rotation and revocation,
and it is awkward for browsers and third-party clients, where API keys or OAuth tokens are
simpler. In nginx it is `ssl_verify_client on;` with `ssl_client_certificate` pointing at the
client CA.

**Follow-ups:**
- Does mTLS replace authorization? : No, it proves who the caller is; you still decide what that identity may do.
