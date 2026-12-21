// Lab: BST from scratch  (implement-it-yourself, raw pointers, no std::set / std::map)
// Fill in every method marked TODO. main() already reads the commands and prints the output.
// Compile and run:  g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Node {
    int val;
    Node* left;   // every value in the left subtree is smaller than val
    Node* right;  // every value in the right subtree is larger than val
    Node(int v) : val(v), left(nullptr), right(nullptr) {}
};

class BST {
public:
    ~BST() { destroy(root); }

    void insert(int x) { insertAt(root, x); }
    bool remove(int x) { return removeAt(root, x); }

    // TODO 3: return true if x is in the tree. Walk down without recursion:
    // go left if x < cur->val, right if x > cur->val. Time O(h).
    bool contains(int x) const {
        (void)x;
        return false;
    }

    // TODO 4: smallest value (keep going left). Put it in out and return true.
    // Empty tree: return false. Time O(h).
    bool minValue(int& out) const {
        (void)out;
        return false;
    }

    // TODO 5: largest value (keep going right). Empty tree: return false.
    bool maxValue(int& out) const {
        (void)out;
        return false;
    }

    void inorder(vector<int>& out) const { inorderAt(root, out); }
    void preorder(vector<int>& out) const { preorderAt(root, out); }
    int height() const { return heightOf(root); }

    // TODO 8: k-th smallest value, k counted from 1. Return -1 if k < 1 or k > size.
    // Idea: inorder visits values in sorted order; count visits and stop at the k-th.
    // Time O(h + k) if you stop early, O(n) is also accepted.
    int kth(int k) const {
        (void)k;
        return -1;
    }

private:
    Node* root = nullptr;

    // TODO 1: insert x below node. If node is nullptr, create it here: node = new Node(x).
    // node is a REFERENCE to the parent's pointer, so assigning it links the new node in.
    // Duplicates are ignored (return false). Return true if a node was added. Time O(h).
    static bool insertAt(Node*& node, int x) {
        (void)node; (void)x;
        return false;
    }

    // TODO 2: remove x from the subtree. Return false if x is not there.
    // Case A, 0 children: delete the node, set node = nullptr.
    // Case B, 1 child: remember the child, delete the node, set node = child.
    // Case C, 2 children: find the inorder successor (smallest value in the right subtree),
    //   copy its value into node, then remove that value from node->right.
    // Always use the successor (not the predecessor): the preorder tests depend on it.
    static bool removeAt(Node*& node, int x) {
        (void)node; (void)x;
        return false;
    }

    // TODO 6: inorder (left, node, right) and preorder (node, left, right). Append to out.
    static void inorderAt(Node* node, vector<int>& out) {
        (void)node; (void)out;
    }
    static void preorderAt(Node* node, vector<int>& out) {
        (void)node; (void)out;
    }

    // TODO 7: height in nodes. Empty = 0, single node = 1.
    static int heightOf(Node* node) {
        (void)node;
        return 0;
    }

    // TODO 9: free every node, children first (postorder). Set node = nullptr.
    static void destroy(Node*& node) {
        (void)node;
    }
};

// ---------- I/O: do not change below this line ----------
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
