---
id: ir-scripting-round
title: The scripting round - log parsing, a small CLI and removing toil, under a clock
track: interview-rounds
level: 1
minutes: 60
prerequisites: [ir-networking-deep-dive, linux-text-tools]
skills: [round-log-parsing, round-malformed-input, round-streaming-scale, round-cli-exit-codes, round-script-testing]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
SRE and DevOps teams do not hire people to solve puzzles; they hire people
who make the boring parts of operations go away. So their coding round is
usually practical: "here is a log file, tell me which clients got the most
errors", "write a small tool the on-call person can run", "this check is
done by hand every morning, automate it". The task looks easy. It is scored
on everything around the happy path: the malformed line on row 37 that
crashes your script, the tie at the cut-off, the percentile you defined
without saying so, the exit code a cron job depends on, and the follow-up
"now the file is 10 GB". This lesson shows how the round runs and how to
score 3s and 4s on those parts.

## Picture
![diagram](diagram.d2)

Top: the 45-minute time plan. Middle: the pipeline every log tool is (read a
line, parse it or count it as bad, aggregate, print, exit code). Bottom: the
follow-ups the interviewer is waiting to ask, and the rubric dimension each
one scores.

## 💡 Understand it simply

🏠 **Real-life picture.** A log file is the **canteen's order register**:
one line per order slip, thousands of slips, written all day by tired people.
Some slips are torn, some have coffee on them, one page says "register
changed here". Your script is a **helper who reads the register one slip at a
time with a tally sheet** in hand. A good helper skips a torn slip and makes a
mark "1 torn" instead of quitting. A good helper does not photocopy the whole
register onto the desk first (the desk is your memory). At the end the helper
hands the manager the tally, and a thumbs-up or thumbs-down that a machine
can read.

- log line = one order slip
- parse = reading the slip into fields (who, what, when, status, how long)
- malformed line = a torn or stained slip: skip it and count it, never crash
- aggregate = the tally sheet (a counter per ip, a list of times per endpoint)
- streaming = reading one slip at a time instead of photocopying the register (memory stays small)
- p95 latency = "95 of every 100 orders were served in this time or less"
- percentile definition = the exact rule for which slip counts as the 95th (nearest-rank, interpolated...)
- CLI = the helper's job card: what to do, on which register, how many results
- exit code = the thumbs-up (0) or thumbs-down (1, 2) that cron or a pipeline reads
- stderr = notes for the human; stdout = the result for the next program in a pipe
- toil = boring, repeated, manual work that a script can remove

Which tool for the job, and what it costs you in the round:

```
tool                 good for                                    breaks when                                   say in the round
-------------------  ------------------------------------------  --------------------------------------------  -----------------------------------------
grep / awk / sort    a one-off answer in one line, fast on huge  fields move (spaces in the user agent), you   "awk for a quick look, then a script for
| uniq -c            files, nothing to install                   need percentiles, ties, tests, exit codes     what on-call will rerun"
Python (stdlib)      readable parsing with re, Counter, a CLI    10 GB at ~300k lines/s takes minutes; memory  "streams line by line; for 10 GB I'd
                     with exit codes, quick tests                if you keep every value                       bucket the p95 or move the hot loop to Go"
Go                   a binary that runs every minute on every    slower to write in 45 minutes                 "if this runs on 2,000 hosts every minute,
                     host, fast, one static file                                                                I'd port the parser to Go"
"just use the        when it exists (Loki, Elasticsearch,        the interviewer wants to see you write code   mention it, then write the script anyway
log platform"        Prometheus)
```

🎬 **What happens in the round, step by step.** Anu's 45-minute scripting
round with Kumar (SRE) at Kaveri Cloud, No-AI, a shared terminal. Task:
"/var/log/auth.log on a bastion host: print the 3 IPs with the most failed
SSH logins, with counts. On-call will run it." The right column is the state
after each exchange (scorecard notes | tests passing | time left).

```
[mm:ss] what was said or done                              state after it (notes | tests | time left)
-------------------------------------------------------    ----------------------------------------------------
[00:00] Kumar gives the task and the file (1,860 lines)    no notes | no tests | 45 min
[00:30] Anu: "awk will do it." Types at once:              tool chosen without looking at the data | 44
        grep "Failed password" auth.log | awk '{print
        $11}' | sort | uniq -c | sort -rn | head -3
[02:00] Output: "412 admin", "97 203.0.113.9", "40          correctness 1 so far: "admin" is not an IP | 43
        198.51.100.4"
[02:30] Kumar: "What's 'admin'?"                           -
[03:00] Anu runs head: some lines say "Failed password     she reads the data only now | 42
        for invalid user admin from 1.2.3.4", so the IP
        is field 13 there, field 11 in the others
[04:00] Anu: "I'll take the word after 'from'." Rewrites   correctness better: awk loop finds "from" | 41
        with a loop in awk
[09:00] Output looks right: 3 IPs                          no test, no edge case checked | 36
[09:30] Kumar: "On-call will run this. What if the file    -
        is missing?"
[09:45] Anu: "awk prints an error." Kumar: "Exit code?"    readability + errors: weak | 35
        Anu: "...not sure what the pipe returns."          (the pipe's code is the last command's: head, 0)
[11:00] Anu: "I'll redo it in Python." Starts over         time cost: 11 min spent, starting again | 34
[24:00] Python script: re for the IP after "from",         correctness 3 on the sample | 21
        Counter, most_common(3), sys.exit(1) if the file
        is missing
[25:00] Kumar: "Two IPs both have 40. Which one is         -
        third?"
[25:30] Anu: "Whichever Counter gives." Kumar: "Is that    ties not handled; most_common keeps first-seen
        stable across runs of different files?"            order | 19
[27:00] Anu sorts by (-count, ip). Good.                   correctness 3 | 18
[28:00] Kumar: "Line 1,202 is cut in half by a crash.      -
        What happens?"
[28:30] Anu runs it: no crash (regex simply does not       robustness 2: survives, but counts nothing and
        match). "It skips it."                             says nothing about skipped lines | 16
[30:00] Kumar: "The file is 10 GB. What changes?"          -
[30:30] Anu: "I read it with readlines(), so... it        scale 1: loads it all, did not think about it | 14
        would use 10 GB of RAM? I'd use a for loop on the
        file instead." Changes it.
[33:00] Kumar: "And if it runs every minute from cron?"    -
[33:30] Anu: "Then it rereads the whole file every         scale 2 (prompted): the right idea, late | 11
        minute. I'd remember the byte offset... and
        logrotate would break that, I think."
[36:00] Kumar: "Show me a test."                           -
[36:30] Anu writes a 4-line sample file by hand and runs   testing 2: one happy-path check | 8
        the script on it. It prints the right IP.
[40:00] Kumar: "Questions for me?" Round ends.             FINAL: correctness 3, robustness 2, scale 2, tool
                                                           choice 2, readability + errors 2, testing 2 -> 2.2
                                                           -> not yet
```

What if Anu had spent the first 2 minutes on `head`, `tail` and one `grep
-v` to see every line shape, picked Python at once ("on-call will rerun
this"), streamed with a for loop from the start, and printed "skipped N
malformed lines" to stderr with a non-zero exit on a missing file? The same
45 minutes would have produced robustness 3, scale 3 and readability 3
without the 11-minute restart, and an overall near the 3.0 hire bar.

## Learn

### 1. Where you meet this round

The scripting or "coding for operations" round is the coding round of most
SRE and DevOps loops:

- A summary of what SRE interviewers score (techinterview.org, 2026-07-18)
  lists a 45-minute **coding / automation** round: scripts that remove toil,
  log parsing, small CLI tools, error paths. Some big firms add an easy or
  medium algorithm problem on top.
- Design Gurus (2026-11-19; built from candidate reports, no public data)
  rates coding/scripting weight as **Medium** for DevOps and **High** for SRE,
  platform and production engineering.
- In India: one aggregator of 4-5 Razorpay DevOps interview reports lists
  **Python log parsing** among the topics, next to Linux, Kubernetes and
  high-latency troubleshooting (Dataford, 2026-08-01; a small sample).
- GitLab's infrastructure hiring page says resumes are reviewed for Go or
  Ruby scripting and that the 90-minute technical interview format varies by
  team (GitLab handbook, read 2026-12).
- One practitioner who did about 32 SRE/DevOps loops in four months reports
  practical coding nearly everywhere (Reliability Whisperer, 2025-05-31;
  anecdotal).

Campus mass-recruiter tests (TCS NQT style) do not have this round; you meet
it at product companies and in SRE/DevOps loops, often as the second or
third technical round.

### 2. What it tests and how it is scored

The learner kit's **scripting** rubric:

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| correctness | wrong output | exact expected output on the sample and the edge lines |
| robustness | crashes on bad lines | skips and counts malformed lines, handles empty input |
| scale | loads it all in memory without thinking | streams, states memory and time for 10 GB |
| tool choice | wrong tool, fights it | right tool, says why (awk vs Python vs Go) |
| readability + errors | a one-liner nobody can read | readable, exit codes, usage message |
| testing | never runs it | runs on the sample, checks an edge case |

Same scale as every round: 1 not shown or wrong, 2 partial or prompted, 3
solid (hire bar), 4 strong. Overall is the mean; pass needs >= 3.0 with no
dimension at 1; borderline >= 2.5.

How it plays out:
- **Correctness is about the edge lines.** Most candidates get the happy path.
  The 3 vs 4 split is ties at the cut-off, a percentile defined and applied
  exactly, the query string removed from the path, `-` meaning 0 bytes.
- **A crash on a malformed line is robustness 1.** The interviewer put that
  line there on purpose.
- **Scale is scored on the follow-up**, so say it before they ask: "this
  streams; memory is one counter per ip".
- **Readability includes the interface**: a usage line, results on stdout,
  problems on stderr, and exit codes (0 ok, 1 runtime problem like a missing
  file, 2 bad usage is the common convention).

### 3. How the round runs, minute by minute

A typical 45-minute plan:

```
00-03   read the task, ask 2-3 questions (format? who runs it? how big? how often?)
03-06   LOOK at the data: head, tail, wc -l, and grep -v for lines that do not fit the pattern
06-25   write the parser and the aggregation; run on the sample after every few lines
25-32   the interface: arguments, usage, exit codes, stderr for skipped lines
32-38   a test: a tiny input you can do by hand, plus one bad line and one tie
38-45   follow-ups: 10 GB, run every minute, alerting on it, "what would you change?"
```

Questions worth asking at minute 1:
- "Who runs this, a person or cron?" (decides exit codes and output format)
- "Same format everywhere, or rotated and gzipped files too?" (decides `-` for stdin)
- "How big can it get?" (decides streaming and the percentile method)
- "If two IPs tie, does the order matter?" (shows you think about edges)

**Percentiles, defined.** "p95 latency" has more than one definition, and
tools disagree. Nearest-rank: sort the n values, take the value at rank
ceil(0.95 x n) (1-based). Worked example with the 20 values 1, 2, ..., 20:
rank = ceil(0.95 x 20) = ceil(19.0) = 19, so p95 = 19. Linear interpolation
(numpy's default) gives 19.05. Say which one you use before you code; with
few samples the difference is large.

### 4. In No-AI mode

Most scripting rounds today are No-AI: a shared terminal or CoderPad and
the standard library. Rules for yourself:
- **Look before you parse.** Two minutes of `head -5`, `tail -5` and
  `grep -vc '<pattern of a good line>'` find most of the traps (a rotation
  banner, a cut-off last line, a TLS handshake hitting an HTTP port).
- **Run early, run often.** Print the first 3 parsed records before you write
  any aggregation. A wrong regex found at minute 8 costs a minute; at minute
  30 it costs the round.
- **Know your standard library by heart.** In Python: `re` (anchored
  patterns, named groups), `collections.Counter` and `defaultdict`, `math.ceil`,
  `sys.argv`/`sys.exit`/`sys.stderr`, iterating a file object line by line.
  Looking these up costs minutes you do not have.
- **Talk while you type**: "I'm skipping lines that don't match and counting
  them, so on-call can see if the format changed."

### 5. In AI-pair mode

The kit lists scripting as a round where AI-pair is realistic: companies
that allow AI in interviews (Meta's AI-enabled round since October 2025,
Canva since June 2025) score how you use it, and a third-party tracker lists
more companies that allow it (techinterview.org, 2026-05-04; indicative
only). Run `/mock-interview scripting ai-pair`. What scores well:
- **You keep the plan.** Write the parse/aggregate/print structure yourself,
  then delegate small parts: "a regex for this exact line, with named groups;
  the user agent can contain spaces".
- **You test what it gives you** on the real malformed lines from the file,
  not on its example.
- **You catch the classic AI slips in this round**: `Counter.most_common()`
  used where ties must be broken by key (it keeps first-seen order),
  `readlines()` that loads the whole file, an interpolated percentile when
  nearest-rank was asked, `except Exception: pass` that hides a bug, a
  regex that is not anchored and matches half a line.
- **You can explain every line you accepted.** "Why `type(x) is int`?" or "why
  is this a generator?" must not be answered with "the AI wrote it".

### 6. Common failure patterns

1. **Parsing before looking.** Looks like: awk `$11` that is right for most
   lines and wrong for "invalid user" lines. Costs: correctness. Fix: inspect
   every line shape first (`grep -v` the good pattern).
2. **Crashing on the bad line.** Looks like: `int(parts[8])` raises on `-`.
   Costs: robustness 1. Fix: a parse function that returns None, a counter of
   skipped lines, a note on stderr.
3. **Ties left to chance.** Looks like: `most_common(5)` when three IPs share
   the 5th place. Costs: correctness 3 at best. Fix: `sorted(items, key=lambda
   kv: (-kv[1], kv[0]))` and say the rule.
4. **An undefined percentile.** Looks like: "p95 = values[int(0.95 * n)]"
   with no definition, off by one. Costs: correctness. Fix: name the
   definition, test it on 1..20.
5. **`read()` / `readlines()` on a big file.** Costs: scale 1. Fix: `for line
   in f`, a generator, and the memory sentence: "one counter per ip".
6. **No interface.** Looks like: the path hard-coded, exit 0 on every error.
   Costs: readability + errors. Fix: `usage:` on stderr and exit 2 for bad
   arguments, exit 1 when the file cannot be opened, results on stdout.
7. **Never testing.** Costs: testing 1, and usually a bug the interviewer
   finds for you. Fix: a 5-line input you can compute by hand, with one bad
   line and one tie, run before you say "done".

### 7. A full worked round

Ravi with Kumar (SRE) at Kaveri Cloud. 45 minutes, No-AI, shared terminal,
Python 3 standard library. Task: "/var/log/pay/requests.jsonl has one JSON
object per line: ts (ISO time), path, status, ms. For /v1/pay, print each
minute where more than 5% of requests failed (status 500 or higher), with
the rate. On-call will run it from a runbook."

```
[00:00] I: That's the task. The file has about 50,000 lines.
[00:20] C: Questions: does "failed" include 429? Who runs it, a person or cron? Is the
           file rotated and gzipped? And minutes with very few requests: one failure out
           of two is 50%. Should I print those?
[01:10] I: 5xx only. A person, from a runbook. Rotated daily, yesterday's is .gz. Print a
           minute only if it has at least 20 requests.
[01:30] C: Then: stream the lines, json.loads each, skip and count bad lines, bucket by
           minute (ts[:16]), count total and 5xx for /v1/pay, print minutes over 5% with
           at least 20 requests, sorted by time. FILE or - for stdin so zcat works. Exit 2
           on bad usage, 1 if the file can't be opened.
[02:00] C: Looking at the data first. (head -3; tail -2; grep -vc '^{' requests.jsonl)
[02:40] C: tail shows the last line is cut off: {"ts":"2026-12-21T10:59:58","pa
           and grep -v finds 3 lines that aren't JSON: two "--- rotated ---" banners.
[03:10] C: So json.loads will raise on those: I catch json.JSONDecodeError and also check
           the keys and types, because a line could be valid JSON with "status": "-".
[05:00] C: (writes parse(line) -> (minute, path, status) or None; prints the first 3 parsed)
           ('2026-12-21T10:00', '/v1/pay', 201) ... looks right.
[09:00] C: (writes the loop with two Counters keyed by minute, total and failed)
[11:00] C: Running on the file: 14 minutes printed. Skipped 4 lines on stderr.
[11:20] I: How do you know 14 is right?
[11:30] C: I'll make a tiny file I can do by hand: one minute with 20 requests and 2
           errors (10%), one with 19 requests and 5 errors (not printed, under 20), one
           with 40 and exactly 2 errors (5%: not printed, "more than 5%"), and one bad line.
[16:00] C: (runs it) prints only the first minute, rate 10.0%, "skipped 1 malformed line".
           The boundary is right: 5% exactly is not printed.
[16:30] I: Good. What's in memory?
[16:45] C: Two counters per minute: a day is 1,440 minutes, so a few thousand entries.
           Nothing grows with the number of lines, so 10 GB is fine for memory. Time: json
           parsing in Python is maybe 100-200k lines a second, so 10 GB at about 200 bytes
           a line is 50 million lines, roughly 4 to 8 minutes. That's an estimate.
[17:40] I: Now make it a tool.
[18:00] C: (adds main(argv): usage on stderr + exit 2; open in try/except OSError -> exit 1;
           '-' -> sys.stdin; results on stdout as "2026-12-21T10:14 7.5% (6/80)")
[25:00] C: (runs: no args -> usage, exit 2; missing file -> exit 1; zcat of a gzip copy
           piped into '-' -> same 14 lines)
[26:00] I: On-call now wants an alert, not a report: run it every minute.
[26:20] C: Then rereading the whole day's file every minute is wasteful: 1,440 full reads a
           day. Two options. One: remember the byte offset of the last run in a state file
           and seek there; but logrotate moves the file at midnight, so I'd also store the
           inode and start from 0 if it changed. Two: don't parse logs for alerting at all,
           count 5xx as a metric in the app and alert in Prometheus. Two is the right fix;
           one is fine as a stopgap. Either way I'd exit non-zero when a minute is over the
           threshold, so cron or the check can page.
[28:00] I: Your rate for 10:14 says 7.5%. If two lines in that minute were malformed and
           were really errors, what does on-call see?
[28:20] C: A lower rate than the truth, and no warning in that minute's line. I'd print the
           skipped count per minute too when it's not zero, so nobody trusts a number built
           on missing lines.
[29:30] I: Fine. Show me the final code.
[30:00] C: (walks through it: parse, the loop, main; 58 lines)
[34:00] I: Questions?
```

The state at key moments: questions that changed the design by 01:10; every
line shape known by 02:40; first parsed records printed at 05:00; a
hand-checkable test with the two boundaries (19 requests, exactly 5%) passing
by 16:00; the CLI with exit codes by 25:00; both follow-ups answered with
options and trade-offs by 28:20.

| Dimension | Score | Evidence |
|---|---|---|
| correctness | 4 | the hand test with both boundaries passes (16:00); "more than 5%" read exactly |
| robustness | 4 | found the cut-off line and banners before coding (02:40); checks keys and types, not only JSON (03:10) |
| scale | 4 | memory "a few thousand entries" and a time estimate stated as one (16:45); offset + inode for the every-minute run (26:20) |
| tool choice | 3 | Python for a runbook tool, metric in Prometheus as the real fix (26:20); did not say why not awk |
| readability + errors | 4 | usage + exit 2, exit 1 on open errors, stdin '-' (18:00-25:00); skipped count per minute (28:20) |
| testing | 4 | a by-hand file with a bad line and two boundaries, run before "done" (11:30-16:00) |

Overall (4 + 4 + 4 + 3 + 4 + 4) / 6 = 3.8 / 4 -> score 94 -> pass. Weak
spot: tool choice was right but not argued; one sentence ("awk can't do the
per-minute rate and the exit codes cleanly") would have made it a 4.

### 8. How to prepare

The round draws on Linux text tools, scripting and a little DSA:
- [Text tools: grep, cut, sort, uniq, sed, awk](/lessons/linux-text-tools) for the first look and one-liners
- [Pipes, redirection and exit codes](/lessons/linux-pipes-redirection) for stdout vs stderr and what a pipe returns
- [Environment variables and shell scripting](/lessons/linux-env-scripting) for wrapping it in a runbook
- [Logs and journalctl](/lessons/linux-logs) and [Scheduling: cron and systemd timers](/lessons/linux-scheduling) for the "run it every minute" follow-up
- [Hashing and unordered_map](/lessons/dsa-hashing) and [Sorting](/lessons/dsa-sorting) for counting and tie-breaking
- [Observability: metrics, logs and traces](/lessons/sd-observability) for "should this be a metric instead?"
- [Your first HTTP server: net/http, handlers and httptest](/lessons/go-http-server) if you want to write such tools in Go

Practice routine:
1. Take any real log on your machine (journalctl output, an nginx log from a
   container) and answer three questions about it with a script, timed at 30
   minutes, No-AI.
2. Keep a "log tool skeleton" in your head: parse -> None on bad lines,
   generator, aggregate, main with usage and exit codes. Write it from memory
   once a week.
3. Always test on a 5-line input you computed by hand, with one bad line and
   one tie.
4. Run `/mock-interview scripting no-ai` (try the `razorpay-devops` or
   `gitlab-sre` style), then the same task as `/mock-interview scripting
   ai-pair` to practise checking an assistant's code.

## Do it
Open the lab: TiffinBox's nginx access log with 420 lines, nine of them
malformed in different ways. Build /lab/logstats.py step by step against
hidden tests (parse, stream, top IPs by 5xx with ties, nearest-rank p95 per
endpoint, a CLI with exit codes that reads stdin), then answer the 10 GB
follow-up with numbers.

## Check yourself
Take the quiz: percentile definitions, tie-breaking, exit codes, streaming
and the 10 GB follow-up.

## Interview angle
The task is small on purpose. You are scored on what an on-call engineer
would hit at 3 a.m.: the line that crashes it, the tie it gets wrong, the
exit code cron reads, and the day the file is 10 GB. Look at the data first,
say your definitions, test on a file you can do by hand.
