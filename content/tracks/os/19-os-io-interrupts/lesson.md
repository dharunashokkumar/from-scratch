---
id: os-io-interrupts
title: I/O, interrupts, DMA and disk scheduling
track: os
level: 2
minutes: 50
prerequisites: [os-file-systems]
skills: [io-devices, device-drivers, polling-interrupts-dma, interrupt-handling, traps-exceptions, blocking-nonblocking-async-io, epoll, page-cache, disk-scheduling]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A CPU runs a billion instructions in the time a hard disk needs for one seek.
How the OS hides that gap (interrupts instead of waiting, DMA instead of copying
byte by byte, caches, and clever ordering of disk requests) is a standard part
of every OS syllabus. Campus tests love the disk-scheduling numericals (FCFS,
SSTF, SCAN, C-SCAN, LOOK, C-LOOK with the queue 98, 183, 37, ...). Backend
interviews ask the modern half: blocking vs non-blocking I/O, why nginx and
Node use **epoll**, and what a high **softirq** count in `top` means.

## Picture
![diagram](diagram.d2)

The disk head's path for SCAN (moving toward 0) and C-SCAN (moving up), head
at 53:

![disk](diagram-disk.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A hostel **warden** (the CPU) is busy with paperwork.
The hostel's **storeroom keeper** (a device controller) works at the end of a
long corridor of 200 numbered rooms (the disk's cylinders), pushing a
**trolley** (the disk head). The warden can learn that a delivery is ready in
three ways: walk to the storeroom again and again to ask (polling), keep
working until the keeper **rings the bell** (an interrupt), or let a **delivery
boy** carry all the boxes straight into the warden's cupboard and ring the bell
only once, when everything is in place (DMA). The keeper does not visit rooms
in the order the slips arrived; like a **lift** in a building, he sweeps up and
down the corridor to save walking.

- I/O device = the storeroom with its goods (disk, network card, keyboard)
- device controller = the storeroom keeper (hardware with its own small registers and buffer)
- device driver = the instruction sheet the warden uses to talk to this particular keeper (kernel code)
- polling = the warden keeps walking over to ask "ready yet?" (wastes the warden's time)
- interrupt = the bell: the keeper rings, the warden pauses, deals with it, goes back to work
- interrupt vector table (IDT on x86) = the list on the wall: "bell number N -> do this"
- top half = the warden quickly notes "delivery arrived" and silences the bell
- bottom half (softirq, tasklet, workqueue) = the slower unpacking, done a little later
- DMA = the delivery boy who carries the boxes himself; the warden is told once, at the end
- trap / exception = the warden makes a mistake in his own paperwork (divide by zero, page fault, a system call)
- buffer = the waiting table outside the storeroom where boxes sit for a moment
- page cache = the warden's cupboard of recently used goods: no walk needed next time
- spooling = the queue of slips at the photocopy shop; one machine, many customers
- disk head seek = the trolley rolling from room to room (the slow part)
- disk scheduling = the order in which the keeper visits the rooms

Ways to move data and ways to order the disk requests:

```
transfer method   who moves each byte        CPU cost                    used for
polling           CPU, checks a status bit   high: busy-waits            very fast devices, NVMe/NIC busy-poll modes
interrupt-driven  CPU, after each interrupt  medium: one IRQ per chunk   keyboard, serial port
DMA               DMA engine / the device    low: one IRQ per transfer   disks, network cards, GPUs

disk order   plain meaning                                   classic total (head 53)
FCFS         in arrival order                                 640, fair but slow
SSTF         always the nearest request                       236, far requests can starve
SCAN         lift: sweep to the END, turn, sweep back        236 toward 0 (331 moving up)
C-SCAN       sweep up to the end, jump to 0, sweep up again   382 moving up (jump counted), even waiting times
LOOK         like SCAN but turn at the last request          299 moving up
C-LOOK       like C-SCAN but jump only to the lowest request  322 moving up (jump counted)
```

🎬 **What the system does, step by step.** Process `report` (PID 4021) calls
`read(fd, buf, 4096)` for block 8800 of a file on a hard disk. The block is not
in the page cache.

```
event                                        state after it
-------------------------------------------  -------------------------------------------------------------
read() system call (a trap into the kernel)  CPU in kernel mode; VFS -> ext4 -> block 8800 needed
page cache lookup                            miss: block not in RAM. A free page frame F is reserved
block layer queues the request               I/O scheduler queue: [block 8800]; report (4021) state: BLOCKED (D)
driver programs the DMA engine               controller registers: source = disk block 8800,
                                             destination = frame F, count = 4096 bytes, "go"
scheduler runs another process               CPU runs PID 3870 (a compile job). The disk works on its own
disk seeks and reads, DMA copies             bytes flow disk -> controller buffer -> RAM frame F, no CPU involved
DMA done: device raises IRQ 36               CPU finishes its current instruction, saves registers,
                                             looks up the handler for this vector, jumps to it
top half (hard IRQ handler)                  reads the device status (OK), acknowledges the IRQ,
                                             marks request done, raises the BLOCK softirq. Microseconds
bottom half (BLOCK softirq)                  completes the request: page F marked up to date in the page cache,
                                             report (4021) moved from BLOCKED to READY
scheduler picks report again                 kernel copies 4096 bytes from frame F to buf, read() returns 4096
second read() of the same block              page cache HIT: copy from RAM, no disk, no interrupt
```

What if the driver used polling instead of DMA and an interrupt? The CPU would
spend the whole seek (several milliseconds, millions of instructions) spinning
on a status bit, and PID 3870 would get no CPU time at all.

## Learn

### 1. Devices, controllers and drivers

An **I/O device** is anything outside the CPU and RAM: disk, SSD, network card,
keyboard, GPU. Each has a **device controller**: a small piece of hardware with
**registers** (status, command, data-in, data-out) and often its own buffer and
a small processor. The **device driver** is kernel code that knows that one
controller's registers and protocol, and offers the rest of the kernel a
standard interface (block device, network device, character device). On Linux,
`lspci -k` shows which driver handles each PCI device.

The CPU reaches a controller's registers in one of two ways:
1. **Port-mapped I/O**: a separate small address space of I/O ports, reached
   with special instructions (`in`, `out` on x86). Legacy devices (serial port
   at 0x3f8, PS/2 keyboard) still use it. See `/proc/ioports`.
2. **Memory-mapped I/O (MMIO)**: the registers appear at physical memory
   addresses, and ordinary load and store instructions reach them. All modern
   PCIe devices use it (their BARs, base address registers). See `/proc/iomem`.

### 2. Polling, interrupts and DMA

1. **Polling** (busy-waiting): the CPU reads the status register in a loop until
   "ready". Simple and fastest for an operation that finishes in a few
   microseconds, wasteful for anything slow.
2. **Interrupt-driven I/O**: the CPU starts the operation and goes on with other
   work. The controller signals an **interrupt** when done. Good for slow or rare
   events (a key press). Bad if every byte raises one: 1 GB at one interrupt per
   byte would drown the CPU.
3. **DMA (Direct Memory Access)**: the CPU tells a DMA engine (usually inside the
   device today, "bus mastering") the source, destination and byte count; the
   device copies straight into RAM and raises **one** interrupt at the end. The
   CPU's only work is the setup and the completion.

Modern high-speed devices mix them: NVMe and network drivers (Linux NAPI)
switch from interrupts to polling under heavy load, because then data is always
waiting and interrupts would only add cost.

### 3. Interrupt handling, step by step

1. The device raises an interrupt. Old PCs had numbered IRQ lines (IRQ 1 =
   keyboard); PCIe devices send **MSI/MSI-X** messages, routed by the **APIC**
   (interrupt controller) to one CPU.
2. The CPU finishes the current instruction, saves the instruction pointer and
   flags (on the kernel stack) and switches to kernel mode. On x86 Linux,
   maskable interrupts stay off on this CPU while the top half runs.
3. It uses the **vector number** (0-255 on x86) as an index into the **interrupt
   vector table**; on x86 it is the **IDT** (Interrupt Descriptor Table). Vectors
   0-31 are CPU exceptions (0 divide error, 13 general protection fault, 14 page
   fault); the rest serve devices and inter-processor interrupts.
4. The **top half** (hard IRQ handler) runs: very short, cannot sleep. It reads
   the status, acknowledges the device, and schedules the rest.
5. The **bottom half** does the slower work with interrupts enabled. Linux has
   three kinds: **softirqs** (a fixed set: TIMER, NET_RX, NET_TX, BLOCK, SCHED,
   RCU and a few more), **tasklets** (built on softirqs), and **workqueues**
   (run in kernel threads and may sleep). When softirqs pile up, per-CPU kernel
   threads `ksoftirqd/N` take over; their CPU time shows as `si` in `top`.
6. Return from interrupt: restore the saved state, continue the interrupted
   program (or switch to another one if the scheduler decided so).

Real counters from a 4-CPU VM (each column counts per CPU since boot):

```
$ head -1 /proc/interrupts; grep -E 'virtio1-req|LOC:' /proc/interrupts
           CPU0       CPU1       CPU2       CPU3
 36:          0          0          0      44015 PCI-MSIX-0000:00:02.0   1-edge      virtio1-req.0
LOC:     166200     163248     170816     169105   Local timer interrupts

$ cat /proc/softirqs
                    CPU0       CPU1       CPU2       CPU3
          HI:          0          0          0          0
       TIMER:      13475      11070      12095      11868
      NET_TX:         22         22         23         26
      NET_RX:       4790       2541      38680      37513
       BLOCK:        143       1323        145      44066
...
```

Read it like this: the disk `virtio1` (IRQ 36) interrupts only CPU3, and the
BLOCK softirq runs mostly on CPU3 too. All the network receive work lands on
CPU2 and CPU3. If one CPU is at 100% `si` while others idle, spread the load
(IRQ affinity in `/proc/irq/N/smp_affinity`, `irqbalance`, or RSS queues on the
network card).

### 4. Interrupts vs traps vs exceptions

| | Interrupt | Trap / exception |
|---|---|---|
| Cause | outside the CPU (a device, a timer) | the instruction now running |
| Timing | asynchronous: any moment | synchronous: always at the same instruction |
| Examples | disk done, packet arrived, timer tick | divide by zero, page fault, breakpoint, system call |
| After the handler | continue the interrupted program | retry the instruction (page fault), skip past it (syscall), or kill the program (SIGSEGV, SIGFPE) |

A system call is a deliberate trap: on x86-64 Linux the `syscall` instruction.

### 5. Blocking, non-blocking and asynchronous I/O

1. **Blocking**: `read()` puts the process to sleep until data is there. Simple
   code; one thread per connection.
2. **Non-blocking** (`O_NONBLOCK`): `read()` returns at once with the data or
   with the error `EAGAIN` ("nothing yet, try later").
3. **I/O multiplexing**: one thread waits on many descriptors at once.
   `select` and `poll` pass the whole list every call (cost grows with the number
   of descriptors). **epoll** registers descriptors once (`epoll_ctl`) and
   `epoll_wait` returns only the ready ones, so 10,000 idle connections cost
   almost nothing. nginx, Redis, Node.js and Go's network poller use it.
4. **Asynchronous I/O**: you submit the request and get told when it is
   **complete** (data already in your buffer). Linux **io_uring** (kernel 5.1,
   2019) does this with two ring buffers shared with the kernel: a submission
   queue and a completion queue, so many operations need no system call each.

### 6. Buffering, caching and spooling

- **Buffering**: a memory area that holds data in transit, to handle a speed
  difference (network faster than the disk write), a size difference (packets vs
  blocks), or to give copy semantics (the data `write()` takes is copied, so you
  may reuse your buffer). Double buffering: fill one while the other drains.
- **Caching**: keeping a copy of data that may be used again. Linux keeps file
  blocks in the **page cache**; that is the `buff/cache` column of `free -h`, and
  it is given back when programs need RAM.
- **Spooling**: a queue on disk for a device that can serve one job at a time,
  such as a printer (`/var/spool/cups`). Each job is written completely, then
  the spooler feeds them to the printer one by one.

### 7. Disk scheduling, worked example

A hard disk's time for one request = **seek** (move the head to the cylinder,
a few ms) + **rotational latency** (wait for the sector, about 4 ms at 7200 RPM)
+ transfer. Seek dominates, so the OS orders requests to reduce **total head
movement** (sum of distances, in cylinders).

Queue (in arrival order): **98, 183, 37, 122, 14, 124, 65, 67**. Head at **53**.
Cylinders **0-199**.

| Algorithm | Path of the head | Movements | Total |
|---|---|---|---|
| FCFS | 53, 98, 183, 37, 122, 14, 124, 65, 67 | 45+85+146+85+108+110+59+2 | **640** |
| SSTF | 53, 65, 67, 37, 14, 98, 122, 124, 183 | 12+2+30+23+84+24+2+59 | **236** |
| SCAN (toward 0) | 53, 37, 14, **0**, 65, 67, 98, 122, 124, 183 | 16+23+14+65+2+31+24+2+59 | **236** |
| SCAN (moving up) | 53, 65, 67, 98, 122, 124, 183, **199**, 37, 14 | 146 up to 199, then 199-14 = 185 | **331** |
| C-SCAN (up) | 53, 65, 67, 98, 122, 124, 183, **199, 0**, 14, 37 | 146 + 199 (return) + 37 | **382** |
| LOOK (up) | 53, 65, 67, 98, 122, 124, 183, 37, 14 | 130 + 146 + 23 | **299** |
| LOOK (toward 0) | 53, 37, 14, 65, 67, 98, 122, 124, 183 | 39 + 169 | **208** |
| C-LOOK (up) | 53, 65, 67, 98, 122, 124, 183, 14, 37 | 130 + 169 (jump) + 23 | **322** |

The rules, as the lab defines them:
1. "Ahead" means the requests in the direction of travel (moving up: >= head).
2. SCAN goes all the way to the end (0 or 199) before turning; LOOK turns at the
   last request.
3. C-SCAN serves in one direction only: at the end it jumps back to the other end
   and sweeps the same way again. C-LOOK jumps straight to the lowest request.
4. Whether the return jump counts differs between books. Counting it: C-SCAN 382,
   C-LOOK 322. Not counting it: 183 and 153. **In an exam, write which rule you use.**

Properties to remember: FCFS is fair but slow. SSTF is like SJF for the disk: good
average, but a request at the far end can **starve** if new nearby requests keep
arriving. SCAN and LOOK bound the wait. C-SCAN and C-LOOK give more **uniform**
waiting times, because the middle cylinders are not served twice as often as the
edges.

**Today**: SSDs and NVMe have no head and no seek, so these algorithms are
mostly history (they are still asked). Linux's multi-queue block layer offers
`none` (no reordering, the default for NVMe), `mq-deadline` (sorts and merges,
with a deadline so nothing starves), `bfq` (fairness for desktops) and `kyber`.
Check a disk with `cat /sys/block/vda/queue/scheduler` (the one in brackets is
active, for example `none [mq-deadline] kyber`) and
`cat /sys/block/vda/queue/rotational` (1 = spinning disk).

### 8. Common mistakes and cheat sheet

- Forgetting to add the trip to the end (199 or 0) in SCAN, or adding it in LOOK.
- Mixing up the direction: always state "moving toward 0" or "moving up".
- Not saying whether the C-SCAN return jump is counted.
- Saying DMA means "no interrupts". It means one interrupt per transfer instead of one per byte or word.
- Calling a page fault an interrupt from a device. It is an exception caused by the running instruction.

```
total head movement     = sum of |next - current| along the path
SCAN vs LOOK            SCAN visits the end, LOOK turns at the last request
C-SCAN vs C-LOOK        jump to the other END vs jump to the farthest request
classic answers (53)    FCFS 640, SSTF 236, SCAN toward 0 236, C-SCAN up 382, LOOK up 299, C-LOOK up 322
/proc/interrupts        hard IRQ counts per CPU      /proc/softirqs   bottom-half counts
/sys/block/X/queue/scheduler   none, mq-deadline, bfq, kyber
```

## Do it
Open the lab: a C++ disk-scheduling simulator. FCFS is done; you write SSTF (with
a tie rule), SCAN and LOOK, and C-SCAN and C-LOOK, each returning the path of the
head. Nine tests check the classic queue in both directions, ties, duplicates, an
empty queue, a head already at the end and a bigger 0-4999 disk.

## Check yourself
Take the quiz: polling vs interrupts vs DMA, top and bottom halves, traps vs
interrupts, epoll, and two disk-scheduling numericals.

## Interview angle
Campus rounds: a disk-scheduling numerical on paper (show the path and every
distance, state the direction and the C-SCAN rule) and "what is DMA". Backend
rounds: "walk me through what happens when a packet arrives" (NIC DMA into a ring,
interrupt, NET_RX softirq, socket buffer, epoll wakes the server), "blocking vs
non-blocking vs async", and "why is one CPU stuck at 100% si".
