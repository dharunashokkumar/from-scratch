#include <iostream>
#include <queue>
#include <stack>
#include <vector>
using namespace std;

struct TreeNode {
    int val;
    TreeNode* left;
    TreeNode* right;
    TreeNode(int v) : val(v), left(nullptr), right(nullptr) {}
};

TreeNode* build(const vector<int>& tokens) {
    if (tokens.empty() || tokens[0] == -1) return nullptr;
    TreeNode* root = new TreeNode(tokens[0]);
    queue<TreeNode*> q;
    q.push(root);
    size_t i = 1;
    while (!q.empty() && i < tokens.size()) {
        TreeNode* cur = q.front();
        q.pop();
        if (i < tokens.size() && tokens[i] != -1) {
            cur->left = new TreeNode(tokens[i]);
            q.push(cur->left);
        }
        i++;
        if (i < tokens.size() && tokens[i] != -1) {
            cur->right = new TreeNode(tokens[i]);
            q.push(cur->right);
        }
        i++;
    }
    return root;
}

void preorder(TreeNode* node, vector<int>& out) {
    // iterative version with an explicit stack
    if (!node) return;
    stack<TreeNode*> st;
    st.push(node);
    while (!st.empty()) {
        TreeNode* cur = st.top();
        st.pop();
        out.push_back(cur->val);
        if (cur->right) st.push(cur->right);
        if (cur->left) st.push(cur->left);
    }
}

void inorder(TreeNode* node, vector<int>& out) {
    if (!node) return;
    inorder(node->left, out);
    out.push_back(node->val);
    inorder(node->right, out);
}

void postorder(TreeNode* node, vector<int>& out) {
    if (!node) return;
    postorder(node->left, out);
    postorder(node->right, out);
    out.push_back(node->val);
}

vector<vector<int>> levelOrder(TreeNode* root) {
    vector<vector<int>> levels;
    if (!root) return levels;
    queue<TreeNode*> q;
    q.push(root);
    while (!q.empty()) {
        int sz = (int)q.size();
        vector<int> level;
        for (int k = 0; k < sz; k++) {
            TreeNode* cur = q.front();
            q.pop();
            level.push_back(cur->val);
            if (cur->left) q.push(cur->left);
            if (cur->right) q.push(cur->right);
        }
        levels.push_back(level);
    }
    return levels;
}

int height(TreeNode* node) {
    if (!node) return 0;
    return 1 + max(height(node->left), height(node->right));
}

int countNodes(TreeNode* node) {
    if (!node) return 0;
    return 1 + countNodes(node->left) + countNodes(node->right);
}

int countLeaves(TreeNode* node) {
    if (!node) return 0;
    if (!node->left && !node->right) return 1;
    return countLeaves(node->left) + countLeaves(node->right);
}

int destroy(TreeNode*& node) {
    if (!node) return 0;
    int freed = destroy(node->left) + destroy(node->right);
    delete node;
    node = nullptr;
    return freed + 1;
}

// ---------- I/O (same as the starter) ----------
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
