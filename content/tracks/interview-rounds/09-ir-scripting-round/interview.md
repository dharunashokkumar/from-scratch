### Q: Here is an nginx access log. Print the top 5 client IPs by number of 5xx responses.
**Mode:** no-ai

First questions: who runs it (a person or cron), is the format the same in
rotated files, how big can it get, and how should ties be ordered. Then I
look at the data with head, tail and grep -v to find lines that do not fit.
I write a parse function with one anchored regex that returns a dict or None,
a generator that yields good records and counts bad ones, and a Counter of
ip for status 500-599. I sort by (-count, ip) so ties are stable and take
5. The CLI prints "IP COUNT" on stdout, "skipped N malformed lines" on
stderr, exits 2 on bad usage and 1 if the file cannot be opened. I test it on
a five-line file I can count by hand, with one bad line and one tie.

**Follow-ups:**
- Now also print each IP's share of all 5xx. Where does that change your code?
- How would you make the same tool read yesterday's gzipped log?

### Q: The log is 10 GB. What breaks?
**Mode:** no-ai

For top IPs nothing breaks if the tool streams: memory is one counter per
ip, kilobytes. Time is the cost: at about 120 bytes a line that is about 83
million lines, and Python's regex parse runs at a few hundred thousand lines
a second, so several minutes on one core. For an exact p95 I would have to
keep every request time, tens of millions of floats, gigabytes in Python. So
I would switch to fixed latency buckets (like a Prometheus histogram) or a
t-digest for bounded memory and a small known error, split the file by byte
ranges across processes and merge the counters, and if it must run often,
port the hot loop to Go or use the log platform instead.

**Follow-ups:**
- How big is the error of a bucketed p95, and how would you choose bucket edges?
- How do you split a text file across processes without cutting a line in half?

### Q: Your p95 and the dashboard's p95 differ for the same minute. Who is wrong?
**Mode:** no-ai

Maybe nobody: there are several percentile definitions. I use nearest-rank
(sort, rank = ceil(0.95 n)); many libraries interpolate between ranks, and
dashboards built on histograms estimate inside a bucket. With few samples
the difference is large: for 1..20, nearest-rank says 19 and linear
interpolation 19.05; with bucket edges at 100 and 250 ms a histogram can only
say "somewhere in 100-250". I would check the definition, the sample (does
one side drop malformed or 499 lines?) and the time window boundaries before
calling it a bug.

**Follow-ups:**
- Why is averaging p95s across servers wrong?
- When would you rather show p99 or max?

### Q: On-call runs your script every minute from cron. What do you change?
**Mode:** no-ai

Rereading the whole file every minute is wasteful, so I would store the byte
offset (and the inode) after each run and seek to it next time, starting
from 0 when the inode changes after logrotate. I would make the exit code
mean something cron can act on (non-zero when a threshold is crossed), keep
the run time far below a minute, and add a lock so two runs never overlap.
But the better answer is usually to stop parsing logs for alerting: count the
5xx in the app as a metric and alert in Prometheus, and keep the script for
investigations.

**Follow-ups:**
- What happens to your offset if the file is truncated instead of rotated?
- How would you test the cron job before trusting it at 3 a.m.?

### Q: In an AI-allowed scripting round, how do you use the assistant, and what do you check?
**Mode:** ai-pair

I write the structure myself (parse, generator, aggregate, main with exit
codes) and ask for small pieces with full context: "a regex with named
groups for exactly this line; the user agent can contain spaces". I run each
piece on the real malformed lines from the file, not on the assistant's
example. I look for the usual slips: most_common where ties must be broken
by key, readlines() on a big file, an interpolated percentile when
nearest-rank was asked, except Exception: pass hiding errors, an unanchored
regex. I say out loud what I changed and why, and I can explain every line I
kept.

**Follow-ups:**
- The assistant's parser passes your sample but fails on line 233 of the real log. What do you do next?
- When is it faster to write it yourself than to prompt?
