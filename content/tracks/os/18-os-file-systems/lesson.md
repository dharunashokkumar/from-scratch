---
id: os-file-systems
title: File systems, inodes and links
track: os
level: 2
minutes: 45
prerequisites: [os-segmentation-fragmentation]
skills: [file-system-basics, allocation-methods, inodes, hard-soft-links, file-descriptors, journaling, vfs, inode-exhaustion]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"No space left on device, but df says the disk is half empty." "I deleted the
10 GB log, why is the disk still full?" Both are real on-call pages, and both
are answered by one idea: the **inode**. Interviewers at product companies love
these two, and campus interviews ask the theory behind them: allocation methods,
the inode's direct and indirect pointers, hard vs soft links, and what a file
descriptor really points to.

## Picture
![diagram](diagram.d2)

How an inode finds the data of a big file:

![inode](diagram-inode.d2)

What a file descriptor really points to:

![fd tables](diagram-fd.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A file system is a **college library**. The books'
pages sit on numbered **shelf slots**. For every book there is one **catalogue
card** that says who owns it, how many pages it has, and which shelf slots hold
its pages. At the front desk is the **title register**: a list of titles, and
next to each title, only the **card number**. A reader asks for a title, the
librarian looks up the card number in the register, takes out the card, then
walks to the slots. Before moving anything, the librarian writes the plan in a
**day-book**, so if the power goes off halfway she can finish or undo the move.

- file = one book (its pages are the data)
- disk block = one shelf slot (4 KB of data on ext4)
- inode = the catalogue card (owner, size, permissions, times, link count, which blocks; NOT the name)
- inode number = the card number (unique inside one file system)
- directory = a title register (itself a file: a list of name -> inode number)
- path `/mnt/data/report.txt` = a chain of registers: root register, then `mnt`, then `data`, then the title
- hard link = a second title in a register with the SAME card number
- soft (symbolic) link = a sticky note that says "go and look for the title /mnt/data/report.txt"
- link count = how many titles point at this card
- open file = a reader sitting at a table with the book; the librarian cannot recycle it until the reader returns it
- file descriptor (fd) = the reader's table number (0, 1, 2, 3...)
- inode exhaustion = no blank catalogue cards left, even though half the shelves are empty
- journal = the librarian's day-book (write the plan first, then do it)
- VFS = the front desk rules that are the same in every branch library (ext4, xfs, tmpfs, NFS)

The three ways to place a book's pages on the shelves:

```
method       how the pages are placed                  reading page 4 of 5         main problem
contiguous   all slots side by side: 6,7,8,9,10        jump straight to slot 6+3   holes between books (external fragmentation), hard to grow
linked       each slot says where the next one is      walk 6 -> 9 -> 16 -> 1      slow random access, one broken pointer loses the rest
             (FAT keeps those "next" numbers in one
              table at the front, cached in RAM)
indexed      one index card lists every slot           read the index, jump to 4th  index block costs space for tiny files
             (Unix inode: 12 direct + indirect levels)
```

What happens when you delete:

```
rm name                     link count - 1 (the title is crossed out)
link count 0, not open      card and slots are freed at once
link count 0, still open    title gone, but the slots stay used until the last reader closes it
soft link to a deleted name the sticky note stays, but points at nothing (dangling link)
```

🎬 **What the system does, step by step.** This is the lab's disk: a 32 MB
ext4 image at `/mnt/data`, made with only 128 inodes. Numbers are from a real
run.

```
event or command                          state after it
----------------------------------------  ------------------------------------------------------------
mkfs.ext4 -N 128, mount at /mnt/data      inodes 128 (11 used by the system), 28 MB usable (df Size)
app-writer opens app.log, writes 12 MB    inode 18 = app.log, link count 1, open count 1, 12 MB used
rm /mnt/data/app.log                      name gone from the register; inode 18 link count 0,
                                          open count 1 -> blocks NOT freed. du cannot see it, df can
cache loop: touch sess-0, sess-1, ...     each touch takes 1 inode. round 110: sess-109 takes the last
touch sess-110                            no free inode -> "No space left on device", loop stops
echo hi > report.txt                      "No space left on device". df -h: 13M used of 28M (47%),
                                          df -i: IUsed 128 IFree 0 IUse% 100%
find sessions -type f -delete             110 inodes back. df -i: IUsed 18, IUse% 15%
echo hi > report.txt                      new inode 19, size 3 bytes, link count 1
ln report.txt report-hard.txt             register gets a 2nd title -> inode 19; link count 2
ln -s /mnt/data/report.txt report-soft.txt  new inode 20 that stores the text "/mnt/data/report.txt"
rm report.txt                             inode 19 link count 1, data kept (report-hard.txt still has it)
cat report-hard.txt                       prints "hi"
cat report-soft.txt                       "No such file or directory": the path it stores is gone
lsof +L1 /mnt/data                        app-write PID 251, fd 3, NLINK 0, /mnt/data/app.log (deleted)
                                          (lsof cuts the command name app-writer to 9 letters)
kill 251                                  open count of inode 18 -> 0: kernel frees 12 MB. df: 52K used
```

What if you only `rm` a huge log that a running program still writes to? The
name disappears, but `df` stays full until that program closes the file or is
restarted; truncate it with `: > logfile` instead, or restart the program.

## Learn

### 1. File, directory, path, file system

A **file** is a named sequence of bytes that stays after power off. A
**directory** (folder) is a special file that lists names. A **path** like
`/home/ravi/notes.txt` is the list of directories to walk through, starting at
`/` (the **root**). A **file system** is the set of rules and data structures
that turns a raw disk (just numbered blocks) into files and directories. Its
jobs:

1. Keep track of which blocks are free and which are used (a free-space bitmap).
2. Keep each file's **metadata**: owner, permissions, size, times, where its data is.
3. Map names to files (directories).
4. Survive crashes without corrupting itself (journaling).

A **disk block** is the smallest unit the file system hands out. On ext4 it is
usually 4096 bytes (4 KB). A 3-byte file still uses one whole 4 KB block: that
waste is **internal fragmentation** (lesson 17).

### 2. Allocation methods (worked example)

Disk of 32 blocks (0-31). File `notes.txt` needs 5 blocks.

1. **Contiguous.** The directory stores (start 6, length 5): blocks 6, 7, 8, 9, 10.
   Block number of the i-th block = start + i, so block 3 is 6 + 3 = 9.
   Fast for reading in order and random access. Problems: you need 5 free
   blocks in a row (holes between files waste space: **external
   fragmentation**), and the file cannot grow if block 11 is taken.
2. **Linked.** The directory stores (start 9, end 25). Each block holds a
   pointer to the next: 9 -> 16 -> 1 -> 10 -> 25 -> end. No external
   fragmentation, the file grows anywhere. But reading block 3 means reading
   blocks 9, 16, 1 first, and each block loses 4 bytes to the pointer.
3. **FAT (File Allocation Table)**, the linked idea done better. The "next"
   numbers live in one table at the start of the disk: FAT[9] = 16,
   FAT[16] = 1, FAT[1] = 10, FAT[10] = 25, FAT[25] = EOF. The table is small
   enough to cache in RAM, so random access walks RAM, not the disk. Used by
   FAT32 and exFAT on USB sticks and SD cards.
4. **Indexed.** One **index block** (say block 19) lists all the data blocks:
   [9, 16, 1, 10, 25]. The directory stores only "notes.txt -> index 19".
   Random access: read block 19, take entry 3, read block 10. Cost: a whole
   index block even for a tiny file. The Unix inode is an indexed scheme with
   several levels.

### 3. The Unix inode

An **inode** (index node) is a fixed-size record (256 bytes on ext4) with:

| Field | Example from the lab (`stat report.txt`) |
|---|---|
| inode number | 19 |
| type and permissions | regular file, 0666 |
| owner UID, group GID | 0 root, 0 root |
| size in bytes | 3 |
| blocks used (512-byte units) | 8 (= one 4 KB block) |
| link count | 1 |
| times: atime, mtime, ctime | access, modify (data), change (inode) |
| block pointers | where the data lives |

The inode does **not** store the file name. Names live in directories.

The classic (ext2/ext3) inode has 15 block pointers:
- 12 **direct** pointers: each points to one data block.
- 1 **single indirect**: points to a block full of pointers to data blocks.
- 1 **double indirect**: a block of pointers to single-indirect blocks.
- 1 **triple indirect**: one more level.

**Max file size, worked.** Block = 4 KB = 4096 bytes, pointer = 4 bytes, so one
block holds 4096 / 4 = **1024 pointers**.

1. Direct: 12 x 4 KB = **48 KB**.
2. Single indirect: 1024 x 4 KB = **4 MB**.
3. Double indirect: 1024 x 1024 x 4 KB = **4 GB**.
4. Triple indirect: 1024 x 1024 x 1024 x 4 KB = **4 TB**.
5. Total = 48 KB + 4 MB + 4 GB + 4 TB, about **4 TB**.

Which pointer covers which block (blocks counted from 0):

```
blocks 0 - 11            direct pointers               0 extra reads
blocks 12 - 1035         single indirect (1024 blocks)  1 extra read
blocks 1036 - 1049611    double indirect (1024 x 1024)  2 extra reads
beyond that              triple indirect                3 extra reads
```

Example: byte 5,000,000 is in block 5,000,000 / 4096 = 1220 (rounded down).
1220 is above 1035, so it is in the double indirect range: 2 pointer blocks are
read before the data block. A small file (up to 48 KB) needs no extra reads.
Real ext3 hit other limits first (2 TB per file). **ext4** replaced block pointers with **extents** ("blocks 5000 to 5999,
in a row") and allows files up to 16 TB with 4 KB blocks.

### 4. Directories, path lookup and links

A directory is a file whose content is a table of (name, inode number). Path
lookup of `/mnt/data/report.txt`, step by step:
1. Start at the root directory, inode 2 (always 2 on ext4).
2. Read its entries, find `mnt` -> its inode, read that directory.
3. Find `data`. It is a mount point, so the kernel switches to the root of the
   mounted file system.
4. Find `report.txt` -> inode 19. Check permissions in inode 19. Done.

**Hard link** (`ln a b`): a second name for the same inode. Same inode number,
link count goes up. Cannot cross file systems (inode numbers are only unique
inside one file system) and normally cannot point at a directory.
**Soft link** (`ln -s target name`): a small separate file (own inode) whose
content is a path. It can cross file systems and point at directories, but it
breaks (dangles) when the target name is removed. Real `ls -li` from the lab:

```
19 -rw-rw-rw- 2 root root  3 Dec 21 14:28 report-hard.txt
20 lrwxrwxrwx 1 root root 20 Dec 21 14:28 report-soft.txt -> /mnt/data/report.txt
19 -rw-rw-rw- 2 root root  3 Dec 21 14:28 report.txt
```

The soft link's size is 20: the length of the text `/mnt/data/report.txt`.

### 5. Open file table and file descriptors

When a process calls `open("/mnt/data/report.txt", O_RDONLY)`, it gets back a
small integer, a **file descriptor**. Three tables are involved:

1. **Per-process fd table** (in the PCB): fd 0 stdin, 1 stdout, 2 stderr, 3 the
   new file. Each slot points to an entry in ...
2. ... the **system-wide open file table**: one entry per `open()` call, holding
   the current **offset** (where the next read starts), the mode (read, write,
   append) and a reference count. It points to ...
3. ... the **in-memory inode** (the v-node), shared by everyone who has the file open.

Consequences: after `fork()`, parent and child share the same open-file entry,
so they share one offset. Two separate `open()` calls on the same file get two
entries with independent offsets. You can see a process's fds in
`/proc/PID/fd/`. The kernel frees an inode only when the **link count is 0
and no open-file entry points to it**. That is the deleted-but-open trap.

### 6. Journaling (ext4)

Creating a file touches several places: the inode bitmap, the inode, the
directory block, the block bitmap. A power cut in the middle leaves them
disagreeing. Old systems ran `fsck` over the whole disk at boot (minutes to
hours). A **journal** fixes this:

1. Write the planned changes into the journal (a reserved area, 4 MB in the lab).
2. Write a **commit** record.
3. Copy the changes to their real places (**checkpoint**), then free the journal space.
4. After a crash: replay committed transactions, throw away uncommitted ones.

ext4 modes: `data=ordered` (default: only metadata is journaled, but data blocks
are written before the metadata that points to them), `data=journal` (data too,
safest, slowest), `data=writeback` (fastest, may show old garbage in a file after
a crash).

### 7. The VFS layer

Linux has dozens of file systems: ext4, xfs, btrfs, tmpfs (RAM), NFS (network),
`/proc` (made up by the kernel on the fly). Programs do not care: they call
`open`, `read`, `write`. The **Virtual File System** (VFS) is the common layer
with four main objects: **superblock** (one mounted file system), **inode**,
**dentry** (a cached name -> inode step), and **file** (an open-file entry).
Each file system plugs in its own functions. That is why `cat` works the same
on `/etc/hostname` and `/proc/cpuinfo`.

### 8. Common mistakes and cheat sheet

- Saying "the inode stores the file name". It does not; directories do.
- Deleting a big log that a process still writes: space not freed (use `lsof +L1`).
- Watching only `df -h`. Also run `df -i`: millions of tiny files exhaust inodes.
- Thinking a hard link is a copy. It is the same file; edit one, the other changes.
- Counting max file size with 1024-byte blocks when the question says 4 KB.

```
df -h / df -i          bytes used / inodes used
ls -i, stat -c %i      inode number          stat: size, blocks, links, times
ln a b / ln -s a b     hard link / soft link
lsof +L1               open files with link count 0 (deleted but open)
ls -l /proc/PID/fd     a process's open file descriptors
du --inodes -x DIR     inodes per directory
max size (4K, 4B ptr)  48 KB + 4 MB + 4 GB + 4 TB
```

## Do it
Open the lab. A small ext4 disk reports "No space left on device" while df -h
shows free space. You find the inode exhaustion and the directory behind it,
fix it, read inode numbers, make hard and soft links and delete the original,
then find a process holding a deleted 12 MB file and free the space.

## Check yourself
Take the quiz: allocation methods, the inode pointer math, hard vs soft links,
and the three tables behind a file descriptor.

## Interview angle
The favourites: "disk full but df shows space" (inodes), "deleted file but space
not freed" (open fd, `lsof +L1`), "hard vs soft link", and "what is an inode,
what is in it". For campus rounds be ready to do the max-file-size math on paper
and to compare contiguous, linked and indexed allocation.
