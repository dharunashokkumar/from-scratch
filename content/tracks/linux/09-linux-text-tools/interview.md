### Q: Given an nginx access log, give me the top 10 client IPs by number of requests.
**Mode:** no-ai

```
awk '{print $1}' /var/log/nginx/access.log | sort | uniq -c | sort -nr | head -10
```

Say each stage out loud: pick field 1, sort so equal IPs are neighbours, count
with `uniq -c`, sort numerically descending, keep 10. A single-pass version
that does not sort the whole file first:

```
awk '{c[$1]++} END {for (ip in c) print c[ip], ip}' access.log | sort -nr | head -10
```

Check intermediate output with `head` before chaining further. If the box sits
behind a load balancer, field 1 may be the balancer's IP; then you need the
`X-Forwarded-For` field from the log format.

**Follow-ups:**
- Only for the last hour? (Filter on the time field first, or use `journalctl --since` / `awk` on `$4`; for rotated logs include `access.log.1` and `zcat` the `.gz` ones.)
- The file is 50 GB. What changes? (Use the awk hash version, `LC_ALL=C` for faster sort, or stream with `tail -F` and aggregate; avoid loading it in an editor.)

### Q: Count the 5xx errors per path and show the worst 5 paths.
**Mode:** no-ai

```
awk '$9 ~ /^5[0-9][0-9]$/ {print $7}' access.log | sort | uniq -c | sort -nr | head -5
```

`$9` is the status in the combined log format; the regex keeps 500-599 only.
Then the usual count idiom on the path. To see the error rate instead of a raw
count:

```
awk '{t[$7]++} $9 ~ /^5/ {e[$7]++} END {for (p in e) printf "%.1f%% %d/%d %s\n", 100*e[p]/t[p], e[p], t[p], p}' access.log | sort -nr | head -5
```

Rates matter more than counts: 50 errors out of 60 is worse than 200 out of 1,000,000.

**Follow-ups:**
- Paths have query strings like `/search?q=x`. How do you group them? (Strip with `sub(/\?.*/, "", $7)` in awk before counting.)
- How do you know which column is the status if the log format is custom? (Read `log_format` in nginx config, or test on one line with `awk '{for (i=1;i<=NF;i++) print i, $i}'`.)

### Q: Replace a hostname in 30 config files safely.
**Mode:** no-ai

1. See what will change first: `grep -rn 'old-db\.internal' /etc/myapp/`.
2. Dry run on one file: `sed 's/old-db\.internal/db.prod.internal/g' file | diff file -`.
3. Apply with a backup: `grep -rl 'old-db\.internal' /etc/myapp/ | xargs sed -i.bak 's/old-db\.internal/db.prod.internal/g'`.
4. Verify: `grep -rn 'old-db' /etc/myapp/` returns nothing; run the app's config test (`nginx -t`) before reload.

Escape the dots: an unescaped `.` matches any character, so `old-db.internal`
would also match `old-dbXinternal`. Use `g` so every match on a line changes.
In real life this belongs in config management, not hand edits.

**Follow-ups:**
- The new value contains slashes (a URL). What do you do? (Use another delimiter: `sed 's|old|http://new/|g'`.)
- What does `sed -i` do to a symlinked file? (GNU sed replaces the link with a regular file unless you add `--follow-symlinks`.)

### Q: When would you choose awk over grep, cut or sed?
**Mode:** no-ai

- grep: just filter lines by a pattern. Fastest to type and run.
- cut: fixed single-character delimiter (`/etc/passwd`, CSV without quotes).
- sed: find-and-replace, delete or print line ranges.
- awk: anything with columns *and* logic: conditions on a field (`$9 >= 500`),
  sums and averages, counting per key, reformatting output. It splits on runs of
  whitespace, so it handles aligned command output like `ps` or `df` where cut
  fails.

Past about one line of awk, a small Python or Go script is easier to read and test.

**Follow-ups:**
- Print the average response size? (`awk '{s+=$10; n++} END {print s/n}'`.)
- Why does `cut -d' ' -f5` break on `ls -l` output? (Columns are padded with several spaces, so field numbers shift; use awk.)

### Q: An AI assistant gave this one-liner for "top 3 IPs with 404s". Review it before we put it in the runbook.
**Mode:** ai-pair

```
grep 404 access.log | cut -d' ' -f1 | uniq -c | sort -n | head -3
```

Problems, and how I would prove each one:
1. `grep 404` matches 404 anywhere: a byte count of 404, a path like
   `/item/4040`, a time. Test: `grep 404 access.log | awk '$9 != 404' | head`
   shows the false hits. Match the field: `awk '$9 == 404'`.
2. No `sort` before `uniq -c`, so the same IP is counted in several pieces.
3. `sort -n` is ascending, so `head -3` gives the *least* frequent. Needs `-nr`.
4. `cut -d' ' -f1` is fine for field 1 here, but would break for other fields
   if the log has double spaces, so awk is safer for the whole pipeline.

Fixed:

```
awk '$9 == 404 {print $1}' access.log | sort | uniq -c | sort -nr | head -3
```

Then verify on a sample with a known answer: count one IP by hand with
`awk '$9 == 404 && $1 == "203.0.113.7"' access.log | wc -l` and compare.

**Follow-ups:**
- How would you make this a reusable script? (Take the file and status as arguments, `set -euo pipefail`, handle `.gz` with `zcat -f`.)
- What test data would you give the AI to catch bugs like these? (A tiny log with a 404 byte count, a tie, and an IP split across non-adjacent lines.)
