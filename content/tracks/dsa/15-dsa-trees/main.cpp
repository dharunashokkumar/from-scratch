// Lab: Build a tree and walk it  (implement-it-yourself, raw pointers)
// Fill in every function marked TODO. main() already reads the input and prints the output.
// Compile and run:  g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
#include <iostream>
#include <queue>
#include <stack>
#include <string>
#include <vector>
using namespace std;

struct TreeNode {
    int val;
    TreeNode* left;   // nullptr when there is no left child
    TreeNode* right;  // nullptr when there is no right child
    TreeNode(int v) : val(v), left(nullptr), right(nullptr) {}
};

// TODO 1: build the tree from level-order tokens.
// tokens[0] is the root. Then, for each REAL node in the order the nodes were created
// (use a queue), the next two tokens are its left child and right child.
// -1 means "no node here" and gets no children of its own.
// The list may end early: any child that is not listed is missing.
// Empty tree: tokens is empty, or tokens[0] == -1. Return nullptr then.
// Use new TreeNode(value) for every real node. Time O(n).
TreeNode* build(const vector<int>& tokens) {
    (void)tokens;
    return nullptr;
}

// TODO 2: preorder = node, then left subtree, then right subtree.
// Append values to out. Try it with an explicit std::stack (push right first, then left).
void preorder(TreeNode* node, vector<int>& out) {
    (void)node; (void)out;
}

// TODO 3: inorder = left subtree, node, right subtree. Recursion is fine.
void inorder(TreeNode* node, vector<int>& out) {
    (void)node; (void)out;
}

// TODO 4: postorder = left subtree, right subtree, node.
void postorder(TreeNode* node, vector<int>& out) {
    (void)node; (void)out;
}

// TODO 5: level order (BFS) with a std::queue. Return one inner vector per level,
// left to right. Hint: at the start of each level, the queue size is the level size.
// Empty tree: return an empty vector.
vector<vector<int>> levelOrder(TreeNode* root) {
    (void)root;
    return {};
}

// TODO 6: height = number of NODES on the longest root-to-leaf path.
// Empty tree = 0, single node = 1.
int height(TreeNode* node) {
    (void)node;
    return 0;
}

// TODO 7: total number of nodes. Empty tree = 0.
int countNodes(TreeNode* node) {
    (void)node;
    return 0;
}

// TODO 8: number of leaves (nodes with no children). Empty tree = 0.
int countLeaves(TreeNode* node) {
    (void)node;
    return 0;
}

// TODO 9: free every node with delete, children before the parent (postorder).
// Return how many nodes you deleted and set node to nullptr at the end.
int destroy(TreeNode*& node) {
    (void)node;
    return 0;
}

// ---------- I/O: do not change below this line ----------
static void printLine(const string& label, const vector<int>& v) {
    cout << label << ":";
    for (int x : v) cout << " " << x;
    cout << "\n";
}

int main() {
    int n;
    if (!(cin >> n)) return 0;
    vector<int> tokens(n);
    for (int i = 0; i < n; i++) cin >> tokens[i];

    TreeNode* root = build(tokens);

    vector<int> pre, in, post;
    preorder(root, pre);
    inorder(root, in);
    postorder(root, post);
    printLine("preorder", pre);
    printLine("inorder", in);
    printLine("postorder", post);

    cout << "levels:\n";
    for (const auto& level : levelOrder(root)) {
        for (size_t i = 0; i < level.size(); i++) cout << (i ? " " : "") << level[i];
        cout << "\n";
    }
    cout << "height: " << height(root) << "\n";
    cout << "nodes: " << countNodes(root) << "\n";
    cout << "leaves: " << countLeaves(root) << "\n";
    int freed = destroy(root);
    cout << "freed: " << freed << "\n";
    cout << "root after destroy: " << (root == nullptr ? "nullptr" : "NOT nullptr") << "\n";
    return 0;
}
