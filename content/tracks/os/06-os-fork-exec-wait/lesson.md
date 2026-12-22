---
id: os-fork-exec-wait
title: fork, exec and wait
track: os
level: 1
minutes: 45
prerequisites: [os-process-states]
skills: [fork, copy-on-write, exec-family, wait-waitpid, exit-status, shell-internals, stdio-buffering]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every command you type in a shell, every `docker run`, every worker that nginx or
PostgreSQL starts, is born with the same three system calls: **fork** (make a
copy of me), **exec** (turn the copy into another program) and **wait** (collect
its result). The "how many times is hello printed?" question appears in almost
every Indian placement test and in many product-company OS rounds. Knowing what
fork copies and why output can appear twice also saves you hours of debugging.

## Picture
![diagram](diagram.d2)

The classic question: two `fork()` calls in a loop make four processes.

![two forks](diagram-forks.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **clerk at a government office** works from a
**file folder** full of pages. When the clerk needs help, they go to the
**xerox shop** and make an exact **photocopy of themselves and the folder**:
same pages, same page number they were reading, same open phone lines. Now there
are two clerks. The only difference is a **sticky note**: the original's note
says "my helper is token 4022", the copy's note says "0". The copy usually
throws away all the pages and picks up a **new instruction booklet** (another
program), but keeps the **desk number** and the **phone lines**. When the helper
finishes, they leave a **result slip** with a number from 0 to 255 at the
counter. The original waits at the counter and **picks up the slip**.

- process = a clerk working from a file folder
- memory (code, data, heap, stack) = the pages in the folder
- fork() = photocopy the clerk and the folder; both continue from the same line
- return value of fork = the sticky note: child's PID in the parent, 0 in the child, -1 if the copy failed
- copy-on-write (COW) = the xerox shop's trick: both share the same pages stamped "read only"; a page is really copied only when one of them writes on it
- exec = the copy throws away all pages and takes a new booklet (`/bin/echo`); keeps the desk number (PID) and phone lines (open file descriptors)
- exit(code) = leave a result slip with a number 0 to 255
- killed by a signal = slip says "removed by security, reason 9"
- wait() / waitpid() = the original picks up the slip (and frees the desk number)
- zombie = a slip lying on the counter that nobody picked up yet
- stdout buffer = a notepad on the desk; whatever is written there but not yet sent out gets photocopied too

What each call gives back, and what survives:

```
call                         returns                        consequence
fork()                       child PID (>0) in the parent   both run the next line; use the value to choose
                             0 in the child                 what each copy does
                             -1 in the parent on error      no child was made (EAGAIN: process limit)
execv(path, argv)            nothing on success             old program gone; same PID, same open fds
                             -1 on failure                  you are still the old program: _exit(127)
waitpid(pid, &st, 0)         the PID it reaped              st holds the encoded result; zombie removed
WIFEXITED(st)  WEXITSTATUS(st)   ended with exit(n)?  n      only the low 8 bits: exit(256) -> 0
WIFSIGNALED(st) WTERMSIG(st)     killed by a signal?  sig    shell shows $? = 128 + sig (137 for 9)

exec family letters:  l = arguments as a list    v = arguments as an array (vector)
                      p = search $PATH           e = pass a new environment
execl execlp execle execv execvp execvpe   all are wrappers around one system call: execve
```

🎬 **What the system does, step by step.** Program `demo` is started by the
shell as PID 4021:

```cpp
printf("start\n"); fflush(stdout);
int x = 10;
pid_t p = fork();
if (p == 0) { x = 20; execl("/bin/echo", "echo", "hi", (char*)NULL); _exit(127); }
int st; waitpid(p, &st, 0);
printf("child %d exited with %d, x = %d\n", p, WEXITSTATUS(st), x);
```

Which copy runs first after fork is up to the scheduler; this is one possible order.

```
line / event                        PID 4021 (parent)                 PID 4022 (child)                  memory pages
----------------------------------  --------------------------------  --------------------------------  -------------------------------
printf("start\n"); fflush           prints "start", buffer empty      (does not exist yet)              parent's own pages
int x = 10                          x = 10                                                              page A holds x = 10
fork()                              p = 4022                          p = 0, x = 10, same next line     page A SHARED, both read-only (COW)
if (p == 0)  in parent              false, goes to waitpid            -                                 -
waitpid(4022, &st, 0)               WAITING (blocked on child exit)   -                                 -
if (p == 0)  in child               -                                 true                              -
x = 20  in child                    still x = 10                      write -> page fault -> kernel     page A copied: parent A (x=10),
                                                                      copies page A, then x = 20        child A' (x=20)
execl("/bin/echo", ...)             still waiting                     old pages dropped, echo loaded;   child now has echo's pages
                                                                      PID still 4022, fd 1 still stdout
echo runs                           still waiting                     prints "hi", calls exit(0)        child memory freed
child exit                          gets SIGCHLD, becomes READY       ZOMBIE: PID 4022 + status 0       -
waitpid returns 4022                st = 0 (exit code 0 << 8)         reaped, PID 4022 free             -
printf(... x)                       "child 4022 exited with 0, x = 10"                                  -
```

The classic loop `for (int i = 0; i < 2; i++) fork(); printf("hello\n");`

```
round / event          processes alive (PID: value of i when it reaches the check)     count
start                  4021                                                            1
i = 0: 0 < 2, fork     4021 (i=0) makes 4022 (copy, i=0)                               2
i++ in both            4021 i=1, 4022 i=1
i = 1: 1 < 2, fork     4021 makes 4023, 4022 makes 4024 (copies get i=1)               4
i++ in all four        all four have i = 2
i = 2: 2 < 2? no       loop stops in all four; each prints "hello"                     4 hellos = 2^2
```

What if you forget `fflush(stdout)` and the output goes to a file or a pipe?
`printf("start\n")` sits in the buffer, fork copies the buffer, and **"start" is
printed twice**: once by the parent and once by the child when it exits.

## Learn

### 1. Two steps to start a program
UNIX starts a new program in two separate steps:
1. **fork()**: the running process makes a copy of itself, the **child**.
2. **exec()**: the child replaces its own program with a new one.

Why two steps and not one call "run this program"? Because the child can
change things **between** them: redirect output to a file, change directory,
drop privileges, close file descriptors. That is how `ls > out.txt` works, and
the new program never needs to know about it. (Windows uses one call,
`CreateProcess`, with many parameters instead.)

### 2. fork(): one call, two returns
`fork()` is called once but **returns twice**, once in each process:
- in the **parent** it returns the child's PID (for example 4022),
- in the **child** it returns **0**,
- on failure it returns **-1** in the parent and no child exists (errno `EAGAIN`
  when the process limit is reached, `ENOMEM` when memory is short).

The child gets copies of: the whole address space (code, globals, heap, stack),
the open file descriptors (they point to the **same** open files, so they share
the file offset), the current directory, environment, signal handlers, nice
value. Differences: a new PID, its PPID is the parent, its CPU usage counters
start at zero, pending signals are cleared, and if the parent had threads only
the thread that called `fork()` exists in the child.

### 3. Copy-on-write
Copying 2 GB of memory for every `ls` would be slow and pointless, because the
child calls exec a moment later. So Linux uses **copy-on-write (COW)**:
1. fork copies only the **page tables**; both processes point to the same
   physical pages, now marked read-only.
2. Reading is free for both.
3. The first **write** to a page by either process causes a page fault; the
   kernel copies just that 4 KB page and gives the writer its private,
   writable copy. The other process keeps the original page (when it is the
   last user of that page, its next write just makes it writable, no copy).
4. If the child calls exec, the shared pages are dropped and almost nothing was
   ever copied.

(`vfork()` goes further: the child borrows the parent's memory and the parent is
paused until the child calls exec or `_exit`. `posix_spawn()` wraps the
fork-and-exec pattern in one call.)

### 4. exec: same process, new program
The **exec family** loads a new program into the current process. On success it
**never returns**: the code that called it is gone. What is **kept**: the PID and
PPID, open file descriptors (except those marked close-on-exec, `O_CLOEXEC`),
current directory, user IDs, ignored signals. What is **replaced**: code, data,
heap, stack, memory mappings; caught signal handlers are reset to default
(the handler code no longer exists).

```c
char *args[] = {"ls", "-l", "/tmp", NULL};
execvp("ls", args);      /* v: array, p: search $PATH */
perror("execvp");        /* runs only if exec FAILED */
_exit(127);              /* 127 = "command not found", like a shell */
```

### 5. exit and wait
A process ends with `exit(code)` (flushes stdio buffers, runs `atexit`
handlers) or `_exit(code)` (straight to the kernel). Only the **low 8 bits** of
the code reach the parent: `exit(300)` gives 44, `exit(256)` gives 0.

The parent collects the result with `wait(&st)` (any child) or
`waitpid(pid, &st, options)` (a specific child; `-1` means any; `WNOHANG` means
do not block). `st` is an encoded number. Always decode it with the macros:

| Macro | Meaning | Example `st` | Value |
|---|---|---|---|
| `WIFEXITED(st)` | ended normally? | 768 | true |
| `WEXITSTATUS(st)` | its exit code | 768 | 3 (768 = 3 << 8) |
| `WIFSIGNALED(st)` | killed by a signal? | 9 | true |
| `WTERMSIG(st)` | which signal | 9 | 9 (SIGKILL) |

Until the parent waits, the dead child is a **zombie** (previous lesson).

### 6. How a shell runs `ls -l > out.txt`
1. Read the line and split it: program `ls`, arguments `-l`, redirect to `out.txt`.
2. `fork()`. The child continues at step 3, the parent at step 6.
3. Child: `open("out.txt", O_WRONLY|O_CREAT|O_TRUNC, 0644)` gives fd 3.
4. Child: `dup2(3, 1)` makes fd 1 (stdout) point to out.txt; `close(3)`.
5. Child: `execvp("ls", ...)`. ls starts, writes to fd 1, so into out.txt.
6. Parent: `waitpid(child, &st, 0)`, then sets `$?` to `WEXITSTATUS(st)`, or to
   `128 + WTERMSIG(st)` if it was killed, and prints the next prompt.
7. For `cmd &` the parent skips the wait and reaps the child later when SIGCHLD arrives.

`cd` cannot be a separate program: a child changing its own directory would not
change the shell's. So `cd`, `export` and `exit` are **builtins** run inside the
shell process.

### 7. The counting question
`for (i = 0; i < n; i++) fork();` doubles the number of processes every round,
because every existing process forks: 1, 2, 4, ... **2^n processes in total,
2^n - 1 of them new**. A `printf("hello\n")` after the loop prints 2^n times.
Worked variants:

| Code | Processes | Why |
|---|---|---|
| `fork(); fork(); fork();` | 8 | 2^3 |
| `if (fork() == 0) fork();` | 3 | only the child forks again |
| `if (fork() > 0) fork();` | 3 | only the parent forks again |
| `fork() && fork();` | 3 | `&&` stops in the child, where the first fork returned 0 |

### 8. The buffering trap
`printf` writes into a **buffer** in your process's memory, not straight to the
screen. To a terminal stdout is **line-buffered** (flushed at every newline); to
a file or pipe it is **fully buffered** (flushed when about 4 KB are collected or
at exit). fork copies the buffer. Real output of
`printf("hello\n"); fork(); return 0;`:

```
$ ./hello            (terminal: line-buffered, flushed before fork)
hello
$ ./hello | cat      (pipe: fully buffered, the buffer is copied)
hello
hello
```

Fixes: `fflush(stdout)` (C) or `cout.flush()` (C++) **before** fork, and end
children with `_exit()`, which does not flush the copied buffers. The lab's
`main` uses `ios::sync_with_stdio(false)` (common in contest code), so `cout` has
its own buffer and you must flush it yourself.

### Common mistakes
- Thinking the child starts from `main` again. It continues from the line after `fork()`.
- Expecting a variable changed in the child to change in the parent. They are separate copies.
- Code after a successful exec "should run". It never does.
- Printing `st` directly instead of `WEXITSTATUS(st)` (you get 768, not 3).
- Forgetting `exit` or `_exit` in a child branch, so the child runs the parent's loop too.
- No `waitpid`, so zombies pile up.

### Cheat sheet
```
fork: parent gets child PID, child gets 0, error -1     COW: pages shared until written
exec: replaces program, keeps PID + fds, returns only on error
wait/waitpid -> WIFEXITED/WEXITSTATUS, WIFSIGNALED/WTERMSIG; exit code is 8 bits
shell: fork -> (child) redirect, exec  | (parent) waitpid -> $?
n forks in a loop: 2^n processes, 2^n - 1 children     flush before fork, _exit in children
```

## Do it
Lab "A mini job runner": write the parts of a tiny shell. Decode wait statuses,
fork and wait for one job, exec real programs (`/bin/echo`, `/bin/false`), start
a batch of children and reap them in order, and prove the 2^n rule by counting
processes through a pipe. The tests catch a missing flush before fork.

## Check yourself
Take the quiz: fork return values, counting puzzles, exec, status macros and the
buffering trap.

## Interview angle
Expect "what does fork return", "how many times is hello printed", "difference
between fork and exec", "what is copy-on-write", and "how does a shell run a
command". Draw the timeline (parent waits, child execs) and say the numbers:
child PID in the parent, 0 in the child, -1 on error; 2^n processes. In an
AI-pair round you may get AI-written fork code with a missing `_exit` or
`waitpid`; see the interview part.
