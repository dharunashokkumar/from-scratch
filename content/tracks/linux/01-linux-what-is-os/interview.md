### Q: What is the difference between the kernel and the shell?
**Mode:** no-ai

The kernel is the core of the OS. It runs with full hardware access, schedules
processes on the CPU, manages memory, files, devices and the network, and
exposes all of that through system calls. The shell (bash, zsh) is an ordinary
user-space program: it reads a line, finds the program, starts it (via the
`fork` and `exec` syscalls) and shows the result. You can swap the shell
without touching the kernel; a bug in the shell cannot crash the machine, a bug
in the kernel can.

**Follow-ups:**
- What is user space vs kernel space? (Normal programs run with limited rights; only the kernel runs in privileged mode and touches hardware.)
- Name three system calls. (open, read, write, fork, execve, mmap, socket.)

### Q: Walk me through what happens when you type `ls /etc` and press Enter.
**Mode:** no-ai

1. The terminal sends the characters to the shell.
2. bash splits the line into words: command `ls`, argument `/etc`.
3. It checks aliases, functions and builtins; `ls` is none of them, so it
   searches each directory in `$PATH` and finds `/usr/bin/ls`.
4. bash calls `fork()` to make a child process, and the child calls `execve()`
   to become `ls`.
5. `ls` uses syscalls (`openat`, `getdents64`, `write`) to read the directory
   and print names to the terminal.
6. `ls` exits with a status code; bash stores it in `$?` and prints a new prompt.

You can watch the syscalls with `strace ls /etc`.

**Follow-ups:**
- What does exit code 0 mean? (Success; anything else is an error.)
- What if `ls` is not in any PATH directory? (`command not found`, exit code 127.)

### Q: How do you find out which OS and kernel a server is running?
**Mode:** no-ai

- Distro and version: `cat /etc/os-release` (or `lsb_release -a`, `hostnamectl`).
- Kernel: `uname -r`; everything at once: `uname -a`.
- Hardware basics: `nproc`, `free -h`, `lsblk`.

Know that in a container `uname -r` shows the host's kernel while
`/etc/os-release` shows the image's distro, so they can disagree, e.g. an
Alpine image on an Ubuntu host.

**Follow-ups:**
- Why might the kernel version matter during an incident? (Known bugs, missing features like a cgroup v2 option, a pending reboot after a kernel update.)
- How do you see if a reboot is pending after updates on Ubuntu? (`/var/run/reboot-required` exists.)

### Q: Why do most companies run their servers on Linux?
**Mode:** no-ai

Free licence (no per-server cost at scale), open source (you can read and
patch it), stable for long uptimes, fully scriptable from the command line,
small footprint (no GUI needed), strong security model, and the whole cloud
and container stack (Docker, Kubernetes, most databases) is built for it first.
Enterprise distros like RHEL and Ubuntu LTS add long support windows and
security patches.

**Follow-ups:**
- What does LTS mean and why pick it for servers? (Long Term Support: 5+ years of security updates, fewer breaking changes.)
- When would you pick Alpine as a base image, and what can go wrong? (Small images; it uses musl instead of glibc, which breaks some binaries.)

### Q: An AI assistant says: "To check the OS of a running container, run `uname -a`; it shows the container's distro and kernel." Review it.
**Mode:** ai-pair

Half wrong. `uname` asks the kernel, and a container shares the host's kernel,
so `uname -a` shows the host's kernel version and says nothing about the
container's distro. To see the distro inside the container, read
`/etc/os-release` (`docker exec <ctr> cat /etc/os-release`). To verify the
claim yourself, run `uname -r` on the host and inside the container and
compare: they match.

How to say it in the interview: "the AI mixed up kernel and user space. I
checked by comparing both sides; the right command for the distro is
`/etc/os-release`, and `uname -r` is useful for the kernel because it is the
host's."

**Follow-ups:**
- Can a container run a different kernel version than the host? (No; for that you need a VM, e.g. Firecracker or gVisor-style sandboxing.)
- Why does that matter for security? (A kernel bug can let a container escape to the host.)
