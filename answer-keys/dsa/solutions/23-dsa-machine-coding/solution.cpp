// Machine coding drill: LRU cache + rate limiter.
// Implement-it-yourself: build the doubly linked list with raw pointers (new / delete). No std::list.
// main() parses the commands and calls your methods. Fill in every TODO.
#include <deque>
#include <iostream>
#include <memory>
#include <string>
#include <unordered_map>
#include <vector>
using namespace std;

// ---------------------------------------------------------------------------
// LRU cache
// ---------------------------------------------------------------------------
struct Node {
    int key;
    int value;
    Node* prev = nullptr;
    Node* next = nullptr;
};

class LRUCache {
public:
    // Already written: two dummy nodes, head <-> tail, and an empty map.
    explicit LRUCache(int capacity) : capacity_(capacity) {
        head_ = new Node{0, 0};
        tail_ = new Node{0, 0};
        head_->next = tail_;
        tail_->prev = head_;
    }

    // Already written: frees every node, dummies included.
    ~LRUCache() {
        Node* cur = head_;
        while (cur != nullptr) {
            Node* nxt = cur->next;
            delete cur;
            cur = nxt;
        }
    }

    LRUCache(const LRUCache&) = delete;             // raw pointers: no copies
    LRUCache& operator=(const LRUCache&) = delete;

    // TODO: return the value for key, or -1 if missing.
    // A hit makes the key the MOST recently used (move its node right after head).
    // Target: O(1) average.
    int get(int key) {
        auto it = map_.find(key);
        if (it == map_.end()) return -1;
        Node* n = it->second;
        unlink(n);
        pushFront(n);
        return n->value;
    }

    // TODO: insert or update key -> value. The key becomes the most recently used.
    // - Existing key: update the value and move the node to the front. No eviction.
    // - New key and the cache is full: evict the LEAST recently used node (tail_->prev):
    //   unlink it, erase its key from map_, delete it. Then insert the new node.
    // - Capacity 0: do nothing.
    // Target: O(1) average.
    void put(int key, int value) {
        if (capacity_ <= 0) return;
        auto it = map_.find(key);
        if (it != map_.end()) {
            Node* n = it->second;
            n->value = value;
            unlink(n);
            pushFront(n);
            return;
        }
        if ((int)map_.size() == capacity_) {
            Node* victim = tail_->prev;
            unlink(victim);
            map_.erase(victim->key);
            delete victim;
        }
        Node* n = new Node{key, value};
        pushFront(n);
        map_[key] = n;
    }

    // TODO: keys from most recent to least recent (walk from head_->next to tail_).
    // Target: O(size).
    vector<int> keysMostRecentFirst() const {
        vector<int> keys;
        for (Node* cur = head_->next; cur != tail_; cur = cur->next) keys.push_back(cur->key);
        return keys;
    }

private:
    // TODO: helpers. unlink(n): take n out of the list (O(1)).
    // pushFront(n): insert n right after head_ (O(1)). Fix up 4 pointers each time.
    void unlink(Node* n) {
        n->prev->next = n->next;
        n->next->prev = n->prev;
    }
    void pushFront(Node* n) {
        n->next = head_->next;
        n->prev = head_;
        head_->next->prev = n;
        head_->next = n;
    }

    int capacity_;
    Node* head_;                      // dummy: head_->next is the most recently used
    Node* tail_;                      // dummy: tail_->prev is the least recently used
    unordered_map<int, Node*> map_;   // key -> its node in the list
};

// ---------------------------------------------------------------------------
// Rate limiter: sliding window log
// ---------------------------------------------------------------------------
class RateLimiter {
public:
    RateLimiter(int limit, long long window) : limit_(limit), window_(window) {}

    // TODO: return true (ALLOW) if this user has made fewer than limit_ ACCEPTED requests
    // with time > t - window_. Then record t. Otherwise return false (DENY) and record nothing.
    // Times arrive in non-decreasing order. Users are independent.
    // Hint: drop old times from the front of the user's deque first.
    // Target: O(1) amortized per call.
    bool allow(const string& user, long long t) {
        deque<long long>& q = log_[user];
        while (!q.empty() && q.front() <= t - window_) q.pop_front();
        if ((int)q.size() >= limit_) return false;
        q.push_back(t);
        return true;
    }

private:
    int limit_;
    long long window_;
    unordered_map<string, deque<long long>> log_;   // user -> accepted times, oldest first
};

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    int q;
    if (!(cin >> q)) return 0;
    unique_ptr<LRUCache> cache;
    unique_ptr<RateLimiter> limiter;
    while (q--) {
        string cmd;
        cin >> cmd;
        if (cmd == "lru_init") {
            int capacity;
            cin >> capacity;
            cache = make_unique<LRUCache>(capacity);
        } else if (cmd == "put") {
            int k, v;
            cin >> k >> v;
            if (cache) cache->put(k, v);
        } else if (cmd == "get") {
            int k;
            cin >> k;
            cout << (cache ? cache->get(k) : -1) << "\n";
        } else if (cmd == "lru_print") {
            vector<int> keys;
            if (cache) keys = cache->keysMostRecentFirst();
            if (keys.empty()) cout << "empty";
            for (size_t i = 0; i < keys.size(); i++) cout << (i ? " " : "") << keys[i];
            cout << "\n";
        } else if (cmd == "rl_init") {
            int limit;
            long long window;
            cin >> limit >> window;
            limiter = make_unique<RateLimiter>(limit, window);
        } else if (cmd == "request") {
            string user;
            long long t;
            cin >> user >> t;
            bool ok = limiter && limiter->allow(user, t);
            cout << (ok ? "ALLOW" : "DENY") << "\n";
        }
    }
    return 0;
}
