### Q: What happens, step by step, when a C program calls write(1, "hi\n", 3) on Linux?
**Mode:** no-ai

1. `write()` is a glibc wrapper. On x86-64 it puts the syscall number in `rax`
   (1) and the arguments in `rdi` (1), `rsi` (address of the string) and `rdx`
   (3).
2. It executes the `syscall` instruction. The CPU switches from ring 3 to
   ring 0, saves the return address in `rcx` and flags in `r11`, and jumps to
   the kernel entry point set up at boot.
3. The entry code saves the user registers on the process's kernel stack and
   indexes the system call table with `rax`: entry 1 is `sys_write`.
4. `sys_write` looks up fd 1 in the process's file descriptor table, checks
   that the buffer lies in user memory, copies the 3 bytes with
   `copy_from_user`, and calls the write operation of whatever fd 1 is (a tty
   driver, a pipe, a file in the page cache).
5. It returns 3 in `rax` (or a negative error such as -EBADF). `sysret` drops
   back to ring 3 at the saved address.
6. The wrapper returns 3, or on error sets `errno` and returns -1.

**Follow-ups:**
- Why is a syscall more expensive than a function call? (Privilege switch, register save and restore, stack switch, argument checks, and side effects on caches and TLB; plus mitigations such as page-table isolation on some CPUs.)
- How do some calls avoid the switch? (The vDSO: clock_gettime and gettimeofday read kernel-maintained data from user space.)
- What if the buffer pointer is invalid? (The kernel's copy fails safely and write returns -1 with errno EFAULT instead of crashing the kernel.)

### Q: What is the difference between user mode and kernel mode? Why do we need both?
**Mode:** no-ai

The CPU runs either in kernel mode (all instructions allowed, all memory
reachable) or user mode (privileged instructions refused, only the process's
own memory visible). Applications run in user mode; the kernel runs in kernel
mode. This protects the system: a buggy or hostile program cannot halt the CPU,
reprogram a disk controller, disable interrupts or read another process's
memory. To get anything done it must make a system call, and the kernel checks
every request (permissions, valid fd, valid addresses). The CPU enters kernel
mode only through system calls, interrupts and exceptions.

**Follow-ups:**
- Does root run in kernel mode? (No. Root's processes run in ring 3; root only passes more permission checks inside system calls.)
- What happens if a user program runs `hlt`? (The CPU raises a general protection fault; Linux delivers SIGSEGV and the program dies.)

### Q: Monolithic kernel vs microkernel: compare them. Which is Linux?
**Mode:** no-ai

| | Monolithic | Microkernel |
|---|---|---|
| In kernel mode | everything: scheduler, memory, file systems, drivers, network | only IPC, scheduling, basic memory |
| Drivers, file systems | inside the kernel | user-mode server processes |
| Speed | fast (function calls) | slower (messages between servers) |
| Fault isolation | a driver bug can crash the kernel | a crashed server can be restarted |
| Examples | Linux, FreeBSD | MINIX 3, QNX, seL4 |

Hybrid kernels (Windows NT, XNU) start from a microkernel design but keep most
services in kernel mode. Linux is monolithic with loadable kernel modules: you
can `modprobe` a driver at run time, but it runs in ring 0.

**Follow-ups:**
- Why did Linux stay monolithic? (Performance and simplicity; Linus Torvalds argued this in the 1992 Tanenbaum-Torvalds debate.)
- Where are microkernels used today? (Safety-critical and embedded systems: QNX in cars, seL4 where formal proofs of correctness matter.)

### Q: An app on a server fails with "config not found" but the config file is clearly there. How do you find out what it is really looking for?
**Mode:** no-ai

Trace its file opens:

```
strace -f -e trace=openat,stat,access -o /tmp/app.trace ./app
grep -E 'ENOENT|EACCES' /tmp/app.trace
```

The failing `openat` shows the exact path it tried (often a different folder,
a relative path resolved from another working directory, or a different file
name) and the error: `ENOENT` (does not exist) or `EACCES` (permission). For a
running process use `strace -p PID`. `-f` matters because many apps start
helper processes.

**Follow-ups:**
- strace says "Operation not permitted" when attaching. Why? (ptrace is restricted: you need the same user and kernel.yama.ptrace_scope allowing it, or root/CAP_SYS_PTRACE; in containers the seccomp profile or missing capability can block it.)
- Is strace safe on production? (It slows the traced process a lot, since every syscall stops it; use it briefly, or prefer perf trace or eBPF tools for busy services.)

### Q: An AI assistant wrote this explanation for a junior engineer. Find the errors.
**Mode:** ai-pair

> "When you call printf, the CPU jumps into the kernel and prints the text.
> Every printf is one system call. Kernel modules run in user space, which is
> why Linux is a microkernel."

Errors:
1. `printf` is a C library function in user space. It formats text into a
   buffer; the system call (`write`) happens only when the buffer is flushed
   (newline on a terminal, buffer full, `fflush`, or exit). So many printf
   calls can become one write.
2. "Every printf is one system call": false; measure it with
   `strace -c -e trace=write ./prog > out.txt`.
3. Kernel modules run in kernel mode (ring 0), not user space.
4. Linux is monolithic, not a microkernel.

How to verify AI output like this: test each claim with a tool (`strace`,
`lsmod`, the kernel docs), not by reading it again.

**Follow-ups:**
- Why might output appear late or be lost when a program crashes? (stdio buffers were not flushed; the data never reached a write syscall. Use fflush or line buffering for logs.)
- When is stdout line-buffered vs fully buffered? (Line-buffered when it is a terminal, fully buffered when it is a file or pipe; stderr is unbuffered.)

### Q: List the common Linux system calls a process uses during its life and what each does.
**Mode:** no-ai

- `execve`: load a new program into this process.
- `brk`, `mmap`, `munmap`: get or release memory (heap growth, libraries, large allocations).
- `openat`, `read`, `write`, `close`: file I/O through file descriptors.
- `fstat` / `newfstatat`: file metadata (size, type).
- `clone` / `clone3`: create a process or thread (glibc `fork()` uses `clone`; `pthread_create()` uses `clone3` on glibc 2.34 and newer).
- `wait4`: wait for a child and collect its exit status.
- `exit_group`: end the process.

`strace -c ls` shows them with counts. File descriptors 0, 1 and 2 are stdin,
stdout and stderr; new files get the lowest free number, usually 3.

**Follow-ups:**
- What is a file descriptor? (A small integer index into the process's table of open files kept by the kernel.)
- Why does strace show clone instead of fork? (glibc implements fork() with the clone syscall on Linux.)
