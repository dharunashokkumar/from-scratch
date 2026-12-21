# Interview: Binary trees and traversals

### Q: Find the maximum depth of a binary tree.
**Mode:** no-ai

Maximum depth is the number of nodes on the longest root-to-leaf path. Use recursion: an empty tree has depth 0, otherwise the depth is 1 plus the larger depth of the two subtrees. Every node is visited once, so time is O(n). Extra space is the call stack, O(h), which is O(log n) when balanced and O(n) when skewed.

```cpp
int maxDepth(TreeNode* root) {
    if (!root) return 0;
    return 1 + max(maxDepth(root->left), maxDepth(root->right));
}
```

**Follow-ups:**
- Do it without recursion. (Level order with a queue and count the levels.)
- The tree has 10^6 nodes in a chain. What goes wrong with recursion? (Stack overflow; use the queue version.)
- Return the minimum depth instead. (Careful: a node with one child is not a leaf.)

### Q: Return the right side view: the last node of each level, top to bottom.
**Mode:** no-ai

Do a level-order walk. For each level, read the size of the queue, pop that many nodes, and remember the last one popped. Time O(n), space O(w) where w is the widest level.

```cpp
vector<int> rightSideView(TreeNode* root) {
    vector<int> ans;
    if (!root) return ans;
    queue<TreeNode*> q;
    q.push(root);
    while (!q.empty()) {
        int sz = q.size();
        for (int i = 0; i < sz; i++) {
            TreeNode* cur = q.front(); q.pop();
            if (i == sz - 1) ans.push_back(cur->val);
            if (cur->left) q.push(cur->left);
            if (cur->right) q.push(cur->right);
        }
    }
    return ans;
}
```

**Follow-ups:**
- Can you do it with DFS? (Visit right before left, record the first node seen at each new depth.)
- Return the left side view.

### Q: Find the diameter: the number of edges on the longest path between any two nodes.
**Mode:** no-ai

The longest path bends at some node: it goes down the left subtree and down the right subtree. At a node, that path has height(left) + height(right) edges (height counted in nodes). Compute heights bottom up (postorder) and keep the best sum seen. One pass, O(n) time, O(h) space. The naive way calls height() from every node, which is O(n^2) on a skewed tree.

```cpp
int best = 0;
int heightAndDiameter(TreeNode* n) {
    if (!n) return 0;
    int l = heightAndDiameter(n->left);
    int r = heightAndDiameter(n->right);
    best = max(best, l + r);
    return 1 + max(l, r);
}
```

**Follow-ups:**
- Why is the answer not always the path through the root? (The longest path can sit fully inside one subtree.)
- Change it to the maximum path sum when values can be negative. (Drop a child's contribution when it is below 0.)

### Q: An AI assistant wrote this minimum-depth function. Review it.
**Mode:** ai-pair

```cpp
int minDepth(TreeNode* root) {
    if (!root) return 0;
    return 1 + min(minDepth(root->left), minDepth(root->right));
}
```

Verify with small trees first: empty (0, correct), single node (1, correct), and a root with only a right child, `1 -1 2`. The true answer is 2 because the only leaf is 2. The AI version returns 1, because the empty left side counts as depth 0. The bug: a missing child is not a leaf. Fix: if one child is missing, recurse only into the other.

```cpp
int minDepth(TreeNode* root) {
    if (!root) return 0;
    if (!root->left) return 1 + minDepth(root->right);
    if (!root->right) return 1 + minDepth(root->left);
    return 1 + min(minDepth(root->left), minDepth(root->right));
}
```

A good prompt back to the AI: "Your minDepth returns 1 for the tree 1 -1 2 but the answer is 2. A leaf has no children at all. Fix it and add tests for a one-child root and a skewed tree."

**Follow-ups:**
- Write it with BFS so it stops at the first leaf. Why can that be faster on a wide, shallow side?
- Which other functions have the same trap? (Anything that treats nullptr as a leaf, such as path sums.)

### Q: An AI assistant wrote this function to free a tree. It compiles and the program "works". Is it correct?
**Mode:** ai-pair

```cpp
void destroy(TreeNode* n) {
    if (!n) return;
    delete n;
    destroy(n->left);
    destroy(n->right);
}
```

No. After `delete n`, reading `n->left` is a use-after-free: the memory may already be reused, so the program can crash or silently leak. It often "works" in small tests, which is why you must check it with a tool: compile with `-fsanitize=address -g` and run a test that builds and destroys a tree. AddressSanitizer reports heap-use-after-free on the line that reads `n->left`. Fix: postorder, children first.

```cpp
void destroy(TreeNode* n) {
    if (!n) return;
    destroy(n->left);
    destroy(n->right);
    delete n;
}
```

**Follow-ups:**
- The caller still holds the old root pointer. How do you stop it from being used? (Take `TreeNode*&` and set it to nullptr, or use std::unique_ptr.)
- Could this overflow the stack? (Yes on a deep skewed tree; free it with an explicit stack instead.)
