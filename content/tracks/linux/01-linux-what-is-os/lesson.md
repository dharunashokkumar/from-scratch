---
id: linux-what-is-os
title: What an OS, kernel and shell are
track: linux
level: 0
minutes: 15
prerequisites: []
skills: [os-layers, kernel, shell, distributions, everything-is-a-file]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Almost every server you will touch at work runs Linux: cloud VMs, Docker
containers, Kubernetes nodes. Before you learn commands, you need a map of
what you are talking to. When something breaks, the first question is often
"which layer is this?": the program, the kernel, or the hardware.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A computer is a **restaurant**. The kitchen has a
stove, a counter, a store room and a delivery door. Only the **head chef** may
touch them. You sit at the **order window**, tell a **waiter** what you want,
the waiter calls a **cook**, and the cook must ask the head chef on a small
**order slip** for every burner and every jar. The head chef also keeps a
**whiteboard** that shows, right now, who is cooking what.

- hardware = the kitchen itself: stove (CPU), counter space (RAM), store room (disk), delivery door (network card)
- kernel = the head chef (the only one who touches the kitchen, decides who cooks when, guards the store room)
- program (`ls`, `cat`, `nginx`) = a cook who does one job but owns nothing
- system call (syscall) = an order slip from a cook to the head chef ("open jar X", "give me 100 grams", "put this on the plate")
- process = one cook working right now; PID = that cook's ticket number
- shell (`bash`) = the waiter: reads your order, finds the right cook, brings back the result
- terminal = the order window: where you type and where the plate (text) comes out
- command = your order (`uname -r`)
- distribution (distro) = the restaurant brand: same head chef, its own menu, furniture and supplier (package manager)
- `/proc` = the head chef's whiteboard: nothing on it is stored in the store room, it is written fresh each time you look
- "everything is a file" = every jar, dial and the whiteboard sit on the same labelled shelves, so one pair of hands (`cat`, `ls`) works on all of them

The layers, and what you see when each one breaks:

```
layer          plain meaning                     if it breaks
-------------  --------------------------------  ------------------------------------------
hardware       the kitchen itself                nothing runs; disk or RAM errors in the kernel log
kernel         head chef, owns the hardware      whole machine stops ("kernel panic"), every program dies
system call    an order slip                     the program gets an error code, e.g. "No such file or directory"
program        a cook (ls, cat, nginx)           only that program fails; the others keep going
shell          the waiter (bash)                 you lose your prompt; the machine keeps running
terminal       the order window                  close it and the shell inside it ends; the server keeps running
distro         the restaurant brand              commands and package manager differ a little; kernel is the same
```

🎬 **What the system does, step by step.** File `/lab/marks.txt` holds two
lines, `Ravi 85` and `Anu 92` (15 bytes). The shell is bash, PID 7. You type
`cat /lab/marks.txt` and press Enter.

```
event (who does it)                          state after it
-------------------------------------------  ------------------------------------------------
you type the line, press Enter (you)         terminal hands "cat /lab/marks.txt" to bash (PID 7)
bash splits the line at spaces               word 1 = cat (command), word 2 = /lab/marks.txt (argument)
bash looks up "cat"                          not an alias, not a builtin -> /usr/bin/cat found in $PATH
bash asks the kernel for a new process       new process PID 181 starts running /usr/bin/cat; bash waits
cat: openat("/lab/marks.txt", read-only)     kernel checks the path and permissions -> handle 3 given to cat
cat: read(3, up to 131072 bytes)  round 1    kernel copies 15 bytes "Ravi 85\nAnu 92\n" from disk into cat
cat: write(1, 15 bytes)                      kernel sends them to the terminal -> screen shows two lines
cat: read(3, ...)                 round 2    kernel returns 0 bytes = end of file -> cat's loop stops
cat: close(3)                                handle 3 handed back to the kernel
cat: exit_group(0)                           PID 181 is gone; it left exit status 0 (success)
bash wakes up                                $? = 0; bash prints the prompt again and waits

same again with cat /lab/nope.txt:
cat: openat("/lab/nope.txt")                 kernel answers -1 ENOENT (no such entry)
cat prints the error, exits 1                screen: "cat: /lab/nope.txt: No such file or directory"; $? = 1
```

Notice that `cat` never touched the disk or the screen itself. Every real
action was an order slip to the kernel.

What if you run `uname -r` inside a Docker container and expect it to say
"Ubuntu 24.04"? You get the **host's** kernel version (for example
`6.18.44-fc-v3140`), because a container has no kernel of its own; the distro
lives in `/etc/os-release`.

## Learn

### 1. Hardware, and why programs may not touch it

A computer is **hardware**: the CPU (the chip that runs instructions), memory
(RAM, fast storage that is wiped at power off), disk (slow storage that
survives a reboot) and a network card. Programs cannot safely touch hardware
directly. If they could, one buggy program could overwrite another program's
memory, read anyone's files, or crash the whole machine.

So the CPU has two modes:
1. **Kernel mode**: may do anything, touch any memory or device.
2. **User mode**: may only use its own memory. Anything else must be asked for.

Only the kernel runs in kernel mode. Every program you start (`ls`, `bash`,
`nginx`, `python`) runs in user mode.

### 2. The kernel and its four jobs

The **operating system (OS)** is the layer between hardware and programs. Its
core is the **kernel**: the one program that is always running, owns the
hardware, and shares it out. It has four big jobs:

| Job | Plain meaning | Example |
|---|---|---|
| Processes | decide which program runs on which CPU, and for how long | 300 programs share 4 CPUs by taking turns of a few milliseconds |
| Memory | give each program its own memory and keep them apart | program A cannot read program B's passwords |
| Files and devices | turn "open /etc/hosts" into blocks on a disk | the same `read` works for a disk, a USB stick or a network share |
| Network | send and receive packets for every program | your browser and `apt` share one network card |

On top of all four it checks **permissions**: who may read which file, who
may stop which process.

### 3. System calls: the order slips

Programs ask the kernel for help through **system calls** (syscalls): small,
fixed requests like "open this file", "read 100 bytes", "start a new program".
Linux has a few hundred of them, and every program uses the same set.

```
you  ->  shell  ->  program (ls)  --syscall-->  kernel  ->  disk
```

You can watch them with a tool called `strace` (install it with
`apt install strace`). Here is real output, trimmed to the interesting lines,
for `cat` reading a file that holds `Ravi 85`:

```
$ strace -e trace=execve,openat,read,write,close cat /lab/marks.txt
execve("/usr/bin/cat", ["cat", "/lab/marks.txt"], ...) = 0
openat(AT_FDCWD, "/lab/marks.txt", O_RDONLY) = 3
read(3, "Ravi 85\n", 131072)            = 8
write(1, "Ravi 85\n", 8)                = 8
read(3, "", 131072)                     = 0
close(3)                                = 0
```

Read it line by line:
1. `execve` makes the new process run the program `/usr/bin/cat`.
2. `openat` asks to open the file read-only. The kernel answers `3`: a
   **file descriptor**, a small number that means "the file you opened".
3. `read(3, ...)` asks for up to 131072 bytes. The kernel returns 8.
4. `write(1, ...)` writes to descriptor 1, which is the screen
   (standard output).
5. The second `read` returns 0. Zero means end of file, so `cat` stops.

`strace -c cat /lab/marks.txt` counts them: in our run this tiny command made
44 system calls, most of them to load libraries before the real work started.

### 4. Linux is a kernel; a distro is the whole bundle

**Linux** is, strictly, just a kernel, started by Linus Torvalds in 1991. To
get a usable system you add tools (ls, cp, bash), a package manager and
defaults. That bundle is a **distribution** (distro):

| Distro | Family | Where you meet it |
|---|---|---|
| Ubuntu | Debian | cloud VMs, laptops, most tutorials |
| Debian | Debian | stable servers, many Docker images |
| RHEL, Rocky, Alma | Red Hat | banks, enterprises |
| Alpine | own | tiny Docker images |

All of them share the same kernel and almost the same commands, so what you
learn here works everywhere. The biggest difference you will feel is the
**package manager** (the tool that installs software): `apt` on Debian and
Ubuntu, `dnf` on the Red Hat family, `apk` on Alpine. Labs in this track use
**Ubuntu 24.04**.

**Why servers run Linux:** it is free, open source (you can read and fix the
code), runs for years without a reboot, is scriptable end to end, and every
cloud and container tool is built for it first.

### 5. Terminal, shell, command

Three words people mix up:

| Word | What it is | Example |
|---|---|---|
| terminal | the window that shows text and takes your keys | GNOME Terminal, Windows Terminal, an SSH session |
| shell | the program inside it that reads your line and runs it | bash, zsh, sh |
| command | what you ask the shell to run | `uname -r`, `ls /etc` |

What happens when you type a command, in order:
1. The terminal sends your keys to the shell.
2. The shell splits the line into words and finds the program.
3. The shell asks the kernel to start a new process running that program.
4. The program makes system calls; the kernel does the real work.
5. The program exits with a number (0 = success). The shell stores it in `$?`
   and shows the prompt again.

### 6. Everything is a file

Linux shows many things as files in one tree: your documents, but also
devices and live kernel information. The same tools (`cat`, `ls`) work on all
of them.

- `/dev/null` is a device that throws away whatever you write to it.
  `ls -l /dev/null` shows `crw-rw-rw- 1 root root 1, 3 ...`; the `c` means
  "character device", not a normal file.
- `/proc/cpuinfo` is not stored on disk. `ls -l` says its size is `0`, yet
  `cat` prints pages of text, because the kernel writes it fresh each time you
  read it.
- `/proc/1/` describes process number 1, the first program the kernel starts.
  `cat /proc/1/comm` prints its name. On a normal server that is `systemd`; in
  a plain Docker container it is whatever the container started first (in our
  lab, `docker-init`).
- `/proc/sys/kernel/hostname` holds the machine's name. It prints the same
  thing as `uname -n`.

### 7. Your first commands, with real output

```
$ uname -r                      # kernel release
6.18.44-fc-v3140
$ grep -E '^(ID|VERSION_ID)=' /etc/os-release
VERSION_ID="24.04"
ID=ubuntu
$ nproc                         # CPUs you may use
4
$ echo $SHELL                   # your login shell
/bin/bash
$ head -n 1 /etc/passwd
root:x:0:0:root:/root:/bin/bash
```

Your numbers will differ: the kernel version depends on the host, and `nproc`
on how many CPUs the machine (or container) may use.

`/etc/passwd` has one line per user, with seven fields split by `:`. For root:

```
root : x : 0 : 0 : root : /root : /bin/bash
name  pw  UID GID comment  home    login shell (field 7)
```

The `x` means the real password hash is kept elsewhere (`/etc/shadow`).

### 8. Two surprises

- **A container shares the host's kernel.** `uname -r` in a container prints
  the host's kernel, not Ubuntu's. Only `/etc/os-release` tells you the distro.
  This is why containers start in milliseconds: no kernel has to boot.
- **The shell is not Linux.** You can swap bash for zsh and nothing about the
  kernel changes. If your prompt freezes, the server may be perfectly fine.

## Do it
Open the lab: you will ask the kernel and the distro about themselves, find
root's shell in `/etc/passwd`, and read live data straight out of `/proc`.

## Check yourself
Take the quiz: the layers, what a distro is, and terminal vs shell vs command.

## Interview angle
"What is the difference between the kernel and the shell?" and "what happens
when you type a command?" are classic warm-ups. A crisp answer names the
layers and system calls. Bonus points for knowing that a container shares the
host's kernel.
