---
id: os-boot
title: How a computer boots
track: os
level: 0
minutes: 35
prerequisites: [os-kernel-syscalls]
skills: [boot-process, bios-vs-uefi, mbr-vs-gpt, bootloader-grub, initramfs, pid1-systemd, proc-fs]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"What happens when you press the power button?" is a classic interview
question, from campus rounds to SRE loops. On the job, boot knowledge is what
you need when a cloud VM will not come back after a reboot, a kernel update
leaves a server at a `grub>` or `(initramfs)` prompt, or a disk is too big for
the old partition table. Knowing the exact order tells you which stage broke
and where to look.

## Picture
![diagram](diagram.d2)

MBR vs GPT, the two ways to describe partitions on a disk:

![partition tables](diagram-disks.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A computer booting is a **school opening in the
morning**. At 6 a.m. the **watchman** opens the gate, switches on the lights
and checks that the bell, fans and water tank work. The watchman reads the **notice
board** to see who must open the office today, then calls the **office clerk**.
The clerk takes the **principal's file** out of a fixed shelf, writes today's
**instructions** on a slip, and wakes the **principal**. The principal first
works from a small **emergency kit bag** (spare keys, a torch) because the
main office cupboard is still locked. With the kit the principal opens the
**main office**, puts the kit bag away and hands the day to the **head
teacher**. The head teacher calls in every teacher in the right order
(assembly first, then classes). Finally the gate opens for the **students**.

- power button = the watchman opening the gate
- firmware (BIOS or UEFI) = the watchman (built into the motherboard, runs first)
- POST (power-on self-test) = checking lights, bell, fans and water tank (CPU, RAM, devices)
- boot order (stored in firmware settings, NVRAM on UEFI) = the notice board: which disk to try first
- MBR (Master Boot Record) = old one-page register: tiny boot code + room for only 4 partitions
- GPT (GUID Partition Table) = new register book: 128 partitions, disks over 2 TiB, backup copy at the end
- ESP (EFI System Partition) = the fixed, labelled office shelf (a small FAT32 partition) holding boot programs
- bootloader (GRUB) = the office clerk (finds the kernel, loads it into RAM, passes instructions)
- kernel command line (`root=UUID=... ro quiet`) = the instructions slip
- kernel = the principal (takes over the whole machine)
- initramfs = the emergency kit bag (a small temporary root file system in RAM with the drivers needed to reach the real disk)
- mounting the real root (`/`) = opening the main office cupboard
- PID 1 (`systemd`) = the head teacher (first user-space process, parent of all others)
- units and targets (`multi-user.target`) = the timetable (which services start, in what order)
- services (`sshd`, `nginx`) = the teachers
- login prompt = the gate opening for students

Choices that differ from machine to machine:

```
choice                 plain meaning                                  consequence
---------------------  ---------------------------------------------  ----------------------------------------------
BIOS (legacy)          old firmware, 16-bit, reads the first 512      normally MBR disks: max 2 TiB, 4 primary partitions
                       bytes (MBR) of the boot disk and jumps to it
UEFI                   modern firmware, reads GPT, runs a .efi file   big disks, Secure Boot (checks signatures),
                       from the ESP                                   boot entries kept in NVRAM (efibootmgr)
MBR partition table    partition list inside sector 0                 4 primary partitions, 2 TiB limit, no backup
GPT partition table    header at sector 1, backup at end of disk      128 partitions by default, huge disks, survives
                                                                      a damaged header
with initramfs         kernel loads a RAM root first, then real root  works with LVM, RAID, encrypted disks (Ubuntu)
without initramfs      kernel mounts root directly                    driver must be built into the kernel, else panic
multi-user.target      boot to text login + network + services        servers
graphical.target       multi-user.target plus a graphical login       desktops and laptops
container "start"      no firmware, no bootloader, no kernel boot     the host kernel just starts your entry program
                                                                      as PID 1 in a new namespace
```

🎬 **What the system does, step by step.** An Ubuntu 24.04 laptop with UEFI and
an NVMe SSD (GPT: partition 1 = ESP, partition 2 = root `/`). Times are a
typical example; yours will differ.

```
time    stage / event                          state after it
------  -------------------------------------  -----------------------------------------------------
0.0 s   power button pressed                   power steady; CPU reset, starts at the firmware's first
                                               instruction (in the flash chip); RAM holds nothing useful
0.1 s   UEFI firmware runs POST                CPU, RAM, keyboard, NVMe found and working
1.5 s   firmware reads boot order from NVRAM   entry 1 = "ubuntu" -> \EFI\ubuntu\shimx64.efi on the ESP
2.0 s   firmware loads shim, Secure Boot       shim's signature OK; shim loads grubx64.efi
2.2 s   GRUB reads /boot/grub/grub.cfg         menu shown (or skipped); default entry chosen
2.8 s   GRUB loads two files into RAM          vmlinuz-6.8.0-51-generic (kernel) and initrd.img-6.8.0-51-generic
                                               command line: root=UUID=3f1c... ro quiet splash
3.0 s   kernel starts                          sets up memory, CPUs, interrupts, scheduler; mode: ring 0
3.4 s   kernel unpacks initramfs               temporary root "/" is in RAM; runs its /init as PID 1
3.9 s   initramfs loads drivers                nvme module loaded, partition UUID 3f1c... found
4.2 s   initramfs mounts real root             /dev/nvme0n1p2 mounted (read-only first), switch_root
4.3 s   /init execs /sbin/init                 systemd now runs as PID 1 (PPID 0); initramfs freed
4.4 s   systemd reads units, goal =            starts in parallel: udev, journald, fsck, network,
        graphical.target                       remount root read-write, mount /boot/efi
7.0 s   multi-user.target reached              sshd, cron, NetworkManager running
8.5 s   graphical.target reached               display manager (gdm) shows the login screen
        you log in                             your session starts; boot is over
```

What if the initramfs is missing the storage driver for the root disk? The
kernel cannot find `root=UUID=3f1c...`, the boot stops at an `(initramfs)`
emergency shell or a kernel panic "VFS: Unable to mount root fs", and PID 1
never starts.

## Learn

### 1. The big picture: a relay race

Booting is a chain of small programs. Each one is simple, knows just enough to
find and load the next, and then hands over control:

```
firmware (BIOS/UEFI) -> bootloader (GRUB) -> kernel -> initramfs -> real root -> PID 1 (systemd) -> services -> login
```

**Boot** comes from "pulling yourself up by your bootstraps": the machine starts
with almost nothing and builds itself up stage by stage.

### 2. Firmware: BIOS or UEFI, and POST

**Firmware** is software stored in a flash chip on the motherboard. It runs
first because the CPU is wired to start executing there after a reset.

1. **POST** (power-on self-test): check the CPU, RAM, and basic devices. A
   failure gives beep codes or an error before anything else loads.
2. Find the boot device using the **boot order** (USB first? NVMe disk?).
3. Load the next stage:
   - **BIOS** (Basic Input/Output System, since 1981) reads sector 0 of the disk
     (512 bytes, the **MBR**) into memory and jumps into it. It runs in 16-bit
     real mode.
   - **UEFI** (Unified Extensible Firmware Interface) understands GPT and FAT32,
     opens the **EFI System Partition**, and runs a program file such as
     `\EFI\ubuntu\shimx64.efi`. With **Secure Boot** it refuses programs that are
     not signed by a trusted key.

Today almost all new PCs use UEFI (older ones also offer a "legacy BIOS"
compatibility mode). Cloud VMs boot with either one, depending on the image and
the instance type.

### 3. Partition tables: MBR vs GPT

| | MBR | GPT |
|---|---|---|
| Where | sector 0 of the disk | sector 1 (header) + entries, backup at the end |
| Layout | 446 bytes boot code, 64 bytes = 4 partition entries of 16 bytes, 2 bytes signature `55 AA` | protective MBR in sector 0, then GPT header and 128 entries of 128 bytes |
| Partitions | 4 primary (more only through an "extended" partition) | 128 by default |
| Max disk size | 2 TiB (32-bit sector numbers x 512 bytes) | about 8 ZiB (64-bit sector numbers) |
| Damage | one copy, easy to lose | header and table stored twice, with checksums (CRC32) |
| Usual firmware | BIOS | UEFI |

Check yours: `lsblk -o NAME,PTTYPE,PARTTYPENAME` or `fdisk -l`.

### 4. Bootloader: GRUB

**GRUB 2** (GRand Unified Bootloader) is the usual Linux bootloader. It:
1. reads its menu `/boot/grub/grub.cfg` (generated by `update-grub` from
   `/etc/default/grub`),
2. lets you pick a kernel (older kernels stay as backups),
3. loads the **kernel image** `/boot/vmlinuz-<version>` and the **initramfs**
   `/boot/initrd.img-<version>` into RAM,
4. passes the **kernel command line**, for example
   `root=UUID=3f1c... ro quiet splash`, and jumps into the kernel.

After boot you can read that command line in `/proc/cmdline`.

### 5. Kernel and initramfs

1. The kernel unpacks itself, sets up memory management, the CPUs, interrupt
   handling, the scheduler and the drivers built into it.
2. It unpacks the **initramfs** (initial RAM file system), a small compressed
   archive, into a temporary root in RAM, and runs its `/init`.
3. That `/init` loads the modules needed to reach the real root disk (NVMe,
   RAID, LVM), asks for the password if the disk is encrypted (LUKS), finds the
   partition named in `root=`, mounts it, and **switches root** to it.
4. The initramfs `/init` already runs as PID 1. Its last act is to `exec`
   **`/sbin/init`** from the real root, so systemd takes over PID 1.

Why the extra step? A distribution cannot build every storage driver into one
kernel. The initramfs carries just the ones this machine needs.

### 6. PID 1 and systemd

The first user-space process gets **PID 1** and its parent is PID 0 (the
kernel's idle task, so `PPid: 0`). On Ubuntu, Debian, Fedora and RHEL, PID 1
is **systemd**. Its jobs:
- start everything else, in parallel where possible, using **unit** files
  (services, mounts, sockets, timers) and **targets** (groups of units, like
  `multi-user.target` and `graphical.target`),
- adopt orphaned processes and collect their exit status,
- shut the system down cleanly.

If PID 1 dies, the kernel panics: the system cannot run without it. Tools:
`systemd-analyze` (how long each stage took), `systemd-analyze blame`,
`journalctl -b` (logs of this boot), `dmesg` (kernel messages).

### 7. Containers do not boot

A Docker container has **no firmware, no bootloader and no kernel of its own**.
`docker run` asks the host kernel to create new namespaces and start one program
there. That program becomes PID 1 **inside** the container. In the lab it is
`docker-init` (from `--init`), which then runs your shell. So inside the
container:

```
$ cat /proc/1/comm
docker-init                        <- on a real host this would be: systemd
$ ls /boot | wc -l
0                                  <- no kernel image, no GRUB here
$ grep btime /proc/stat
btime 1797862770                   <- the HOST's boot time (seconds since 1970)
$ date -d @1797862770
Mon Dec 21 14:19:30 UTC 2026
$ cat /proc/uptime
328.24 1138.51                     <- the HOST kernel has been up 328 s
```

`/proc/cmdline` and `/proc/version` also show the host kernel's values. A
container shares the host kernel: that is why containers start in milliseconds
and VMs take seconds (a VM really boots, firmware and all).

### Common mistakes
- Saying "the BIOS loads the kernel". The firmware loads the **bootloader**;
  the bootloader loads the kernel.
- Saying "init is the kernel". PID 1 is the first **user-space** process,
  started by the kernel.
- Forgetting the initramfs between the kernel and the real root.
- Thinking a container boots like a VM.

### Cheat sheet
```
power -> firmware (POST, boot order) -> bootloader -> kernel -> initramfs
      -> mount real root -> PID 1 (systemd) -> targets/services -> login
BIOS + MBR: 512-byte sector 0, 4 partitions, 2 TiB
UEFI + GPT: ESP (FAT32) with .efi files, 128 partitions, Secure Boot
GRUB: /boot/grub/grub.cfg, loads vmlinuz + initrd.img, passes /proc/cmdline
PID 1 PPID 0; if PID 1 dies -> kernel panic
systemd-analyze, journalctl -b, dmesg, lsblk -o NAME,PTTYPE
container: no boot; host kernel starts PID 1 in a namespace
```

## Do it
Open the lab. You read the kernel command line, identify PID 1 and its program
file, check its parent, find the kernel's boot time and turn it into a date,
look for a kernel image in `/boot`, and put the boot stages in order.

## Check yourself
Take the quiz: the boot order, BIOS vs UEFI, MBR vs GPT, initramfs, PID 1, and
what changes inside a container.

## Interview angle
"What happens when you power on a Linux machine?" Answer as a relay: firmware
and POST, boot order, bootloader (GRUB) loading the kernel and initramfs with a
command line, kernel init, initramfs mounting the real root, PID 1 systemd,
targets and services, login. Then add one troubleshooting fact per stage:
`grub>` prompt = bootloader cannot find its config, `(initramfs)` prompt =
real root not found, failed units = `systemctl --failed` and `journalctl -b`.
