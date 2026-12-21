### Q: Solve this disk-scheduling problem with FCFS, SSTF, SCAN and C-SCAN. Head at 53, cylinders 0-199, queue 98, 183, 37, 122, 14, 124, 65, 67, head moving toward 0 for SCAN and upward for C-SCAN.
**Mode:** no-ai

Write the path, then every distance, then the sum:

| Algorithm | Path | Total |
|---|---|---|
| FCFS | 53, 98, 183, 37, 122, 14, 124, 65, 67 | 45+85+146+85+108+110+59+2 = **640** |
| SSTF | 53, 65, 67, 37, 14, 98, 122, 124, 183 | 12+2+30+23+84+24+2+59 = **236** |
| SCAN | 53, 37, 14, 0, 65, 67, 98, 122, 124, 183 | 53 down to 0, then 183 up = **236** |
| C-SCAN | 53 ... 183, 199, 0, 14, 37 | 146 + 199 + 37 = **382** (183 if the return jump is not counted) |

Say the assumptions out loud: the direction, that SCAN goes to the end, and
whether the C-SCAN return is counted. Then compare: SSTF has a good average but
can starve far requests; SCAN bounds waiting; C-SCAN gives more uniform waits.

**Follow-ups:**
- What would LOOK and C-LOOK give moving up? (LOOK 299: 130 up to 183, then 146 + 23 down. C-LOOK 322 counting the 169 jump from 183 to 14, 153 without it.)
- Do these matter on an NVMe SSD? (Hardly: there is no seek. Linux uses the none scheduler for NVMe; mq-deadline or bfq for spinning disks.)

### Q: Polling, interrupts and DMA: explain each and when you would use it.
**Mode:** no-ai

- **Polling**: the CPU loops reading a status register until the device is
  ready. Lowest latency for operations that finish in microseconds, but it
  burns CPU while it waits.
- **Interrupt-driven**: start the operation, do other work, the device raises an
  interrupt when it needs attention. Good for slow or rare events (keyboard).
  Costs a context save and a handler per interrupt, so one interrupt per byte is
  too expensive for bulk data.
- **DMA**: the CPU programs source, destination and length; the device (bus
  master) moves the whole block into RAM and raises one interrupt at the end.
  Used for disks, NICs and GPUs.

Real systems combine them: Linux NAPI and NVMe switch from interrupts to polling
when traffic is heavy, because then work is always waiting and interrupts only
add overhead.

**Follow-ups:**
- What is an interrupt storm? (A device raising so many interrupts that the CPU spends all its time in handlers; NAPI-style polling and interrupt coalescing on the NIC prevent it.)
- What is the difference between port-mapped and memory-mapped I/O? (Separate I/O address space with in/out instructions vs device registers at physical addresses reached with normal loads and stores; PCIe uses MMIO.)

### Q: What happens, step by step, when a network packet arrives at a Linux server running nginx?
**Mode:** no-ai

1. The NIC receives the frame and, by **DMA**, writes it into a receive ring
   buffer in RAM that the driver set up earlier.
2. The NIC raises an **interrupt** (MSI-X, often one queue per CPU).
3. The **top half** acknowledges it, disables further interrupts for that queue
   and schedules **NAPI** polling: the NET_RX **softirq**.
4. The softirq pulls packets from the ring (several per run), builds `sk_buff`s
   and passes them up: IP, then TCP, which puts the data in the socket's receive
   queue and sends ACKs.
5. The socket becomes readable; **epoll** marks it ready, and nginx's worker,
   sleeping in `epoll_wait`, wakes up.
6. nginx calls `read`/`recv`, which copies the bytes from the kernel socket
   buffer into its own buffer.

**Follow-ups:**
- One CPU shows 100% `si` in top under load. Why and what do you do? (All NIC interrupts and NET_RX softirqs land on one CPU; enable more NIC queues (RSS), set IRQ affinity, or use RPS/RFS.)
- Where do you see the counters? (/proc/interrupts per IRQ and CPU, /proc/softirqs for NET_RX, mpstat -P ALL for %soft.)

### Q: Blocking vs non-blocking vs asynchronous I/O. Where do select, poll, epoll and io_uring fit?
**Mode:** no-ai

- **Blocking**: the call sleeps until data is ready. Easy to write, needs a
  thread per connection.
- **Non-blocking** (`O_NONBLOCK`): the call returns at once, with data or
  `EAGAIN`.
- **Readiness multiplexing**: tell me which of many descriptors is ready.
  `select` (a bitmap, limited to 1024 fds by default) and `poll` (an array) pass
  the full set every call, O(n). `epoll` keeps the set in the kernel and returns
  only ready fds; used by nginx, Redis, Node.js, Go's netpoller.
- **Asynchronous (completion-based)**: submit the operation, get notified when it
  is done and the data is in your buffer. Linux **io_uring** uses a submission
  ring and a completion ring shared with the kernel, and works for files too,
  where epoll does not help (regular files are always "ready").

**Follow-ups:**
- Level-triggered vs edge-triggered epoll? (Level: reported while data remains. Edge: reported once per change, so you must read until EAGAIN or you miss data.)
- Why is a blocking call inside an event loop a disaster? (The single thread stops serving every other connection until it returns.)

### Q: An AI tool generated this SSTF disk scheduler for your assignment. Find the bugs before you submit it.
**Mode:** ai-pair

```cpp
long long sstfTotal(long long head, vector<long long> q) {
    long long total = 0;
    while (!q.empty()) {
        int best = 0;
        for (int i = 0; i < q.size(); i++)
            if (abs(q[i] - head) < abs(q[best] - head)) best = i;
        total += abs(q[best] - head);
        q.erase(q.begin() + best);
    }
    return total;
}
```

Bugs:
1. `head` is never updated to the served cylinder, so every choice measures from
   53 forever. The result is the sum of distances from the start, not SSTF. Add
   `head = q[best];` before the erase.
2. The tie rule is unspecified: with `<` it keeps the first one in queue order.
   If the assignment says "smaller cylinder on a tie", add that comparison.
3. `abs` on `long long` may pick the `int` overload in old code; use `llabs` or
   `std::abs` with `<cstdlib>`. `int i < q.size()` compares signed with unsigned
   (a warning with `-Wall`).
4. It returns only the total. Return the path too: it is what an examiner
   checks, and it lets you test.

How to verify AI code here: run the textbook case (head 53, queue 98 ... 67) and
expect 236 with path 53, 65, 67, 37, 14, 98, 122, 124, 183. The buggy version
gives a different number, so one known answer catches bug 1 at once.

**Follow-ups:**
- What does the buggy version return on that input? (The sum of |r - 53| over all requests: 45 + 130 + 16 + 69 + 39 + 71 + 12 + 14 = 396.)
- How would you make SSTF starvation-free? (Add aging: a request's priority grows with its waiting time, or use a deadline like mq-deadline.)

### Q: What is the difference between a buffer and a cache? Give a Linux example of each, and of spooling.
**Mode:** no-ai

- A **buffer** holds data **in transit** between two places that work at
  different speeds or sizes. It may hold the only copy for a moment. Example:
  a socket's send buffer; the data `write()` hands to the kernel before the disk
  gets it (dirty pages being written back).
- A **cache** holds a **copy** of data that lives elsewhere, to make repeated
  access faster. Example: the page cache, which keeps recently read file blocks
  in RAM; `free -h` shows it as buff/cache, and the kernel drops it when programs
  need memory.
- **Spooling**: a disk queue in front of a device that serves one job at a time,
  like a printer: jobs wait in `/var/spool/cups` and are printed one by one.

**Follow-ups:**
- Why does `cat bigfile > /dev/null` run faster the second time? (The blocks are in the page cache.)
- How do you make sure written data really reached the disk? (fsync() or fdatasync() on the file; write() alone may leave it in the page cache.)
