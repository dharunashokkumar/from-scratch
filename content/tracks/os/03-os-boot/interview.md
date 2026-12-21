### Q: What happens when you press the power button on a Linux machine, until you see the login prompt?
**Mode:** no-ai

1. **Firmware** (UEFI on modern machines, BIOS on old ones) starts from flash.
   It runs **POST** (checks CPU, RAM, devices) and reads the **boot order**.
2. It loads the **bootloader**. UEFI runs a signed `.efi` file from the EFI
   System Partition (shim, then GRUB). BIOS loads the 512-byte MBR, whose code
   loads the rest of GRUB.
3. **GRUB** reads `grub.cfg`, loads the kernel (`vmlinuz-<ver>`) and the
   initramfs (`initrd.img-<ver>`) into RAM, and passes the command line
   (`root=UUID=... ro quiet`).
4. The **kernel** sets up memory management, CPUs, interrupts, the scheduler
   and built-in drivers, then unpacks the **initramfs** and runs its `/init` as
   PID 1.
5. The initramfs loads the storage modules (NVMe, LVM, RAID, LUKS), mounts the
   **real root**, switches root, and execs `/sbin/init`: **systemd** now is
   PID 1.
6. systemd starts units in parallel toward the default **target**
   (`multi-user.target` on servers, `graphical.target` on desktops): udev,
   journald, mounts, network, sshd.
7. A getty or a display manager shows the **login prompt**.

**Follow-ups:**
- How do you see how long boot took and what was slow? (systemd-analyze and systemd-analyze blame; journalctl -b for the logs of this boot; dmesg for kernel messages.)
- What is Secure Boot? (UEFI checks signatures of each boot program against trusted keys; shim is signed by Microsoft's key and carries the distribution's key to check GRUB and the kernel.)

### Q: BIOS vs UEFI, and MBR vs GPT: what is the difference?
**Mode:** no-ai

- **BIOS**: legacy firmware, 16-bit real mode, loads the first 512 bytes
  (MBR) of the boot disk and jumps into it. No idea of file systems.
- **UEFI**: modern firmware, reads GPT and FAT32, runs `.efi` programs from the
  EFI System Partition, keeps boot entries in NVRAM, supports Secure Boot.
- **MBR**: partition table in sector 0: 446 bytes code, 4 entries x 16 bytes,
  `55 AA` signature. Max 4 primary partitions, 2 TiB disks, one copy.
- **GPT**: header in sector 1 plus 128 entries, a backup at the end of the
  disk, CRC32 checksums, 64-bit sector numbers (disks far beyond 2 TiB).
  Sector 0 holds a "protective MBR" so old tools do not think the disk is empty.

**Follow-ups:**
- Why does a 4 TB disk show only 2 TB with MBR? (32-bit sector numbers x 512-byte sectors = 2 TiB maximum; use GPT.)
- How do you check which one a disk uses? (lsblk -o NAME,PTTYPE or fdisk -l: "dos" means MBR, "gpt" means GPT.)

### Q: A cloud VM does not come back after a kernel update and reboot. How do you troubleshoot?
**Mode:** no-ai

1. Get the **serial console** or screenshot from the cloud provider (AWS EC2
   serial console or "Get system log", GCP serial port output, Azure boot
   diagnostics). Read where it stopped.
2. Match the message to the stage:
   - `grub>` or `grub rescue>`: bootloader cannot find its config or modules.
   - `Kernel panic ... VFS: Unable to mount root fs` or an `(initramfs)` shell:
     real root not found: wrong `root=UUID`, missing driver in the new
     initramfs, changed device names, damaged file system.
   - Boot reaches systemd but services fail: `systemctl --failed`,
     `journalctl -b`.
3. Mitigate first: pick the **previous kernel** in the GRUB menu (old kernels
   are kept for this), or attach the disk to a rescue VM.
4. Fix: regenerate the initramfs (`update-initramfs -u -k <ver>`), fix
   `/etc/fstab` UUIDs, run `update-grub`, then reboot and confirm.

**Follow-ups:**
- Why use UUIDs in fstab and root= instead of /dev/sda2? (Device names can change between boots or instance types; UUIDs stay with the file system.)
- What does `nofail` in fstab do? (A missing extra disk does not stop the boot.)

### Q: What is PID 1 and why is it special?
**Mode:** no-ai

PID 1 is the first user-space process, started by the kernel (its PPid is 0).
On most distributions it is systemd. It is special because:
- it starts and supervises every other service,
- it **adopts orphans** (processes whose parent died) and reaps them when they
  exit, so they do not stay as zombies,
- the kernel does not apply default signal actions to it: signals it has no
  handler for are ignored (so `kill -TERM 1` does nothing unless PID 1 handles it),
- if it exits, the kernel panics.

In a container the entry program is PID 1 of its PID namespace, so it inherits
these duties. A plain app or shell script as PID 1 may not reap zombies or
handle SIGTERM, which is why `docker run --init` (tini/docker-init) exists.

**Follow-ups:**
- Why does `docker stop` sometimes take 10 seconds? (PID 1 in the container ignores SIGTERM because it has no handler, so Docker waits and then sends SIGKILL.)
- What is PID 2 on a Linux host? (kthreadd, the parent of kernel threads.)

### Q: An AI tool wrote this boot summary for your team's runbook. Review it before it goes in.
**Mode:** ai-pair

> "On power on, the BIOS loads the Linux kernel from the MBR. The kernel then
> starts systemd from the initramfs, which stays mounted as the root file
> system. Containers boot the same way but faster."

Problems:
1. The firmware loads the **bootloader**, not the kernel. GRUB loads the kernel
   and initramfs. On modern machines it is UEFI reading the ESP, not BIOS
   reading the MBR.
2. The initramfs is **temporary**. It mounts the real root, switches to it and
   is freed. systemd runs from the real root.
3. Containers **do not boot**: no firmware, bootloader or kernel start; the host
   kernel starts the entry program as PID 1 in a namespace.

How I would verify: check `/proc/cmdline`, `ls /boot`, `lsblk -o
NAME,PTTYPE,MOUNTPOINT` and `systemd-analyze` on a real host, and `cat
/proc/1/comm` inside a container. Ask the AI to cite each step against the
kernel and systemd docs (kernel "ramfs-rootfs-initramfs", `man bootup`).

**Follow-ups:**
- What would you add for a runbook? (Where each failure shows up and the fix: grub prompt, initramfs prompt, failed units, plus "boot the previous kernel" as the first mitigation.)
- How is a VM boot different from a container start? (A VM has virtual firmware and its own kernel and really boots; a container is just isolated processes on the host kernel.)
