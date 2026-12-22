// orderbook.cpp: a tiny in-memory order book.
// Used by the matching team to replay order streams in tests. Reads one command per line
// from stdin and prints results to stdout. See the lab's io section for the full command list.
#include <algorithm>
#include <iostream>
#include <map>
#include <string>
#include <vector>
using namespace std;

struct Order {
    int id;
    string symbol;
    string side;    // "BUY" or "SELL"
    int price;      // price in paise, up to 10^9
    int qty;        // quantity, up to 10^9
    long long seq;  // arrival number: earlier orders have smaller seq

    long long notional() const { return (long long)price * qty; }
};

struct SymbolStats {
    int orders = 0;
    long long qty = 0;
};

// Best order first. BUY: higher price wins. SELL: lower price wins.
// Equal price: the order that arrived first wins (time priority).
static bool betterBuy(const Order& a, const Order& b) {
    if (a.price != b.price) return a.price > b.price;
    return a.seq < b.seq;
}

static bool betterSell(const Order& a, const Order& b) {
    if (a.price != b.price) return a.price < b.price;
    return a.seq < b.seq;
}

class OrderBook {
public:
    string add(int id, const string& symbol, const string& side, int price, int qty) {
        if (side != "BUY" && side != "SELL") return "BAD SIDE";
        if (findIndex(id) != -1) return "DUPLICATE " + to_string(id);
        book_.push_back({id, symbol, side, price, qty, nextSeq_++});
        SymbolStats& s = stats_[symbol];
        s.orders++;
        s.qty += qty;
        return "OK " + to_string(id);
    }

    string cancel(int id) {
        int idx = findIndex(id);
        if (idx == -1) return "NOT FOUND " + to_string(id);
        forget(book_[idx]);
        book_.erase(book_.begin() + idx);
        return "CANCELLED " + to_string(id);
    }

    // Up to k best orders for one symbol and side, best first.
    vector<Order> top(const string& symbol, const string& side, int k) const {
        vector<Order> v;
        for (const Order& o : book_)
            if (o.symbol == symbol && o.side == side) v.push_back(o);
        sort(v.begin(), v.end(), side == "BUY" ? betterBuy : betterSell);
        vector<Order> out;
        for (int i = 0; i < k && i < (int)v.size(); ++i) out.push_back(v[i]);
        return out;
    }

    // Sum of price * qty over all open orders of a symbol.
    long long notional(const string& symbol) const {
        long long total = 0;
        for (const Order& o : book_)
            if (o.symbol == symbol) total += o.notional();
        return total;
    }

    int count(const string& symbol) {
        auto it = stats_.find(symbol);
        return it == stats_.end() ? 0 : it->second.orders;
    }

    // The last n orders that are still open, oldest of them first.
    vector<Order> recent(int n) const {
        vector<Order> out;
        size_t start = 0;
        if ((size_t)n < book_.size()) start = book_.size() - n;
        for (size_t i = start; i < book_.size(); i++) out.push_back(book_[i]);
        return out;
    }

    // Cancel every order of a symbol with qty < minQty. Returns how many were removed.
    int cancelSmall(const string& symbol, int minQty) {
        int removed = 0;
        size_t i = 0;
        while (i < book_.size()) {
            if (book_[i].symbol == symbol && book_[i].qty < minQty) {
                forget(book_[i]);
                book_.erase(book_.begin() + i);
                removed++;
            } else {
                i++;
            }
        }
        return removed;
    }

    const map<string, SymbolStats>& stats() const { return stats_; }
    bool empty() const { return book_.empty(); }

private:
    int findIndex(int id) const {
        for (size_t i = 0; i < book_.size(); i++)
            if (book_[i].id == id) return (int)i;
        return -1;
    }

    // Remove an order's contribution from the per-symbol stats.
    void forget(const Order& o) {
        auto it = stats_.find(o.symbol);
        if (it == stats_.end()) return;
        it->second.orders--;
        it->second.qty -= o.qty;
        if (it->second.orders == 0) stats_.erase(it);
    }

    vector<Order> book_;              // open orders in arrival order
    map<string, SymbolStats> stats_;  // per-symbol totals, sorted by symbol
    long long nextSeq_ = 0;
};

static void printOrder(const Order& o, bool full) {
    if (full) cout << o.id << " " << o.symbol << " " << o.side << " " << o.price << " " << o.qty << "\n";
    else cout << o.id << " " << o.price << " " << o.qty << "\n";
}

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    OrderBook ob;
    string cmd;
    while (cin >> cmd) {
        if (cmd == "add") {
            int id, price, qty;
            string symbol, side;
            cin >> id >> symbol >> side >> price >> qty;
            cout << ob.add(id, symbol, side, price, qty) << "\n";
        } else if (cmd == "cancel") {
            int id;
            cin >> id;
            cout << ob.cancel(id) << "\n";
        } else if (cmd == "top") {
            string symbol, side;
            int k;
            cin >> symbol >> side >> k;
            vector<Order> best = ob.top(symbol, side, k);
            if (best.empty()) cout << "NONE\n";
            for (const Order& o : best) printOrder(o, false);
        } else if (cmd == "notional") {
            string symbol;
            cin >> symbol;
            cout << "NOTIONAL " << symbol << " " << ob.notional(symbol) << "\n";
        } else if (cmd == "count") {
            string symbol;
            cin >> symbol;
            cout << "COUNT " << symbol << " " << ob.count(symbol) << "\n";
        } else if (cmd == "recent") {
            int n;
            cin >> n;
            if (ob.empty()) cout << "EMPTY\n";
            for (const Order& o : ob.recent(n)) printOrder(o, true);
        } else if (cmd == "cancel_small") {
            string symbol;
            int minQty;
            cin >> symbol >> minQty;
            cout << "REMOVED " << ob.cancelSmall(symbol, minQty) << "\n";
        } else if (cmd == "report") {
            if (ob.stats().empty()) cout << "EMPTY\n";
            for (const auto& [symbol, s] : ob.stats())
                cout << symbol << " orders=" << s.orders << " qty=" << s.qty << "\n";
        } else {
            cout << "UNKNOWN " << cmd << "\n";
            string rest;
            getline(cin, rest);
        }
    }
    return 0;
}
