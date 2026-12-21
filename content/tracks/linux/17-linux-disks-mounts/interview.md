### Q: df says the disk is 100% full but du only finds 10 GB. What is going on and what do you do?
**Mode:** no-ai

Most likely a file was deleted while a process still has it open. `rm` removes
the name, but the inode and its blocks stay until the last file descriptor
closes. du walks names, df asks the filesystem, so they disagree.

1. Confirm the mount: `df -h`, then `du -xh --max-depth=1 / | sort -h` to rule
   out a real big folder.
2. Find held files: `lsof +L1` (link count 0), or
   `find /proc/*/fd -lname '*(deleted)' -printf '%p -> %l\n'`.
3. Free with least impact: `: > /proc/<pid>/fd/<n>` empties it and the app
   keeps running. Restarting the app also works but costs downtime.
4. Verify with `df -h` and `lsof +L1`.
5. Root cause: someone ran `rm` on a live log. Use `truncate -s 0` for live
   files and logrotate with `copytruncate` or a reopen signal.

Other causes if that is not it: files hidden under a mount point (written to
`/data` before the disk was mounted), or reserved blocks for root on ext4.

**Follow-ups:**
- How do you see files hidden under a mount point? (Bind-mount / elsewhere: `mount --bind / /mnt/root` and run du there.)
- What happens if the app did not open the log with O_APPEND and you truncate it? (Its next write goes at the old offset, leaving a sparse file with a hole; the real size is small, ls -l looks big.)

### Q: What is an inode and how can you run out of them?
**Mode:** no-ai

An inode is the filesystem's record for one file: type, owner, mode, size,
timestamps, link count and where the data blocks are. It has no name: names
are entries in directories that point to inodes (that is what a hard link is).
ext4 creates a fixed number of inodes at mkfs time, so millions of tiny files
(PHP sessions, a mail queue, a cache) can use them all while bytes are free.
`df -i` shows it. Fix by deleting the small files (`find /var/lib/php/sessions
-type f -mmin +60 -delete`) and fixing what creates them. xfs allocates inodes
dynamically, so it rarely hits this.

**Follow-ups:**
- How do you find the folder with the most files? (`du --inodes -x --max-depth=1 / | sort -n`.)
- Does `ls -i` show the inode number? (Yes, and two hard links show the same number.)

### Q: You add a data disk to a server. Take it from new disk to mounted at /data, surviving reboots.
**Mode:** no-ai

1. Find it: `lsblk` (the one with no partitions, say `/dev/sdb`).
2. Partition: `parted -s /dev/sdb mklabel gpt mkpart data ext4 0% 100%`.
3. Filesystem: `mkfs.ext4 -L data /dev/sdb1`.
4. Mount point: `mkdir -p /data`.
5. fstab with the UUID from `blkid /dev/sdb1`:
   `UUID=<uuid> /data ext4 defaults,nofail 0 2`.
6. Test before any reboot: `mount -a` (or `findmnt --verify`), then
   `df -h /data`.
7. Ownership for the app: `chown app:app /data`.

**Follow-ups:**
- Why test with mount -a before rebooting? (A typo in fstab can stop the next boot; find it while you still have a shell.)
- What do the last two fstab fields mean? (dump, unused today, and fsck order: 1 for /, 2 for others, 0 to skip.)

### Q: A log file grows 5 GB a day. How do you stop the disk from filling up?
**Mode:** no-ai

Short term: compress or ship old logs, truncate the live one (`truncate -s 0`,
not `rm`). Long term:
- logrotate: `daily`, `rotate 7`, `compress`, `maxsize 1G`, and either
  `copytruncate` or a `postrotate` that tells the app to reopen its log
  (often `kill -HUP` or `systemctl reload`).
- Lower the log level: 5 GB a day is usually debug logging left on.
- journald: `SystemMaxUse=` in journald.conf.
- Put logs on their own filesystem so a full log disk cannot fill `/`.
- Alert on disk usage growth rate, not just on 90%.

**Follow-ups:**
- copytruncate vs reopen: what can go wrong with copytruncate? (Lines written between the copy and the truncate are lost.)
- Why is a separate /var/log filesystem useful? (Full logs no longer stop the OS or the database from writing.)

### Q: An AI assistant suggested this to free space: `find / -name "*.log" -size +100M -delete`. Review it.
**Mode:** ai-pair

Problems:
- It deletes, so files held open by running apps keep their space (the exact
  trap from this lesson), and df will not change.
- It walks `/` including `/proc` and other mounts (no `-xdev`) and NFS shares.
- It deletes logs you may need for the incident you are in, and log-like data
  files (some apps store data in `.log` files, for example database WALs or
  Kafka segments).
- No dry run: you do not know what it removed.

Better: look first, then empty instead of delete.
```
find /var/log -xdev -type f -name '*.log' -size +100M -printf '%s\t%p\n' | sort -n
truncate -s 0 /var/log/myapp/debug.log     # live file, after checking it is safe
lsof +L1                                    # anything already deleted but held?
```
Verify with `df -h` before and after, and fix log rotation so it does not
come back.

**Follow-ups:**
- What would you add to make it safe in a cron job? (Scope to one folder, -xdev, age filter like -mtime +7, compress instead of delete, and a dry run log.)
- How do you tell if a .log file is still open? (`lsof /path/file` or `fuser -v /path/file`.)
