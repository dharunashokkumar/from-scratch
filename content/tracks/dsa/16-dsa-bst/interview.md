# Interview: Binary search trees

### Q: Check whether a binary tree is a valid BST.
**Mode:** no-ai

Every node must be greater than everything in its left subtree and smaller than everything in its right subtree. Checking only a node against its two children is not enough: a value deep in the left subtree can still be larger than the root. Pass down an allowed open range (low, high). Going left, the node's value becomes the new high. Going right, it becomes the new low. Use long long bounds so values equal to INT_MIN or INT_MAX still work. Time O(n), space O(h).

```cpp
bool valid(TreeNode* n, long long lo, long long hi) {
    if (!n) return true;
    if (n->val <= lo || n->val >= hi) return false;
    return valid(n->left, lo, n->val) && valid(n->right, n->val, hi);
}
bool isValidBST(TreeNode* root) { return valid(root, LLONG_MIN, LLONG_MAX); }
```

**Follow-ups:**
- Do it with an inorder walk instead. (Values must be strictly increasing; keep the previous value.)
- What changes if duplicates are allowed on the right? (Use `n->val < lo` on one side.)

### Q: Find the k-th smallest value in a BST.
**Mode:** no-ai

Inorder gives sorted order, so walk inorder and count. Stop as soon as the count reaches k. With an explicit stack this is O(h + k) time and O(h) space.

```cpp
int kthSmallest(TreeNode* root, int k) {
    stack<TreeNode*> st;
    TreeNode* cur = root;
    while (cur || !st.empty()) {
        while (cur) { st.push(cur); cur = cur->left; }
        cur = st.top(); st.pop();
        if (--k == 0) return cur->val;
        cur = cur->right;
    }
    return -1;   // k larger than the size
}
```

**Follow-ups:**
- The tree changes often and k-th queries are frequent. What would you store? (Subtree sizes in each node, then O(h) per query.)
- In real code, how would you do this with std::set? (It has no index; you would use an order-statistics tree or a sorted vector.)

### Q: Find the lowest common ancestor of two values p and q in a BST.
**Mode:** no-ai

Use the ordering. Start at the root. If both values are smaller, the answer is in the left subtree. If both are larger, go right. Otherwise the current node splits them (or equals one of them), so it is the lowest common ancestor. O(h) time, O(1) space with a loop.

```cpp
TreeNode* lca(TreeNode* root, int p, int q) {
    TreeNode* cur = root;
    while (cur) {
        if (p < cur->val && q < cur->val) cur = cur->left;
        else if (p > cur->val && q > cur->val) cur = cur->right;
        else return cur;
    }
    return nullptr;
}
```

**Follow-ups:**
- What if the tree is a plain binary tree, not a BST? (Postorder search that returns the node found in each subtree, O(n).)
- What if p or q might not be in the tree?

### Q: An AI assistant wrote this isValidBST. All of its own tests pass. Review it.
**Mode:** ai-pair

```cpp
bool isValidBST(TreeNode* n) {
    if (!n) return true;
    if (n->left && n->left->val >= n->val) return false;
    if (n->right && n->right->val <= n->val) return false;
    return isValidBST(n->left) && isValidBST(n->right);
}
```

Its tests are probably all small trees with two levels, where the parent and child check happens to be enough. Try a deeper case: root 5, left child 3, and 3's right child 6. Every parent and child pair is fine, so the function says true, but 6 > 5 sits in the left subtree. The fix is to pass down a (low, high) range, as in the first answer, with long long bounds. A good prompt back: "Your check compares only parents and children. Add the case 5, left 3, 3.right 6 as a test; it must return false. Rewrite with min and max bounds that work for INT_MIN and INT_MAX values."

**Follow-ups:**
- Which extra tests would you add? (Single node with INT_MAX, duplicates, a skewed valid tree of 10^5 nodes for stack depth.)
- How would you prove the range version is correct? (Every node's range is exactly the set of values allowed by all its ancestors.)

### Q: An AI assistant wrote insert for a BST. Nothing is ever added. Find out why.
**Mode:** ai-pair

```cpp
void insert(Node* node, int x) {
    if (!node) { node = new Node(x); return; }
    if (x < node->val) insert(node->left, x);
    else if (x > node->val) insert(node->right, x);
}
// called as insert(root, 5);
```

Verify first: insert into an empty tree, then print inorder. It prints nothing. The reason: `node` is a copy of the caller's pointer, so `node = new Node(x)` changes only the copy. The new node leaks and the parent's `left`/`right` (or `root`) stays nullptr. Fix: take `Node*& node`, or return the new subtree root (`node->left = insert(node->left, x); return node;`). Prompt back: "The pointer is passed by value, so new nodes are never linked. Use Node*& or return the subtree root, and add a test that inserts into an empty tree and prints inorder."

**Follow-ups:**
- Which version do you prefer and why? (Returning the root works in languages without references and is easy to reason about.)
- How would a leak checker (AddressSanitizer or valgrind) show this bug?
