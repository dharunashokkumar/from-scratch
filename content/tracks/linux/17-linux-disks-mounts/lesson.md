---
id: linux-disks-mounts
title: Disks, filesystems and mounts
track: linux
level: 2
minutes: 35
prerequisites: [linux-processes-signals]
skills: [block-devices, mounts-fstab, df-du, inodes, deleted-open-files]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Disk full" takes down databases, stops logs and breaks deploys. It is also a
favourite interview puzzle: `df` says the disk is full, `du` finds almost
nothing. You need to know how disks become folders, how to find what eats the
space, and how to free it without breaking the app that holds it.

## Picture
![diagram](diagram.d2)

![deleted but open](diagram-deleted.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A disk is an empty **warehouse floor**. Walls split
it into **rooms** (partitions). Before a room can store anything, someone
builds **shelves** and a **card cabinet** in it (makes a filesystem). Every box
on the shelves has one **catalog card** that says its size, its owner and
which shelf slots hold it. Folders are **index sheets** that list labels like
`orders.log -> card 13`. To use the room, you **connect its door to the main
corridor** of the building at a chosen doorway, like `/data`. A **morning plan**
on the wall says which doors to connect every time the building opens.

- block device (`/dev/sda`, `/dev/nvme0n1`, `/dev/loop0`) = the warehouse floor
- partition (`/dev/sda1`) = one walled room on that floor
- filesystem (ext4, xfs) = the shelves + card cabinet, built by `mkfs`
- block = one shelf slot of fixed size (usually 4096 bytes)
- inode = the catalog card (size, owner, mode, which slots); its number is the card number
- file name = a label on a directory's index sheet, pointing to a card (a **link**)
- mount = connect the room's door to the corridor at a doorway (the **mount point**)
- umount = disconnect the door (refused while anyone is still inside: "target is busy")
- `/etc/fstab` = the morning plan: which rooms to connect, where, and how
- UUID = the room's serial number painted on the floor (never changes)
- `/dev/sdb` name = "the second room from the left" (can change when rooms are added)
- `nofail` = "if that room is missing, open the building anyway"
- `df` = ask the warehouse manager: how many slots are used in total
- `du` = walk the corridors and add up every labelled box you can find
- `rm` = tear off a label; the box is thrown away only when it has no labels AND nobody holds it
- deleted-but-open file = a worker still holding a box with no label: `du` cannot see it, `df` still counts it
- `: > /proc/<pid>/fd/<n>` = empty the box in the worker's hands, without taking it away

The commands, and what each one sees:

```
command                    plain meaning                              catches
lsblk -f                   tree of floors, rooms, filesystems, doors  which disk is which
blkid /dev/loop0           the room's label, UUID and type            the UUID for fstab
findmnt /data              which room is behind this doorway          "is /data really a separate disk?"
df -h                      used / free slots per mounted room         a full filesystem
df -i                      used / free catalog cards (inodes)         "full" with free bytes (millions of tiny files)
du -sh /var/log            add up the boxes you can see in a folder   big folders
du -xh --max-depth=1 /     the same, one level, stay in one room (-x) where the space went
lsof +L1                   open files with 0 labels (deleted)         the df-vs-du gap
umount /data               disconnect the door                        "target is busy" = something is inside

fstab options:  defaults   normal read-write mount
                nofail     boot goes on if the disk is missing     (without it: emergency mode)
                noatime    do not record read times                (fewer writes)
                ro         read only
fstab last two numbers: dump (0 = no)   fsck order (1 = root, 2 = others, 0 = never check)
```

🎬 **What the system does, step by step.** A real run in the lab's systemd
container: a 1 GB disk image attached as `/dev/loop0`, made ext4, mounted on
`/data`. A test process (`sleep`, PID 801) opens `/data/log/orders.log` for appending and
keeps it open as file descriptor 3.

```
command (who)                         state after it
------------------------------------  -------------------------------------------------------
mkfs.ext4 -L data /dev/loop0          filesystem built; blkid: TYPE="ext4" UUID="2c6c93d2-..."
mount /dev/loop0 /data                df /data:  Size 974M  Used 24K   Avail 907M   1%
                                      df -i:     65536 inodes, 11 used
PID 801 opens /data/log/orders.log    inode 13, links 1, open by PID 801 as fd 3
fallocate -l 300M orders.log          df: Used 301M  Avail 607M  34%     du -sh /data: 301M
rm /data/log/orders.log  (on-call)    label torn off: inode 13 links 0, still open by PID 801
df -h /data                           Used 301M  34%      <- the space is NOT back
du -sh /data                          24K                 <- du cannot find it (no name)
lsof +L1 /data                        sleep 801 root 3w REG 7,0 314572800 0 13 .../orders.log (deleted)
: > /proc/801/fd/3                    inode 13 emptied: size 0; df: Used 28K  1%   <- space back
umount /data                          umount: /data: target is busy.  (PID 801 still has fd 3)
lsof /data                            sleep 801 ... /data/log/orders.log (deleted)
kill 801                              last holder gone: inode 13 freed for good
umount /data                          ok; findmnt /data prints nothing (door disconnected)
```

What if the on-call had run `truncate -s 0 /data/log/orders.log` instead of
`rm`? The file keeps its name, the app keeps writing into it, `df` drops back
to 1% at once, and nobody has to hunt through `/proc` at 3 a.m.

## Learn

### 1. From a disk to a folder, layer by layer

- A **block device** is a disk as Linux sees it: `/dev/sda`, `/dev/nvme0n1`,
  `/dev/vda` in a VM, `/dev/loop0` for a disk image file. "Block" because it is
  read in fixed-size chunks.
- A **partition** is a slice of a disk: `/dev/sda1`, `/dev/nvme0n1p2`.
- A **filesystem** (ext4, xfs) is the structure written onto a partition by
  `mkfs`. It stores data in **blocks** and describes each file in an
  **inode** (size, owner, mode, where the blocks are). The file's **name**
  lives in its directory and points to the inode.
- **Mounting** attaches a filesystem to a folder (the **mount point**) in the
  one tree that starts at `/`. `mount /dev/sdb1 /data` makes that disk appear
  as `/data`; `umount /data` detaches it.

You can build every layer yourself without a spare disk, using a file as the
disk (needs root and a privileged machine or VM; the lab container cannot
mount):

```
truncate -s 1G /root/disk.img                 # 1. an empty 1 GB file
losetup -f --show /root/disk.img              # 2. make it a block device -> /dev/loop0
mkfs.ext4 -L data /dev/loop0                  # 3. build the filesystem
mkdir -p /data && mount /dev/loop0 /data      # 4. connect it at /data
```

Then look at it:

```
$ blkid /dev/loop0
/dev/loop0: LABEL="data" UUID="2c6c93d2-9797-4dcb-a02e-b84d5997c0cf" BLOCK_SIZE="4096" TYPE="ext4"
$ findmnt /data
TARGET SOURCE     FSTYPE OPTIONS
/data  /dev/loop0 ext4   rw,relatime
$ df -h /data
Filesystem      Size  Used Avail Use% Mounted on
/dev/loop0      974M   24K  907M   1% /data
```

Notice: 1 GB of disk shows as 974M size and only 907M available. ext4 uses
some space for its own tables (inode tables, journal), and keeps some blocks
reserved for root (5% by default) so the system can still work when users
fill the disk.

`lsblk -f` draws the tree of disks, partitions, filesystems and mount points
on a real machine. `findmnt /var` answers "which filesystem is `/var` on?",
which matters because a full `/var` and a full `/` are different problems.

### 2. Where did the space go?

| Command | Answers |
|---|---|
| `df -h` | free space per mounted filesystem |
| `df -i` | free **inodes**: you can run out of them with millions of tiny files while bytes are free |
| `du -sh /var/log` | size of one folder |
| `du -xh --max-depth=1 / \| sort -h` | biggest folders, `-x` stays on one filesystem |

`df` and `du` measure in different ways:
1. `df` asks the **filesystem** how many blocks are in use. It is fast and
   always right about the total.
2. `du` walks the **names** in the folders and adds up the files it finds. It
   is slow, and it can only count files that still have a name.

Hunting step by step: run `df -h` to find the full filesystem, then
`du -xh --max-depth=1 /var | sort -h`, step into the biggest folder, and
repeat. `find / -xdev -size +100M -ls` lists single big files.

Usual suspects: logs without rotation (`/var/log`), old container images,
core dumps, backups left in home folders.

**Inodes can run out too.** A real test on a tiny filesystem made with only 64
inodes:

```
$ for i in $(seq 1 100); do touch /tiny/f$i || break; done
touch: cannot touch '/tiny/f54': No space left on device
$ df -i /tiny
Filesystem     Inodes IUsed IFree IUse% Mounted on
/dev/loop1         64    64     0  100% /tiny
$ df -h /tiny
Filesystem      Size  Used Avail Use% Mounted on
/dev/loop1      4.0M   24K  3.4M   1% /tiny
```

Same error message, "No space left on device", while `df -h` says 1% used.
Always check `df -i` too.

### 3. The deleted-but-open trap

`rm` only removes the **name** (a link to the inode). The inode and its blocks
are freed when the last name is gone **and** no process has the file open. So
if someone deletes a 50 GB log that an app still writes to, `du` cannot see it
(it walks names) but `df` still counts it (it asks the filesystem).

Find them with `lsof` (list open files). `+L1` means "link count below 1",
that is, files with no name left:

```
$ lsof +L1
COMMAND   PID USER   FD   TYPE DEVICE  SIZE/OFF NLINK   NODE NAME
order-wri 238 root    3w   REG   0,45 314572800     0 672626 /var/log/orders/orders.log (deleted)
```

Read it: process `order-writer` (names are cut to 9 characters), PID 238,
file descriptor 3 opened for writing (`3w`), size 314572800 bytes (300 MiB),
`NLINK 0` (no names), inode 672626, and the old name marked `(deleted)`.

Without `lsof`, the kernel shows the same thing under `/proc`:

```
$ ls -l /proc/238/fd
lr-x------ 1 root root 64 Dec 21 14:18 0 -> /dev/null
l-wx------ 1 root root 64 Dec 21 14:18 1 -> /dev/null
l-wx------ 1 root root 64 Dec 21 14:18 2 -> /dev/null
lr-x------ 1 root root 64 Dec 21 14:18 255 -> /usr/local/bin/order-writer
l-wx------ 1 root root 64 Dec 21 14:18 3 -> /var/log/orders/orders.log (deleted)
```

A **file descriptor** (fd) is the number a process uses for an open file.
0, 1 and 2 are input, output and errors; 3 is the log.

### 4. Free the space without a restart

You can empty the file while the app keeps running, step by step:
1. Confirm the PID and fd: `ls -l /proc/238/fd | grep deleted`.
2. Empty the file through the fd: `: > /proc/238/fd/3` (or
   `truncate -s 0 /proc/238/fd/3`). `:` is a command that does nothing; the
   `>` empties the file it points to.
3. Check: `df -h` drops by 300M, and `lsof +L1` now shows size 36 instead of
   314572800, because the app has written one new line since.
4. Check the app is still running: `kill -0 238` succeeds.

Restarting the app also works, because the last holder closes the file, but
it costs downtime and in-flight orders. Next time, empty a live log with
`truncate -s 0 file` instead of `rm`, and use logrotate.

Surprise: the app opened its log with `>>` (append mode), so after you empty
it, its next line goes to the new end, byte 0. A program that opened the file
without append keeps writing at its old position, so the size looks big again
at once, even though the skipped part uses no disk.

### 5. Mounting and unmounting

`mount DEVICE DIR` attaches; `umount DIR` detaches. A mount point must exist
as a folder first, normally an empty one. If anything is still using the filesystem (a shell
`cd`'d into it, or an open file, even a deleted one), you get:

```
umount: /data: target is busy.
```

`lsof /data` (or `fuser -vm /data`) names who is inside. `cd` out, stop or
kill the holder, then unmount again. Mounting on a folder that already has
files hides them until you unmount; they are not deleted.

### 6. /etc/fstab: mounts at every boot

**/etc/fstab** lists what to mount at boot, one line per filesystem:

```
UUID=3f1c...  /data  ext4  defaults,nofail  0  2
device        where  type  options          dump fsck-order
```

Use `UUID=` (from `blkid`) because `/dev/sdb` names can change between boots.
`nofail` lets the machine boot even if that disk is missing; without it a dead
data disk can drop a server into **emergency mode** (a root-only rescue shell,
no network services). The last number is the **fsck** (filesystem check)
order: 1 for `/`, 2 for other disks, 0 for never.

Test before you reboot, every time:

1. `findmnt --verify` checks every line. A good file ends with
   `0 parse errors, 0 errors, 1 warning` (the warning only says to run
   `systemctl daemon-reload` so systemd reads the new fstab).
2. A line with a typo (`/dta  ext44`) gave
   `0 parse errors, 1 error, 3 warnings`, naming
   `[E] unreachable on boot required target: No such file or directory` and
   `[W] ext44 seems unsupported by the current kernel`. Exit code 1.
3. `mount -a` mounts everything in fstab that is not mounted yet. The same
   typo gave `mount: /dta: mount point does not exist.` Fix it now, not after
   the reboot that hangs.

### 7. Recipe: "disk full"

1. Which filesystem? `df -h`, and `df -i` for inodes.
2. Big folders: `du -xh --max-depth=1 <mount> | sort -h`, step down.
3. df much bigger than du? `lsof +L1`.
4. Free it with the least impact: truncate through `/proc/PID/fd/N`, vacuum
   the journal, rotate logs. Do not delete backups to make room.
5. Prevent: logrotate, `SystemMaxUse=`, alerts on disk growth.

## Do it
Open the break-fix lab: the disk is almost full, `du` shows nothing big, and
the order service must not be restarted. Find the space and give it back.

## Check yourself
Take the quiz: df vs du, inodes, fstab fields and `nofail`.

## Interview angle
"df says 100%, du says 10%" is asked in almost every SRE loop. Say the steps:
confirm which mount (`df -h`), look for big folders (`du -x`), then deleted
open files (`lsof +L1`), then free it with the least impact and explain why
`rm` did not help. Mention inodes as the other kind of "full".
