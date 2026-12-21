---
id: os-process-states
title: Process states, zombies and orphans
track: os
level: 1
minutes: 40
prerequisites: [os-processes-pcb]
skills: [process-states, state-transitions, suspended-states, linux-process-states, zombie-process, orphan-process, process-reaping]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A process is not always running. Most of its life it is waiting: for the CPU,
for the disk, for a network packet, for you to press a key. The operating system
tracks this with a small label on every process, its **state**. Exam papers and
placement interviews love the state diagram ("draw it and name every arrow"),
and on a real Linux server the same idea shows up as the `STAT` column of `ps`:
a column of `Z` (zombies) or `D` (stuck on disk) tells you exactly what is wrong.

## Picture
![diagram](diagram.d2)

The textbook model has five states and six arrows. Below: how Linux shows the
same ideas in `ps`, and what happens when a parent or a child dies first.

![linux states](diagram-linux.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **railway reservation counter** with **one clerk**.
The clerk can serve only one passenger at a time. Passengers fill a form at the
entrance, take a **token**, stand in the **queue**, and when their token is
called they stand at the **window**. If the clerk says "go and get a photocopy
of your ID card", the passenger walks to the **photocopy shop** and waits there.
When the copy is ready they do **not** walk straight back to the window: they
join the **end of the queue** again. The clerk rings a **bell** every two minutes:
whoever is at the window must step back to the end of the queue so nobody waits
forever. When a passenger is done, they leave a **slip** on the counter for the
person who sent them (their **guardian**), who must come and pick it up.

- process = one passenger
- CPU = the one clerk (a machine with 4 cores has 4 clerks and 4 windows)
- new = filling the form at the entrance (the OS is still building the PCB)
- ready = standing in the queue with a token (can run, just needs the clerk)
- running = standing at the window, being served right now
- waiting (also called blocked) = waiting at the photocopy shop (waiting for disk, network, a key press)
- terminated = finished and walked away
- admitted = the form is accepted and a token is given (new to ready)
- dispatch = the clerk calls "next token!" (ready to running, done by the scheduler)
- timer interrupt = the clerk's bell: "time is up, back of the queue" (running to ready)
- I/O or event wait = sent to the photocopy shop (running to waiting)
- I/O done = the photocopy is ready (waiting to ready, NOT to running)
- exit = the passenger is done (running to terminated)
- suspended = sent to the far waiting hall to free space near the counter (swapped out to disk)
- parent = the guardian who sent the passenger
- zombie = the passenger has left, but the slip is still lying on the counter (exit status not collected)
- wait() = the guardian picks up the slip; only then is the passenger's token number free again
- orphan = a passenger whose guardian went home first
- PID 1 (init) = the station master, who takes charge of every orphan and picks up their slips

The six arrows of the textbook model:

```
arrow                  from      -> to          cause (plain words)                     example
admitted               new       -> ready       OS finished setting up the process      fork() returns, PCB is ready
dispatch               ready     -> running     scheduler picks it for a free CPU       its token is called
interrupt / timeout    running   -> ready       time slice used up, or a more urgent    timer fires after its slice
                                                process woke up (preemption)
I/O or event wait      running   -> waiting     it asked for something slow             read() from disk, sleep(5)
I/O or event done      waiting   -> ready       the slow thing finished                 disk interrupt: data arrived
exit                   running   -> terminated  it finished, or was killed              return from main, kill -9

Arrows that DO NOT exist:
waiting -> running     must queue again in ready first
ready   -> waiting     a process can only ask for I/O while it is running
new     -> running     it must be admitted to ready first
```

🎬 **What the system does, step by step.** One CPU. The shell **bash**
(PID 4000) starts two processes: **Ravi** (PID 4021) reads a file, **Anu**
(PID 4022) does pure arithmetic. Time slice = 10 ms. Watch bash too: waiting for
a child with `wait()` is also a "waiting" state.

```
time   event                                    RUNNING  READY queue    WAITING                  notes
-----  ---------------------------------------  -------  -------------  -----------------------  ---------------------------
0 ms   bash forks Ravi                          bash     -              -                        Ravi NEW (PCB being built)
0 ms   Ravi admitted                            bash     [Ravi]         -
0 ms   bash forks Anu, Anu admitted             bash     [Ravi, Anu]    -
1 ms   bash calls wait() for a child            -        [Ravi, Anu]    [bash: child exit]       bash blocks
1 ms   scheduler dispatches Ravi                Ravi     [Anu]          [bash]
3 ms   Ravi calls read(), the disk is slow      -        [Anu]          [bash, Ravi: disk]       Ravi blocks
3 ms   scheduler dispatches Anu                 Anu      []             [bash, Ravi]
8 ms   disk interrupt: Ravi's data is ready     Anu      [Ravi]         [bash]                   Ravi to READY, not RUNNING
13 ms  timer: Anu used its 10 ms (3 to 13)      -        [Ravi, Anu]    [bash]                   Anu to the back of the queue
13 ms  scheduler dispatches Ravi                Ravi     [Anu]          [bash]
15 ms  Ravi calls exit(0)                       -        [Anu, bash]    -                        Ravi ZOMBIE (PID 4021 and
                                                                                                 status 0 kept); SIGCHLD wakes bash
15 ms  scheduler dispatches Anu                 Anu      [bash]         -
25 ms  timer: Anu used 10 ms (15 to 25)         -        [bash, Anu]    -
25 ms  scheduler dispatches bash                bash     [Anu]          -                        wait() returns 4021 (status 0):
                                                                                                 Ravi REAPED, PID 4021 free again
25 ms  bash calls wait() again                  -        [Anu]          [bash: child exit]
25 ms  scheduler dispatches Anu                 Anu      []             [bash]
27 ms  Anu calls exit(3)                        -        [bash]         -                        Anu ZOMBIE, bash woken
27 ms  scheduler dispatches bash                bash     []             -                        wait() returns 4022 (status 3):
                                                                                                 Anu REAPED
27 ms  bash waits for your next key press       -        []             [bash: keyboard]         CPU idle. Stop.
```

What if bash never calls `wait()`? Ravi and Anu stay in the process table as
zombies (`Z` in `ps`) until bash exits; then PID 1 adopts them and reaps them.

## Learn

### 1. Why a process needs a state
A computer with 4 CPU cores can run at most 4 processes at the same instant, but
a normal Linux laptop has 300 or more processes. Most of them are not doing
anything: a web browser waits for a packet, a shell waits for your key press.
The operating system (OS) must know, for every process, "can this one use the
CPU right now?". That answer is the **process state**, stored in the process
control block (PCB, the per-process record from the previous lesson).

### 2. The five-state model (Galvin)
1. **New**: the process is being created. The OS allocates a PID and builds the PCB.
2. **Ready**: it has everything it needs except the CPU. It sits in the **ready queue**.
3. **Running**: its instructions are executing on a CPU right now. At most one
   process per CPU core is running.
4. **Waiting** (also called **blocked**): it cannot continue until some event
   happens: a disk read finishes, a packet arrives, a timer ends, a child exits.
   Giving it the CPU would be useless.
5. **Terminated**: it has finished. The OS frees its resources.

### 3. The six transitions, one by one
1. **New to ready (admitted).** The PCB is complete; the process joins the ready queue.
2. **Ready to running (dispatch).** The **short-term scheduler** (CPU scheduler)
   picks one ready process and the **dispatcher** gives it the CPU.
3. **Running to ready (interrupt or timeout).** The **timer interrupt** fires
   because the time slice is used up, or a higher-priority process became ready
   (this is called **preemption**). The process could continue but must queue again.
4. **Running to waiting (I/O or event wait).** The process itself asks for
   something slow: `read()`, `sleep()`, `wait()` for a child, a lock.
5. **Waiting to ready (I/O or event completion).** The device raises an
   interrupt, the OS marks the process ready. It goes to the ready queue, not
   straight to the CPU, because another process is probably using the CPU.
6. **Running to terminated (exit).** The process calls `exit()`, returns from
   `main`, or is killed by a signal.

Exam rule to remember: **only a ready process can be dispatched**, and **only a
running process can block or exit**.

### 4. Seven states: suspended (swapped out)
When memory is full, the OS can move a whole process out to disk (this is
**swapping**, done by the **medium-term scheduler**). Stallings' seven-state
model adds two states for this:

| State | Meaning |
|---|---|
| Ready/Suspend | on disk, but would be ready if brought back |
| Blocked/Suspend | on disk and still waiting for its event |

New arrows: blocked to blocked/suspend (**suspend**, swap out),
blocked/suspend to ready/suspend (the **event happened** while on disk),
ready/suspend to ready (**activate**, swap in), ready to ready/suspend
(**suspend**). Linux does not swap whole processes; it swaps single pages
(lesson on virtual memory), so you will not see these states in `ps`.

### 5. Linux states in ps
Linux keeps the state in `task_struct->__state`. `ps -o pid,ppid,stat,comm`
prints it as a letter. Real output from the lab container:

```
    PID    PPID STAT COMMAND
      1       0 Ss   docker-init
    371       1 S    napper
    372       1 T    pauser
    375       1 S    lazy-parent
    378     375 Z    deadkid
    380       1 S    orphan
```

| Letter | Linux name | Textbook state | Notes |
|---|---|---|---|
| R | TASK_RUNNING | running **or** ready | Linux does not separate them: R means "on a CPU or in its run queue" |
| S | TASK_INTERRUPTIBLE | waiting | sleeping; a signal can wake it |
| D | TASK_UNINTERRUPTIBLE | waiting | usually disk or NFS I/O; signals wait until it returns; counts in load average |
| T | stopped | (suspended by a signal) | SIGSTOP, Ctrl+Z (SIGTSTP); resumes on SIGCONT |
| t | tracing stop | (suspended) | stopped by a debugger such as gdb or strace |
| Z | EXIT_ZOMBIE | terminated, not yet reaped | exit status waits for the parent |
| I | TASK_IDLE | waiting | idle **kernel** threads only; not counted in load average |

Extra letters after the first: `s` session leader, `l` multi-threaded,
`+` foreground, `<` high priority, `N` low priority. **New** is never visible:
the kernel builds the task inside `fork()` before anyone can list it.

One surprise from the lab: a stopped (`T`) process that gets SIGTERM does
**not** die. The signal stays pending (`ShdPnd: 0000000000004000` in
`/proc/<pid>/status`: 0x4000 = 1 << 14, the bit for signal 15, SIGTERM) and the process dies the moment it gets
SIGCONT. SIGKILL works at once.

### 6. Zombies: dead but not yet reaped
When a process exits, the kernel frees its memory and closes its files at once.
It keeps only a tiny record: PID, exit status and CPU usage. The parent gets the
signal **SIGCHLD** ("one of your children changed state"). The parent reads the
record with `wait()` or `waitpid()`; this is called **reaping**. Between exit and
reaping the process is a **zombie**.

A zombie uses no CPU and no memory, only a PID. `kill -9` on a zombie does
nothing: it is already dead. To remove it, make the **parent** call `wait()`,
or kill the parent. Thousands of zombies are a real outage: when PIDs run out
(`/proc/sys/kernel/pid_max`, or a container's `pids.max` limit), `fork()` fails
with "Resource temporarily unavailable".

A parent that sets `signal(SIGCHLD, SIG_IGN)` tells Linux "I will never wait":
its children are reaped automatically and never become zombies.

### 7. Orphans and PID 1
An **orphan** is a process whose parent exited first. It keeps running. The
kernel **re-parents** it to the nearest ancestor marked as a **subreaper**
(`prctl(PR_SET_CHILD_SUBREAPER)`, used by `systemd --user`) or, if there is
none, to **PID 1** of its PID namespace. PID 1 (`systemd` on a server,
`docker-init` or `tini` in a container started with `--init`) loops on `wait()`
and reaps every orphan when it exits. That is why killing a zombie's parent
works: the zombie becomes an orphan, PID 1 adopts it and reaps it immediately.

In a container without `--init`, your app is PID 1. If it never calls `wait()`,
orphaned zombies pile up. That is the reason `docker run --init` exists.

### Common mistakes
- Drawing an arrow from waiting straight to running.
- Saying `R` means "running on a CPU". It also means "ready, in the run queue".
- Trying to `kill -9` a zombie. Fix or kill the parent.
- Mixing up zombie (child dead, parent alive and not waiting) with orphan
  (parent dead, child alive).
- Saying a zombie holds memory. It holds only a process-table entry and its PID.

### Cheat sheet
```
new -admitted-> ready -dispatch-> running -exit-> terminated
running -timer/preempt-> ready      running -I/O wait-> waiting -I/O done-> ready
7-state: + ready/suspend, blocked/suspend (swapped out, medium-term scheduler)
ps STAT: R run/ready  S sleep  D disk wait  T stopped  t traced  Z zombie  I idle kthread
zombie = exited, parent has not called wait()   fix: parent waits, or kill the parent
orphan = parent exited first                    adopted by subreaper or PID 1, which reaps it
```

## Do it
Open the lab. In a throwaway Ubuntu container you make one process of each kind:
a sleeper (`S`), a stopped one (`T`), a zombie (`Z`) and an orphan adopted by
PID 1. You find each with `ps -o pid,ppid,stat,comm`, see that SIGTERM does not
end a stopped process, map the letters to the textbook states, and finally clean
up the zombie the right way: by killing its parent.

## Check yourself
Take the quiz: transitions, which arrows do not exist, Linux letters, zombie
versus orphan, and who reaps.

## Interview angle
Expect "draw the process state diagram", "what is a zombie, what is an orphan,
how do you remove a zombie", and "why does `ps` show `D` and why can't you kill
it". Draw the five states first, label all six arrows with their cause, then map
them to `ps` letters. Saying "R covers both ready and running in Linux" and
"kill the parent, PID 1 reaps the zombie" shows you have used a real system.
