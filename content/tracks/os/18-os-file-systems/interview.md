### Q: The disk shows 40% used in df -h, but every write fails with "No space left on device". What do you do?
**Mode:** no-ai

1. Confirm the error and the mount: `df -h /path` and `df -i /path`. If IUse% is
   100%, the file system is out of **inodes**, not bytes. Every file, even an
   empty one, needs one inode, and ext4 fixes the inode count at `mkfs` time.
2. Find where the files are: `du --inodes -x /path | sort -n | tail`, or
   `find /path -xdev -type f | cut -d/ -f1-5 | sort | uniq -c | sort -n`.
   Typical culprits: session or cache files, mail queues, a build cache, a
   program writing one tiny file per request.
3. Mitigate: delete the safe ones with `find DIR -type f -mmin +60 -delete`
   (not `rm *`, which fails with "argument list too long").
4. Prevent: fix the program (rotate, store in a DB or one bigger file), add an
   inode alert next to the disk alert, and for the long term make the file
   system with more inodes (`mkfs.ext4 -i <bytes-per-inode>`) or use XFS, which
   allocates inodes dynamically.
5. Also check the other two causes of the same message: reserved blocks for
   root (5% by default on ext4) when writing as a normal user, and a deleted
   file still held open.

**Follow-ups:**
- Can you add inodes to an existing ext4 file system? (Not in place; the inode count is set at mkfs time. Growing the file system with resize2fs adds inodes in proportion to the new space.)
- Why does XFS rarely have this problem? (It allocates inodes dynamically from free space, up to a percentage limit.)

### Q: What is an inode? What does it contain and what does it not contain?
**Mode:** no-ai

An inode is the on-disk record that describes one file. It holds the file type
and permissions, owner UID and GID, size, timestamps (atime, mtime, ctime), the
link count, and where the data is: in the classic Unix design 12 direct block
pointers plus single, double and triple indirect pointers; in ext4, extents. It
does **not** hold the file name: a directory is a file of (name, inode number)
entries. That split is what makes hard links possible and makes `mv` within one
file system instant (only a directory entry changes).

Max file size with 4 KB blocks and 4-byte pointers: 1024 pointers per block, so
12 x 4 KB + 1024 x 4 KB + 1024^2 x 4 KB + 1024^3 x 4 KB = 48 KB + 4 MB + 4 GB +
4 TB, about 4 TB.

**Follow-ups:**
- Why does mv across two file systems take long? (It cannot just move a name; inode numbers belong to one file system, so it copies the data and deletes the source.)
- What is ctime? (Change time of the inode: permissions, owner, links or data changed. It is not creation time; ext4 keeps that as "Birth".)

### Q: Hard link vs soft link. What happens to each when you delete the original?
**Mode:** no-ai

| | Hard link | Soft (symbolic) link |
|---|---|---|
| What it is | another directory entry for the same inode | a separate small file whose content is a path |
| Inode number | same as the target | its own |
| Across file systems | no | yes |
| To a directory | no (normally) | yes |
| Original deleted | still works; data freed only when link count is 0 | dangles: "No such file or directory" |

`ls -li` shows it: same inode number and link count 2 for hard links, `l` type
and `-> target` for soft links.

**Follow-ups:**
- Why can a hard link not cross file systems? (Inode numbers are only unique inside one file system.)
- Why are hard links to directories not allowed? (They could create loops in the tree, and tools like find and fsck assume a tree.)

### Q: You deleted a 20 GB log file but the disk is still full. Why, and how do you fix it without a reboot?
**Mode:** no-ai

The kernel frees an inode's blocks only when two counts reach zero: the link
count (names) and the number of open file descriptors. `rm` removed the name,
but the program writing the log still has it open, so the 20 GB stay used.
`du` cannot see it (no name), `df` can (blocks are used).

1. Find it: `lsof +L1` or `ls -l /proc/*/fd 2>/dev/null | grep deleted`.
2. Fix: restart the service or send its reopen signal (for nginx `kill -USR1`,
   many daemons reopen logs on SIGHUP), or empty the file in place:
   `: > /proc/PID/fd/N`.
3. Prevent: use logrotate with `copytruncate` or a postrotate reopen signal, and
   never `rm` a live log; truncate it instead.

**Follow-ups:**
- What is the difference between `rm log` and `: > log`? (rm removes the name; truncate keeps the name and the inode but frees the data blocks right away.)
- Can you recover the deleted file while the process is alive? (Yes: cp /proc/PID/fd/N /tmp/recovered.)

### Q: Walk me through what happens in the kernel when a program calls open() and then read() on a file.
**Mode:** no-ai

1. `open("/home/ravi/notes.txt", O_RDONLY)` traps into the kernel (system call).
2. The VFS resolves the path one component at a time, using the dentry cache;
   misses read directory blocks from disk. It checks execute permission on each
   directory and read permission on the file's inode.
3. It creates an entry in the system-wide open file table (offset 0, mode
   read-only, pointer to the in-memory inode) and puts a pointer to it in the
   lowest free slot of the process's fd table, say 3. `open` returns 3.
4. `read(3, buf, 4096)`: the kernel follows fd 3 to the open file entry, uses
   the offset to find the block (via the inode's pointers or extents), checks
   the **page cache**; on a miss it asks the block layer and the disk driver to
   read it (lesson 19), the process sleeps until the interrupt says it is done.
5. It copies the bytes to `buf`, adds 4096 to the offset, returns the count.

**Follow-ups:**
- Why does the second read of the same file run much faster? (The blocks are now in the page cache in RAM.)
- What does `close(3)` free? (The fd slot; the open file entry when its reference count drops to 0; the inode if it also has link count 0.)

### Q: An AI assistant wrote this cleanup cron job for a server whose /var ran out of inodes. Review it before it goes live.
**Mode:** ai-pair

```
*/5 * * * * rm -rf /var/cache/app/sessions/*
```

What to check and fix:
1. `*` expands in the shell. With a million files it fails with "Argument list
   too long", exactly when you need it most. Use
   `find /var/cache/app/sessions -xdev -type f -mmin +60 -delete`.
2. It deletes live sessions too: users get logged out every 5 minutes. Keep an
   age filter that matches the session timeout.
3. `-rf` also deletes subdirectories and never reports errors. Drop `-r` unless
   needed; log what was removed (`-print | wc -l` to a log).
4. If the path variable were ever empty in a script version (`rm -rf $DIR/*`),
   this becomes `rm -rf /*`. Use `${DIR:?}` in scripts.
5. It treats the symptom. Ask the AI, and then verify, where the files come
   from, and fix the app (store sessions in Redis or a DB, or expire them).

What to verify by hand: run the `find` without `-delete` first and count the
matches, check `df -i` before and after, and test on a copy.

**Follow-ups:**
- How would you make the alert catch this earlier? (Alert on inode use, for example node_filesystem_files_free in Prometheus, not only on bytes.)
- Is a systemd timer better than cron here? (Often yes: output goes to the journal, a new run never starts while the previous run of the service is still active, Persistent=true catches up runs missed while the machine was off, and systemd-tmpfiles can expire files by age without a script.)
