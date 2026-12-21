# Interview: Queues and deques

### Q: Implement a FIFO queue using only two stacks.
**Mode:** no-ai

Keep an `in` stack and an `out` stack. Push always goes to `in`. To pop or peek, if `out` is empty, move every value from `in` to `out` (this reverses the order, so the oldest value ends up on top of `out`), then use the top of `out`. Each value is moved from `in` to `out` at most once in its life, so every operation is O(1) amortized, even though a single pop can cost O(n).

```cpp
class TwoStackQueue {
    std::vector<int> in, out;          // used as stacks
    void shift() {
        if (out.empty())
            while (!in.empty()) { out.push_back(in.back()); in.pop_back(); }
    }
public:
    void push(int x) { in.push_back(x); }
    int pop()  { shift(); int x = out.back(); out.pop_back(); return x; }   // caller checks empty()
    int peek() { shift(); return out.back(); }
    bool empty() const { return in.empty() && out.empty(); }
};
```

**Follow-ups:**
- Why must you only refill `out` when it is empty? What breaks otherwise?
- Now implement a stack using queues. What does it cost?

### Q: Design a fixed-capacity circular queue with enqueue, dequeue, front, rear, isEmpty and isFull.
**Mode:** no-ai

An array of size `cap`, `head` (index of the front), `count`, and the tail computed as `(head + count) % cap`. Enqueue writes at the tail if not full. Dequeue moves `head = (head + 1) % cap` if not empty. The rear value is at `(head + count - 1) % cap`. All operations O(1), space O(cap). Keeping `count` avoids the "head == tail means empty or full?" confusion.

```cpp
class CircularQueue {
    std::vector<int> buf; int head = 0, count = 0;
public:
    explicit CircularQueue(int k) : buf(k) {}
    bool enqueue(int x) {
        if (count == (int)buf.size()) return false;
        buf[(head + count) % buf.size()] = x; count++; return true;
    }
    bool dequeue() {
        if (count == 0) return false;
        head = (head + 1) % buf.size(); count--; return true;
    }
    int front() const { return count ? buf[head] : -1; }
    int rear()  const { return count ? buf[(head + count - 1) % buf.size()] : -1; }
    bool isEmpty() const { return count == 0; }
    bool isFull()  const { return count == (int)buf.size(); }
};
```

**Follow-ups:**
- Make it thread safe for one producer and one consumer. What do you protect?
- What should a server do when the queue is full: block, drop, or return an error to the client?

### Q: An AI assistant wrote this ring buffer. Review it before it goes into a log shipper.
**Mode:** ai-pair

```cpp
struct Ring {
    int buf[8]; int head = 0, tail = 0;
    bool push(int x) { if (tail == head && full) return false; buf[tail] = x; tail = (tail + 1) % 8; full = (tail == head); return true; }
    bool pop(int& x) { if (head == tail) return false; x = buf[head]; head = (head + 1) % 8; full = false; return true; }
    bool full = false;
};
```
How to verify: write a test that fills it completely (8 pushes) and then pops 8 times, then repeats. Trace the edge cases: empty, full, and wrapping past index 7.
Bug: when the ring is full, `head == tail`, so `pop` thinks it is EMPTY and refuses. The 8 values are stuck until something else changes. Fix: in pop, test `if (head == tail && !full) return false;`. Cleaner fix: replace `full` with a `count` and test `count == 0` and `count == 8`.
Also ask: is the capacity a constant on purpose? Should a full buffer drop the oldest value (common for logs) instead of rejecting the new one? Prompt back to the AI: "Use a count for empty and full, add tests for fill, drain and wrap, and make the overflow policy explicit."

**Follow-ups:**
- Change it to overwrite the oldest entry when full. Which index moves?
- Why do many real ring buffers use a power-of-two size? (`& (cap - 1)` instead of `% cap`.)

### Q: An AI assistant wrote sliding window maximum storing values instead of indices. Find a failing input.
**Mode:** ai-pair

```cpp
std::vector<int> maxWindow(const std::vector<int>& a, int k) {
    std::deque<int> dq; std::vector<int> res;
    for (int i = 0; i < (int)a.size(); i++) {
        if (i >= k && dq.front() == a[i - k]) dq.pop_front();
        while (!dq.empty() && dq.back() <= a[i]) dq.pop_back();
        dq.push_back(a[i]);
        if (i >= k - 1) res.push_back(dq.front());
    }
    return res;
}
```
How to verify: random small tests compared against a brute force, and duplicates on purpose. Input `5 5 1`, k = 2: the answer should be `5 5`, but this returns `5 1`.
Why: popping with `<=` keeps only the newer 5. When the older 5 leaves the window, the check `dq.front() == a[i - k]` matches by VALUE and removes the newer 5 too. Fix: store indices and pop the front when `dq.front() <= i - k` (as in the lab). If you keep values, you must pop with `<` so duplicates stay in the deque. Prompt back to the AI: "Store indices, or explain why value equality is safe with duplicates, and add a brute-force comparison test."

**Follow-ups:**
- Change it to sliding window minimum.
- What is the space used, and why is it O(k), not O(n)?

### Q: Where do queues show up in backend systems, and what happens when a queue fills up?
**Mode:** no-ai

Queues decouple a producer from a consumer: web servers queue incoming connections (the listen backlog), job systems queue background tasks, Kafka and SQS queue events between services, and the kernel keeps ring buffers for network packets. A queue absorbs short bursts. If producers are faster than consumers for long, an unbounded queue grows until memory runs out and latency grows with it. A bounded queue forces a decision, called **back pressure**: block the producer, reject with an error (HTTP 429 or 503), or drop items (oldest or newest). Good answers mention monitoring queue depth and age of the oldest item, and that FIFO order is what gives fairness.

**Follow-ups:**
- Why is a bounded queue usually safer than an unbounded one?
- How would you make a job queue survive a crash? (Persist it, acknowledge after processing, retry with idempotent jobs.)
