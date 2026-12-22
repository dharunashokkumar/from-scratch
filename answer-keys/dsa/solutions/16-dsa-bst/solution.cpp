#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Node {
    int val;
    Node* left;
    Node* right;
    Node(int v) : val(v), left(nullptr), right(nullptr) {}
};

class BST {
public:
    ~BST() { destroy(root); }

    void insert(int x) { insertAt(root, x); }
    bool remove(int x) { return removeAt(root, x); }

    bool contains(int x) const {
        Node* cur = root;
        while (cur) {
            if (x == cur->val) return true;
            cur = (x < cur->val) ? cur->left : cur->right;
        }
        return false;
    }

    bool minValue(int& out) const {
        if (!root) return false;
        Node* cur = root;
        while (cur->left) cur = cur->left;
        out = cur->val;
        return true;
    }

    bool maxValue(int& out) const {
        if (!root) return false;
        Node* cur = root;
        while (cur->right) cur = cur->right;
        out = cur->val;
        return true;
    }

    void inorder(vector<int>& out) const { inorderAt(root, out); }
    void preorder(vector<int>& out) const { preorderAt(root, out); }
    int height() const { return heightOf(root); }

    int kth(int k) const {
        if (k < 1) return -1;
        int count = 0, ans = -1;
        kthAt(root, k, count, ans);
        return ans;
    }

private:
    Node* root = nullptr;

    static bool insertAt(Node*& node, int x) {
        if (!node) { node = new Node(x); return true; }
        if (x == node->val) return false;              // duplicate: ignore
        if (x < node->val) return insertAt(node->left, x);
        return insertAt(node->right, x);
    }

    static bool removeAt(Node*& node, int x) {
        if (!node) return false;
        if (x < node->val) return removeAt(node->left, x);
        if (x > node->val) return removeAt(node->right, x);
        if (!node->left || !node->right) {             // 0 or 1 child
            Node* child = node->left ? node->left : node->right;
            delete node;
            node = child;
            return true;
        }
        Node* succ = node->right;                      // 2 children
        while (succ->left) succ = succ->left;
        node->val = succ->val;
        return removeAt(node->right, succ->val);
    }

    static void inorderAt(Node* node, vector<int>& out) {
        if (!node) return;
        inorderAt(node->left, out);
        out.push_back(node->val);
        inorderAt(node->right, out);
    }

    static void preorderAt(Node* node, vector<int>& out) {
        if (!node) return;
        out.push_back(node->val);
        preorderAt(node->left, out);
        preorderAt(node->right, out);
    }

    static int heightOf(Node* node) {
        if (!node) return 0;
        return 1 + max(heightOf(node->left), heightOf(node->right));
    }

    static void kthAt(Node* node, int k, int& count, int& ans) {
        if (!node || count >= k) return;
        kthAt(node->left, k, count, ans);
        if (count >= k) return;
        count++;
        if (count == k) { ans = node->val; return; }
        kthAt(node->right, k, count, ans);
    }

    static void destroy(Node*& node) {
        if (!node) return;
        destroy(node->left);
        destroy(node->right);
        delete node;
        node = nullptr;
    }
};

// ---------- I/O (same as the starter) ----------
static void printList(const vector<int>& v) {
    if (v.empty()) { cout << "empty\n"; return; }
    for (size_t i = 0; i < v.size(); i++) cout << (i ? " " : "") << v[i];
    cout << "\n";
}

int main() {
    BST t;
    string cmd;
    while (cin >> cmd) {
        if (cmd == "insert") {
            int x; cin >> x; t.insert(x);
        } else if (cmd == "remove") {
            int x; cin >> x;
            if (!t.remove(x)) cout << "not found\n";
        } else if (cmd == "find") {
            int x; cin >> x;
            cout << (t.contains(x) ? "YES" : "NO") << "\n";
        } else if (cmd == "min" || cmd == "max") {
            int v;
            bool ok = (cmd == "min") ? t.minValue(v) : t.maxValue(v);
            if (ok) cout << v << "\n"; else cout << "empty\n";
        } else if (cmd == "inorder") {
            vector<int> v; t.inorder(v); printList(v);
        } else if (cmd == "preorder") {
            vector<int> v; t.preorder(v); printList(v);
        } else if (cmd == "height") {
            cout << t.height() << "\n";
        } else if (cmd == "kth") {
            int k; cin >> k;
            cout << t.kth(k) << "\n";
        }
    }
    return 0;
}
