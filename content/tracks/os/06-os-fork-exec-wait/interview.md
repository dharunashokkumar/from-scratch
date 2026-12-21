### Q: What is the difference between fork and exec? Why does UNIX keep them separate?
**Mode:** no-ai

- `fork()` creates a **new process** that is a copy of the caller. It returns
  twice: the child's PID in the parent, 0 in the child, -1 on error.
- `exec()` creates **no** process. It replaces the program running in the
  current process: new code, data, heap and stack, but the same PID and the same
  open file descriptors. On success it never returns.

They are separate so the child can prepare its environment between the two
calls: redirect stdin/stdout with `dup2`, close fds, change directory, set
limits, drop privileges, join a namespace or cgroup. The program that is exec'd
does not need to know any of it. That is how a shell implements `>`, `<` and `|`.

**Follow-ups:**
- What is kept across exec? (PID, PPID, open fds without O_CLOEXEC, cwd, user IDs, ignored signals. Caught handlers are reset because their code is gone.)
- What do posix_spawn and vfork give you? (A cheaper fork-then-exec: vfork shares memory and pauses the parent until exec; posix_spawn wraps the pattern in one call.)

### Q: How many times does each program print hello?
**Mode:** no-ai

```c
/* A */ for (int i = 0; i < 4; i++) fork();  printf("hello\n");
/* B */ if (fork() == 0) fork();             printf("hello\n");
/* C */ printf("hello");  fork();  printf("\n");
```

- **A: 16.** Each round every process forks, so 2^4 = 16 processes print.
- **B: 3.** Parent forks a child; only the child (where fork returned 0) forks
  again. Parent + child + grandchild = 3.
- **C: "hello" twice.** There is no newline, so "hello" is still in the stdio
  buffer when fork copies the memory. Both processes then print "\n" and flush:
  you see `hello` on two lines. With output to a pipe or file this happens even
  when the string ends in `\n`, because stdout is then fully buffered.

Fix for C: `fflush(stdout)` before `fork()`.

**Follow-ups:**
- How many new processes does A create? (2^4 - 1 = 15.)
- `fork() || fork();` how many processes? (3: the parent's first fork returns a PID, so || stops; the child gets 0 and forks again.)

### Q: What is copy-on-write and where does it matter in production?
**Mode:** no-ai

After `fork()` the kernel copies only the page tables. Parent and child map the
same physical pages, marked read-only. When either writes to a page, the CPU
raises a page fault, the kernel copies that one page (usually 4 KB) for the
writer, and both continue. Fork of a 10 GB process therefore takes milliseconds,
and fork-then-exec copies almost nothing.

Where it bites: **Redis** saves snapshots (BGSAVE) by forking and writing the
child's frozen view to disk. If clients keep writing during the save, every
touched page gets copied, and memory use can approach double. Redis docs
recommend `vm.overcommit_memory = 1` and disabling transparent huge pages,
because with 2 MB huge pages one small write copies 2 MB.

**Follow-ups:**
- Why does fork in a multi-threaded program need care? (Only the calling thread is copied; a lock held by another thread stays locked forever in the child. Call only async-signal-safe functions until exec.)
- How can you see COW happening? (Watch minor page faults, for example with /usr/bin/time -v or perf stat -e page-faults.)

### Q: How does a shell run `ls -l | wc -l`?
**Mode:** no-ai

1. `pipe(fd)` gives fd[0] (read end) and fd[1] (write end).
2. Fork child 1: `dup2(fd[1], 1)` (stdout into the pipe), close both pipe fds,
   `execvp("ls", ...)`.
3. Fork child 2: `dup2(fd[0], 0)` (stdin from the pipe), close both pipe fds,
   `execvp("wc", ...)`.
4. Parent closes **both** pipe ends, then `waitpid` for both children; `$?` is
   wc's status (the last command), unless `set -o pipefail`.

The classic bug: if the parent or wc keeps the write end open, wc never sees end
of file and hangs forever.

**Follow-ups:**
- Why must cd be a builtin? (A child changing its own directory cannot change the parent shell's.)
- What does $? show when the command was killed by SIGKILL? (137 = 128 + 9.)

### Q: An AI wrote this to process 3 files in parallel. It does the work 7 times. Find the bug.
**Mode:** ai-pair

```c
for (int i = 0; i < 3; i++) {
    pid_t p = fork();
    if (p == 0) {
        process_file(files[i]);
    }
}
while (wait(NULL) > 0) {}
```

The child never exits, so after `process_file` it **continues the loop** and
forks again. Child for i = 0 forks for i = 1 and 2, and so on: 2^3 = 8
processes in total, and `process_file` runs 1 + 2 + 4 = 7 times
(file 0 once, file 1 twice, file 2 four times).

Fix:
```c
if (p < 0) { perror("fork"); break; }
if (p == 0) { process_file(files[i]); _exit(0); }   /* _exit: no double flush */
```

How to verify the AI's fix: count runs (each child appends its PID and `i` to a
log; expect exactly 3 lines), check `ps` shows no zombies after the loop, and
test the error path with a low limit (`ulimit -u`).

**Follow-ups:**
- Why `_exit` and not `exit` in the child? (exit flushes stdio buffers copied from the parent and runs atexit handlers, so output can be duplicated.)
- How would you get each child's exit code? (waitpid in a loop and WIFEXITED/WEXITSTATUS; keep a pid-to-file map to report which file failed.)

### Q: You ask an AI for a C function `run_with_timeout(argv, seconds)`. What do you check before using it?
**Mode:** ai-pair

Checklist for the AI's code:
1. **fork error**: `-1` handled, no child assumed.
2. **exec failure**: after `execvp` the child must `_exit(127)` (or 126). Without
   it the child runs the parent's code.
3. **Waiting**: a loop of `waitpid(pid, &st, WNOHANG)` with a short sleep, or
   better a timer/`sigtimedwait`/pidfd with `poll`. It must not busy-spin.
4. **Timeout path**: send SIGTERM, wait a grace period, then SIGKILL, and then
   **still call waitpid** so the child does not stay a zombie.
5. **Status decoding**: uses WIFEXITED/WEXITSTATUS and WIFSIGNALED/WTERMSIG,
   not the raw number.
6. **EINTR**: `waitpid` may return -1 with errno EINTR when a signal arrives; retry.
7. **Grandchildren**: if the program spawns its own children, killing one PID
   leaves them running; put the child in its own process group (`setpgid(0, 0)`)
   and kill the group with `kill(-pid, SIGTERM)`.

Test it with `sleep 10` and a 1-second timeout (expect "killed by signal 15"),
`false` (exit 1), and a missing program (127).

**Follow-ups:**
- What is a pidfd and why is it nicer? (A file descriptor for a process, from pidfd_open or clone3; you can poll it for exit and signal it without PID reuse races.)
- Is there a standard tool for this? (coreutils timeout: timeout -k 5 30 cmd sends TERM after 30 s and KILL 5 s later.)
