### Q: Show me only the errors from nginx in the last hour, then follow new ones live.
**Mode:** no-ai

```bash
journalctl -u nginx -p err --since "1 hour ago" --no-pager
journalctl -u nginx -p err -f
```
`-u` picks the unit, `-p err` means err and worse, `--since` takes
"1 hour ago", "today" or a timestamp, `-f` follows. nginx also writes its own
`/var/log/nginx/error.log`, so check that too:
`tail -f /var/log/nginx/error.log`. For a script or a dashboard,
`-o json` gives fields like `_PID`, `PRIORITY` and `_SYSTEMD_UNIT` that you can
parse with `jq`.

**Follow-ups:**
- How do you see logs from before the last crash and reboot? (`journalctl -b -1`, needs a persistent journal.)
- How do you see kernel messages such as the OOM killer? (`journalctl -k -g 'Out of memory'` or `dmesg -T`.)

### Q: A server's disk is 100% full. What do you do?
**Mode:** no-ai

1. Measure: `df -h` (which filesystem), `df -i` (inodes can run out too).
2. Find it: `du -xh / --max-depth=2 | sort -h | tail`, then drill down.
   Logs are the usual suspect: `journalctl --disk-usage`, `du -sh /var/log/*`.
3. Free space safely: `journalctl --vacuum-size=200M`; for a huge log an app
   still holds open, `truncate -s 0 file` (an `rm` does not free the space
   until the app closes it; `lsof +L1` lists such deleted-but-open files).
4. Prevent: `SystemMaxUse=` in a journald drop-in, a logrotate config for the
   app logs, and an alert at 80% instead of finding out at 100%.

**Follow-ups:**
- df says full but du adds up to much less. Why? (Deleted files still open by a process; restart it or truncate via /proc/PID/fd.)
- Why is deleting /var/log/journal/* by hand a bad idea? (Use vacuum: it keeps the active file consistent.)

### Q: Explain logrotate's create vs copytruncate.
**Mode:** no-ai

- `create` (default): rename `app.log` to `app.log.1`, create a new empty
  `app.log`, then a `postrotate` script tells the app to reopen its file
  (`systemctl reload app` or `kill -HUP`). No lines lost. Needs app support.
- `copytruncate`: copy the file, then truncate the original to 0. Works with
  apps that cannot reopen, but lines written between copy and truncate are lost
  and copying a big file costs IO.

Without either, the app keeps writing into `app.log.1` because it holds the
open file, not the name. Test with `logrotate -d` and force with
`logrotate -f`. On Ubuntu 24.04 logrotate runs daily from `logrotate.timer`.

**Follow-ups:**
- What does delaycompress do? (Keeps app.log.1 uncompressed for one more cycle, for apps that still write to it briefly.)
- Why did logrotate skip your file with "parent directory has insecure permissions"? (Directory writable by a non-root group or others; fix modes or add `su user group`.)

### Q: How do you make journald keep logs across reboots and stop it filling the disk?
**Mode:** no-ai

```bash
mkdir -p /etc/systemd/journald.conf.d
cat > /etc/systemd/journald.conf.d/50-retention.conf <<'EOF2'
[Journal]
Storage=persistent
SystemMaxUse=1G
MaxRetentionSec=1month
EOF2
systemctl restart systemd-journald
journalctl --disk-usage
```
Drop-ins survive package upgrades and show your change in one place
(`systemd-analyze cat-config systemd/journald.conf`). The default limit is
10% of the filesystem, capped at 4G. For more than one server, ship logs to
a central store (Loki, Elasticsearch, a cloud log service) so they survive the
machine itself.

**Follow-ups:**
- What is the difference between SystemMaxUse and RuntimeMaxUse? (Persistent in /var/log/journal vs volatile in /run.)
- How do you delete old logs right now? (`journalctl --vacuum-size=500M` or `--vacuum-time=14d`.)

### Q: An AI assistant wrote this to count today's payment errors for a dashboard. Review it.
**Mode:** ai-pair

```bash
journalctl | grep payments | grep -i error | wc -l
```
Problems:
- `grep payments` also matches other tags (payments-worker), and any message
  that mentions the word from other services.
- `grep -i error` matches the text, not the priority: an err-level message
  that says "card declined" is missed, and an info line saying "0 errors" is
  counted.
- No time window: it counts everything in the journal, not today.
- It scans the whole journal, which is slow on a busy box.

Better:
```bash
journalctl -t payments -p err --since today -o cat --no-pager | wc -l
```
Verify it: compare against `journalctl -t payments -p err --since today`
read by eye on a small window, and send a known test message with
`logger -t payments -p err test` to see the count go up by one. Say what you
checked and why the filters beat text matching.

**Follow-ups:**
- The service runs under systemd. Would `-u` or `-t` be better? (`-u payments.service` catches its stdout too; `-t` matches the syslog identifier only.)
- How would you get the count per hour? (`-o json` with jq on `__REALTIME_TIMESTAMP`, or `--since/--until` per hour in a loop.)
