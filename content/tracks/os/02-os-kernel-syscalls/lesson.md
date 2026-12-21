---
id: os-kernel-syscalls
title: Kernel mode, user mode and system calls
track: os
level: 0
minutes: 40
prerequisites: [os-what-is-os]
skills: [user-vs-kernel-mode, privilege-rings, system-calls, syscall-path, strace, kernel-architectures, kernel-modules]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every useful thing a program does (read a file, send a packet, start a child,
get memory) is a **system call**. When an app is slow, hangs or fails with
"Permission denied" or "No such file or directory", the exact system call and
its error code tell you why. `strace` shows them, and it is one of the first
tools an SRE reaches for. In interviews, "what happens when a program calls
`write()`?", "user mode vs kernel mode" and "monolithic vs microkernel" are
standard questions, from campus rounds to Google SRE troubleshooting rounds.

## Picture
![diagram](diagram.d2)

Three ways to build a kernel:

![kernel types](diagram-kernels.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A computer is a **bank branch**. Customers stand in
the **hall**. The cash, the vault and the ledgers are behind a **glass
cabin**. Only the **cashier** inside may touch them. A customer never walks
into the cabin. Instead the customer fills a **slip**: the form number on top
says what they want (form 1 = withdrawal, form 0 = balance), and the boxes on
the slip carry the details (account number, amount). The customer pushes the
slip through the **slot** and presses the **bell**. The cashier checks the
slip, does the work, writes a **result** on the slip ("paid 3 notes", or a red
stamp "REJECTED: no such account") and pushes it back. Then the customer
carries on. If a customer tries to open the vault door themselves, the
**guard** stops them at once.

- user mode = the customer hall (programs run here, limited power)
- kernel mode = inside the glass cabin (full power over the hardware)
- kernel = the cashier (the only one who touches the vault, the ledgers, the cash)
- hardware (disk, network card, screen) = the vault and the ledgers
- application (`cat`, `nginx`) = a customer
- system call = filling a slip and pushing it through the slot
- syscall number (`write` = 1, `read` = 0 on x86-64) = the form number on top of the slip
- arguments in registers (`rdi`, `rsi`, `rdx`) = the boxes filled on the slip
- C library wrapper (`write()` in glibc) = the clerk at the help desk who fills the slip for you
- `syscall` instruction = pressing the bell (the CPU jumps into the cabin)
- mode switch = the cabin door: the CPU changes from user mode to kernel mode and back
- return value = the number written on the returned slip (`3` bytes written)
- `-1` and `errno` (`ENOENT`) = the red REJECTED stamp with a reason code
- privileged instruction (`hlt`, `in`/`out`, loading page tables) = opening the vault door
- trap / protection fault = the guard stopping a customer who tries it (the kernel kills the program)
- `strace` = a camera above the slot that records every slip and every answer

Ways to organise the cabin (kernel architectures):

```
design        plain meaning                                   consequence
------------  ----------------------------------------------  -----------------------------------------------
monolithic    one big cabin: files, drivers, network, memory  fast (plain function calls inside); one bad
              all run inside kernel mode                      driver can crash the whole machine (Linux, BSD)
microkernel   tiny cabin: only messages, scheduling, basic    a crashed driver is restarted like an app;
              memory; drivers and file systems run outside    extra messages make it slower (MINIX 3, QNX, seL4)
              as normal processes
hybrid        mostly one big cabin with a microkernel style   in practice close to monolithic in speed
              core and layering                               (Windows NT kernel, macOS/iOS XNU)
modules       monolithic, but parts can be loaded/unloaded    add a driver without a reboot (Linux .ko files,
              while running                                   lsmod, modprobe); a buggy module still runs in ring 0
```

🎬 **What the system does, step by step.** File `/lab/marks.txt` holds
`Ravi 85` and `Anu 92` (15 bytes). You run `cat /lab/marks.txt` on an x86-64
Linux machine, with the output going to the terminal (fd 1). The table shows
the CPU mode and the key registers. `rax` holds the syscall number going in and
the result coming out.

```
event                                    mode    state after it
---------------------------------------  ------  ------------------------------------------------------
cat starts (after execve)                user    fd table: 0 stdin, 1 stdout, 2 stderr
cat calls open("/lab/marks.txt")         user    glibc turns it into openat: rax=257, rsi=pointer to path
  syscall instruction                    KERNEL  CPU saves user RIP, jumps to the kernel entry point
  kernel: sys_openat                     KERNEL  finds the file, adds it to cat's fd table as fd 3
  sysret, rax = 3                        user    open() returns 3
loop round 1: read(3, buf, 131072)       user    rax=0 (read), rdi=3, rsi=buf, rdx=131072
  syscall -> sys_read                    KERNEL  copies 15 bytes from the file into buf, rax=15
  back to user                           user    buf = "Ravi 85\nAnu 92\n", read returned 15
  write(1, buf, 15)                      user    rax=1 (write), rdi=1, rsi=buf, rdx=15
  syscall -> sys_write                   KERNEL  checks fd 1 is open, copies 15 bytes from cat's
                                                 memory, hands them to the terminal driver, rax=15
  back to user                           user    screen shows two lines, write returned 15
loop round 2: read(3, buf, 131072)       user    rax=0, rdi=3
  syscall -> sys_read                    KERNEL  file offset is already 15 = end of file, rax=0
  back to user                           user    read returned 0 = end of file -> loop stops
close(3)                                 KERNEL  fd 3 removed from the table, returns 0
exit_group(0)                            KERNEL  process ends, parent (bash) gets exit status 0
```

Two read calls, one write, one openat for the file (plus about 40 more calls
while the program loads its libraries: `strace -c` counts them all).

What if a program skips the system call and runs a privileged instruction
itself, for example `hlt` (stop the CPU)? In user mode the CPU refuses, raises
a protection fault, and the kernel kills the program with SIGSEGV. The machine
keeps running.

## Learn

### 1. Two modes: why apps cannot touch hardware

The CPU has a **mode bit**. In **kernel mode** (also called supervisor or
privileged mode) every instruction is allowed. In **user mode** some
instructions are **privileged** and the CPU refuses them: talking to devices
directly (`in`/`out` on x86), switching off interrupts (`cli`), stopping the
CPU (`hlt`), and loading a new page table (which decides what memory a program
can see).

Why? If any program could do these, one bug could wipe the disk, freeze the
machine or read another user's memory. So the rule is: programs run in user
mode, only the kernel runs in kernel mode, and the only doors between them are
**system calls**, **interrupts** (a device needs attention) and **exceptions**
(the program did something wrong, like divide by zero or touch a bad address).

### 2. Privilege rings

x86 CPUs have four levels called **rings**: ring 0 (most power) to ring 3
(least). Linux and Windows use only two: **ring 0 = kernel**, **ring 3 = user**.
Rings 1 and 2 are unused. Virtual machines add a level below ring 0 for the
hypervisor (Intel VT-x "root mode"). ARM CPUs name them **exception levels**:
EL0 apps, EL1 kernel, EL2 hypervisor, EL3 secure firmware.

### 3. What a system call is

A **system call** (syscall) is a request from a program to the kernel through a
controlled entry point. Each one has a **number**. On x86-64 Linux:

| Syscall | Number | What it does |
|---|---|---|
| `read` | 0 | read bytes from a file descriptor into memory |
| `write` | 1 | write bytes from memory to a file descriptor |
| `open` / `openat` | 2 / 257 | open a file, get back a file descriptor (a small number like 3) |
| `close` | 3 | release a file descriptor |
| `mmap` | 9 | map memory (or a file) into the process |
| `brk` | 12 | grow or shrink the heap end |
| `clone` | 56 | create a process or thread (glibc `fork()` uses it on Linux) |
| `fork` | 57 | create a child process (old style) |
| `execve` | 59 | replace the program running in this process |
| `exit` / `exit_group` | 60 / 231 | end the thread / the whole process |

Linux on x86-64 has more than 350 system calls. Two surprises you will see in
`strace`: modern glibc's `open()` calls `openat`, and `fork()` calls `clone`.

### 4. The path of `write(1, "hi\n", 3)`, step by step (x86-64 Linux)

1. Your C code calls `write(1, "hi\n", 3)`. This is a normal function in the C
   library (glibc), called a **wrapper**.
2. The wrapper puts the syscall number in a register: `rax = 1`. The
   arguments go in `rdi = 1` (fd 1, standard output), `rsi = address of "hi\n"`,
   `rdx = 3` (length).
3. The wrapper runs the `syscall` instruction.
4. The CPU switches to **ring 0**, saves the user's next instruction address
   (into `rcx`) and flags (into `r11`), and jumps to the kernel's entry point,
   which the kernel registered at boot.
5. The kernel entry code saves all user registers on the kernel stack of this
   process, then looks up entry 1 in its **system call table**: `sys_write`.
6. `sys_write` checks the arguments: is fd 1 open in this process? Is the
   buffer address really inside the process's memory? It copies the 3 bytes in
   (`copy_from_user`) and passes them to whatever fd 1 is: a terminal, a pipe
   or a file.
7. The result goes into `rax`: `3` (bytes written). On error it is a negative
   code such as `-9` (EBADF, bad file descriptor).
8. `sysret` switches the CPU back to **ring 3** and continues at the saved
   address.
9. The wrapper checks `rax`. Success: return 3. Error: store the positive code
   in the variable `errno` (9) and return `-1`.

Cost: a round trip is roughly a hundred nanoseconds up to about a microsecond,
far more than a normal function call. That is why programs **buffer**: `printf`
collects output in memory and makes one `write` for many lines. A few calls,
such as `clock_gettime`, are served without entering the kernel through the
**vDSO** (a small kernel-provided library mapped into every process).

### 5. Watching syscalls with strace

`strace` uses the `ptrace` system call to stop a program at every syscall and
print it. Real output from the lab container:

```
$ strace -e trace=openat,read,write cat /lab/marks.txt > /dev/null
openat(AT_FDCWD, "/lab/marks.txt", O_RDONLY) = 3
read(3, "Ravi 85\nAnu 92\n", 131072)    = 15
write(1, "Ravi 85\nAnu 92\n", 15)       = 15
read(3, "", 131072)                     = 0

$ strace -e trace=openat cat /lab/nope.txt
openat(AT_FDCWD, "/lab/nope.txt", O_RDONLY) = -1 ENOENT (No such file or directory)
```

Useful forms: `strace -c cmd` (count and time every syscall, a summary table),
`strace -f` (follow children too), `strace -p PID` (attach to a running
process), `strace -o file` (save output). Surprise: with output redirected to
a **file**, coreutils 9 `cat` uses `copy_file_range` instead of read and write,
because the kernel can copy file to file without bringing the data to user
space.

Buffering, measured: `bash -c 'for i in 1 2 3 4 5; do echo line $i; done' >
/dev/null` makes **5** `write` calls (the bash `echo` builtin writes at once),
while `seq 1 5 > /dev/null` makes **1** (C stdio fills a buffer first).

### 6. Kernel architectures

1. **Monolithic**: the whole OS (scheduler, memory, file systems, drivers,
   network stack) runs in kernel mode in one address space. Calls between parts
   are plain function calls, so it is fast. A bug in any driver can crash or
   corrupt the whole kernel. Linux, FreeBSD, classic Unix.
2. **Microkernel**: only the minimum is in kernel mode (inter-process messages,
   scheduling, basic memory). Drivers and file systems are user-mode
   **servers**. A crashed driver can be restarted; more message passing costs
   speed. MINIX 3, QNX (cars), seL4 (formally verified).
3. **Hybrid**: a microkernel-style design with many services moved back into
   kernel mode for speed. Windows NT kernel, Apple XNU (Mach + BSD).
4. **Linux = monolithic with loadable modules.** Drivers can be compiled as
   **kernel modules** (`.ko` files under `/lib/modules/$(uname -r)/`) and
   loaded at run time: `lsmod` lists them, `modprobe` loads one. A module runs
   in ring 0 like the rest of the kernel, so it is not a microkernel.

### Common mistakes
- "The shell runs in kernel mode." No, bash is a user program; it uses syscalls.
- "A syscall is just a function call." It crosses a privilege boundary, saves
  registers and switches stacks, so it is far more expensive.
- "Kernel modules make Linux a microkernel." Modules still run in ring 0.
- Saying root runs in kernel mode. Root is a user with more permissions; root's
  programs still run in ring 3 and still use syscalls.

### Cheat sheet
```
user mode (ring 3) = apps;  kernel mode (ring 0) = kernel
doors into the kernel: system call, interrupt, exception
x86-64: rax = number (read 0, write 1, openat 257, execve 59, exit_group 231)
        rdi, rsi, rdx, r10, r8, r9 = arguments; rax = result
error: kernel returns -errno; glibc sets errno and returns -1
strace -c / -f / -p PID / -e trace=openat
monolithic (Linux) vs microkernel (QNX, seL4) vs hybrid (Windows, XNU)
```

## Do it
Open the lab. You install nothing (strace is ready), count the system calls of
`cat`, find the syscall it uses to read, catch the `openat` of a file and its
file descriptor, measure how buffering changes the number of `write` calls, and
read an error code from a failed call.

## Check yourself
Take the quiz: modes and rings, the steps of a system call, syscall numbers,
errno, and kernel architectures.

## Interview angle
"What happens when a program calls `write()`?" is a favourite. Walk the nine
steps: wrapper, number in `rax`, arguments in registers, `syscall`, ring 0,
table lookup, checks and copy, result in `rax`, back to ring 3 and `errno`.
Then show you can use it: `strace -c` to see where time goes, `strace -e
trace=openat` to find which config file a program really opens, and the
`ENOENT` / `EACCES` codes that explain a failure in seconds.
