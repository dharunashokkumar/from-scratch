### Q: Tell me about a project you built.
**Mode:** no-ai

Give the one-liner, then three or four sentences that set up the rest:
"A free public API that serves logos of listed Indian companies, so small
apps can show a logo next to a stock name. It runs on my Proxmox home server
behind a Cloudflare Tunnel: a Go service, a small Postgres lookup table, and
the PNGs on disk, with Cloudflare caching in front. I wrote the service and
the scraper; an AI drafted the resize endpoint, and I fixed its cache key
after it served the wrong size. It serves about 3,000 requests a day, with an
origin p95 around 38 ms." Then stop and let them pick the probe. You have
just offered four doors (architecture, ownership, a bug, numbers), all of
which you can walk through.

**Follow-ups:**
- Draw one request for me, hop by hop.
- Why cache at the edge for only 3,000 requests a day?
- How did you find the cache-key bug?

### Q: Why did you choose X over Y in your project?
**Mode:** no-ai

Name the choice, two alternatives, why each lost, and the cost you
accepted. "For the company lookup I considered a JSON file and SQLite. A
JSON file means a redeploy for every new company. SQLite would have been
fine and simpler. I chose Postgres because I already run it for other
things and wanted to practise backups on it, so it was partly a learning
choice; the cost is one more service to keep healthy." If the honest answer
is "I didn't compare", say so, then compare now: "I followed a tutorial
there; looking back, I'd pick X because Y."

**Follow-ups:**
- When would SQLite stop being enough here?
- What would you lose by moving the lookup into memory?

### Q: Your database goes down for an hour. What happens to your project?
**Mode:** no-ai

Walk the diagram and say what breaks and what still works. For the logo
API: "Requests that Cloudflare already has cached keep working, because the
edge never reaches my server for them. Uncached logos fail, because the Go
service cannot look up the company code. My health check only checks that
the Go process answers, so it would not alert on a database failure; that is
a gap. I'd make the health check run a lookup, and I'd let the service keep
a copy of the small lookup table in memory so it can serve without the
database." Say what still works first: it shows you know where the state
lives.

**Follow-ups:**
- What should a client see when a logo cannot be looked up?
- How would you test this failure before it happens for real?

### Q: How much of this project did an AI write, and how do you know it works?
**Mode:** no-ai

Be exact and show how you checked. "The image-resize endpoint was drafted
by an AI assistant; the service, the scraper and the schema are mine. Its
draft built the cache key from the company code only, so a 64-pixel logo
was served to someone who asked for 256. A user reported it with a
screenshot; I reproduced it with curl, wrote a test that asks for two sizes,
and added the size to the key. I read every line of that endpoint now and
can explain it." Using AI is not the problem; being unable to say what it
did, and how you verified it, is.

**Follow-ups:**
- Would you let the AI write the tests too?
- What else in the project would you not trust without a test?

### Q: How would you use an AI assistant to prepare for a project deep-dive (not during it)?
**Mode:** ai-pair

The round itself is always No-AI, but preparing with an assistant is
useful if it plays the interviewer, not the candidate. I would give it my
README and diagram and ask it to climb the ladder one probe at a time: what
it is, architecture, my part, one decision, numbers, failure, 10x, redo. I
answer each out loud before reading its next probe, and I ask it to point at
any claim I made without a number or a source. I never ask it to write my
answers: in the real round the interviewer will probe whatever it wrote, and
I would not own it. In this site that is `/mock-interview defend-project
no-ai`, where Claude asks and scores but never answers for me.

**Follow-ups:**
- The assistant suggests a better architecture than yours. Do you present that one?
- How do you check the numbers you plan to quote?
