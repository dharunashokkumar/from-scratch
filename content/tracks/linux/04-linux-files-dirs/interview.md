### Q: What is the difference between a hard link and a symbolic link?
**Mode:** no-ai

A hard link is a second directory entry for the same inode: both names are
equal, share data and permissions, and the data lives until the link count
drops to 0. It cannot span filesystems or point to a directory. A symbolic link
is a separate small file that stores a path; it can point anywhere, including
directories and other filesystems, but breaks if the target moves or is
deleted. `ls -li` shows the shared inode number for hard links and
`name -> target` for symlinks.

**Follow-ups:**
- How do releases use symlinks? (`ln -sfn /opt/app/releases/v42 /opt/app/current`, then restart; rollback is pointing it back.)
- Why is the link count of a new directory 2? (Its own name in the parent plus its `.` entry.)

### Q: The disk is 95% full. How do you find what is using the space?
**Mode:** no-ai

1. `df -h` to see which filesystem is full (and `df -i` for inodes).
2. `du -xh --max-depth=1 / | sort -h` and drill down into the biggest folder
   (`-x` stays on one filesystem).
3. `find / -xdev -type f -size +500M -exec ls -lh {} +` for single big files.
4. Usual suspects: `/var/log` (logs not rotated), `/var/lib/docker`, old
   backups, core dumps, `/tmp`.
5. If `df` says full but `du` cannot find it, a deleted file is still held open
   by a process: `lsof +L1`, then restart that process or truncate via
   `/proc/<pid>/fd/<n>`.
6. Fix the cause (logrotate, retention), not just the symptom.

**Follow-ups:**
- Why not just `rm` a huge log the app is writing? (Space is not freed while the app holds it open; use `truncate -s 0` or rotate and signal the app.)
- What does "no space left on device" with free space in `df -h` mean? (Out of inodes: many tiny files.)

### Q: What is the difference between `cp -r src dst` when dst exists and when it does not?
**Mode:** no-ai

If `dst` does not exist, `cp -r src dst` creates `dst` as a copy of `src`. If
`dst` already exists as a directory, you get `dst/src` inside it. The same
rule applies to `mv`. This bites deploy scripts that run twice. Use
`cp -r src/. dst/` to copy the contents, or `rsync -a src/ dst/` where the
trailing slash makes the meaning explicit. Use `cp -a` to keep permissions,
owners and timestamps.

**Follow-ups:**
- Why prefer rsync for big copies? (Resumable, copies only changes, shows progress, can delete extras with `--delete`.)
- What does `cp -a` keep that `cp -r` does not? (Mode, ownership, timestamps, symlinks as symlinks.)

### Q: How do you delete files older than 30 days safely from a cron job?
**Mode:** no-ai

```
find /var/app/uploads -type f -name '*.tmp' -mtime +30 -print   # preview
find /var/app/uploads -type f -name '*.tmp' -mtime +30 -delete
```
Absolute path, quoted pattern, `-type f` so folders are not touched, and a
specific name pattern. Test the `-print` version by hand first, log what was
removed (`-print -delete`), and never build the path from an unchecked
variable. For logs, use logrotate instead of hand-written deletes.

**Follow-ups:**
- What does `-mtime +30` mean exactly? (find counts age in whole 24-hour periods, rounding down, and + means greater than: so the file was modified at least 31 days ago.)
- Why might `-exec rm {} \;` be slower than `-exec rm {} +` or `-delete`? (It starts one rm per file.)

### Q: An AI assistant suggests cleaning a build folder with `rm -rf $BUILD_DIR/*` in a deploy script. Review it.
**Mode:** ai-pair

Dangerous. If `BUILD_DIR` is empty or unset (typo, missing env var), the line
becomes `rm -rf /*` and wipes the server. Unquoted, a path with spaces breaks
into several arguments. Fix and verify:
```
set -euo pipefail
: "${BUILD_DIR:?BUILD_DIR is not set}"
case "$BUILD_DIR" in /|/usr|/etc|/home) echo "refusing"; exit 1;; esac
rm -rf -- "${BUILD_DIR:?}"/*
```
`${VAR:?}` aborts on empty, `set -u` aborts on unset, the case blocks obvious
disasters, quotes keep the path one word. Verify by running the script with
`BUILD_DIR` unset in a throwaway container and confirming it exits non-zero
without deleting anything. Point out to the interviewer that the AI's command
"works on the happy path", which is exactly why it is risky.

**Follow-ups:**
- Does `rm -rf /` work on modern GNU rm? (Refused by default because of `--preserve-root`, but `rm -rf /*` is not protected, the shell expands it first.)
- Name another safety net. (Run deploys as a non-root user that only owns the app folder.)
