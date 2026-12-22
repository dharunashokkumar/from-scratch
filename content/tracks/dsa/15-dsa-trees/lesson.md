---
id: dsa-trees
title: Binary trees and traversals
track: dsa
level: 1
minutes: 50
prerequisites: [dsa-recursion, dsa-linked-lists, dsa-queues]
skills: [binary-tree, tree-traversal, tree-bfs, tree-recursion]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Trees are everywhere in backend and infra work: the file system, DNS names, JSON and YAML documents, database indexes (B-trees), and the DOM are all trees. In interviews, tree questions are among the most common, and almost all of them are one of four walks (pre, in, post, level order) plus a small twist.

## Picture
![diagram](diagram.d2)
Each node is a box at its own address with three fields. The `left` and `right` fields hold addresses of other nodes, or `nullptr`. A tree is a linked list where each node has two `next` pointers.

![traversal order](diagram-traversals.d2)
The same tree with the step number at which each walk prints each node, and the call stack at the moment preorder prints 4.

![level order](diagram-levels.d2)
Level order uses a queue. At the start of each level, the queue holds exactly that level.

## 💡 Understand it simply

**🏠 Real-life picture** A binary tree is a joint-family tree drawn on the wall at home, with one strict rule: every person has at most two children, an elder one written on the left and a younger one written on the right. Thatha (grandfather) sits at the top. Under Thatha are two children, under them the grandchildren. Each person carries a small card with two slots: "my elder child is ..." and "my younger child is ...". A blank slot means "no child there".

- node = one person in the family tree (holds a name tag `val`)
- root = Thatha at the very top (the only person with no parent in the picture)
- left / right = the two slots on the card: elder child, younger child (each slot holds an address, a "where to find them")
- nullptr = a blank slot on the card (no child)
- leaf = a person with both slots blank (the youngest generation)
- depth = generation number counted from Thatha (Thatha = 0, children = 1, grandchildren = 2)
- height = how many generations the longest family line has (here 3: Thatha, child, grandchild)
- subtree = one branch: a person plus all of their descendants
- traversal = an order in which you go and greet every family member exactly once
- call stack = a pile of sticky notes on your desk: "I was in the middle of greeting X, come back here"
- queue (level order) = the line for the family photo, one row per generation

Our family, with name tags as numbers: Thatha 1, the children 2 and 3, the children of 2 are 4 and 5, and 3 has only a younger child 6 (elder slot blank).

```
        1            generation 0 (root)
      /   \
     2     3         generation 1
    / \     \
   4   5     6       generation 2 (4, 5, 6 are leaves)
```

The ways to walk the tree (n people, h generations):

```
walk / operation   plain meaning                                  order here       cost
preorder           yourself, then elder branch, then younger      1 2 4 5 3 6      O(n), O(h) stack
inorder            elder branch, then yourself, then younger      4 2 5 1 3 6      O(n), O(h) stack
postorder          elder branch, younger branch, then yourself    4 5 2 6 3 1      O(n), O(h) stack
level order (BFS)  photo rows: generation 0, then 1, then 2       1 / 2 3 / 4 5 6  O(n), O(w) queue
build              read the list, fill each person's 2 slots      -                O(n), O(n) queue
height             generations in the longest line                3                O(n), O(h) stack
countLeaves        people with no children                        3 (4, 5, 6)      O(n), O(h) stack
destroy            remove children before parent (postorder)      frees 6          O(n), O(h) stack
```

**🎬 What the program does, step by step**

Trace 1: `build` from the level-order line `1 2 3 4 5 -1 6` (n = 7 tokens, `-1` = blank slot).
Addresses match the picture: 1 @0x1000, 2 @0x1020, 3 @0x1040, 4 @0x1060, 5 @0x1080, 6 @0x10a0.

```
line / event                              state after it
tokens = [1, 2, 3, 4, 5, -1, 6]           indices 0..6
root = new TreeNode(tokens[0])            root -> 1 @0x1000, left = right = nullptr
q.push(root); i = 1                       queue (front..back): [1]       i = 1
while (!q.empty() && i < 7)
  round 1: cur = pop front -> 1           queue: []
     tokens[1] = 2 -> 1.left = new 2      1.left -> 0x1020, push 2      queue: [2]
     i = 2, tokens[2] = 3 -> 1.right = 3  1.right -> 0x1040, push 3     queue: [2, 3]
     i = 3
  round 2: cur = pop front -> 2           queue: [3]
     tokens[3] = 4 -> 2.left = new 4      2.left -> 0x1060              queue: [3, 4]
     i = 4, tokens[4] = 5 -> 2.right = 5  2.right -> 0x1080             queue: [3, 4, 5]
     i = 5
  round 3: cur = pop front -> 3           queue: [4, 5]
     tokens[5] = -1 -> no left child      3.left stays nullptr          queue: [4, 5]
     i = 6, tokens[6] = 6 -> 3.right = 6  3.right -> 0x10a0             queue: [4, 5, 6]
     i = 7
  round 4: i = 7, not < 7 -> loop stops   queue still [4, 5, 6]: no tokens left, so 4, 5, 6 keep
                                          left = right = nullptr (they are leaves)
return root                               root -> 1 @0x1000
```

Trace 2: recursive `inorder(root, out)`. The stack column shows the frames that are alive, bottom to top.
`null` is a call made on an empty slot; it hits the base case and returns at once.

```
event                         call stack (bottom..top)     out after it
call inorder(1)               [1]                          []
  call inorder(2)  (1.left)   [1, 2]                       []
    call inorder(4)  (2.left) [1, 2, 4]                    []
      call inorder(null)      [1, 2, 4, null]              []      base case -> return
    visit 4                   [1, 2, 4]                    [4]
      call inorder(null)      [1, 2, 4, null]              [4]     base case -> return
    return from 4             [1, 2]                       [4]
  visit 2                     [1, 2]                       [4, 2]
    call inorder(5)  (2.right)[1, 2, 5]                    [4, 2]
      call inorder(null)      [1, 2, 5, null]              [4, 2]  base case -> return
    visit 5                   [1, 2, 5]                    [4, 2, 5]
      call inorder(null)      [1, 2, 5, null]              [4, 2, 5]  base case -> return
    return from 5             [1, 2]                       [4, 2, 5]
  return from 2               [1]                          [4, 2, 5]
visit 1                       [1]                          [4, 2, 5, 1]
  call inorder(3)  (1.right)  [1, 3]                       [4, 2, 5, 1]
    call inorder(null) (3.left)[1, 3, null]                [4, 2, 5, 1]  base case -> return
  visit 3                     [1, 3]                       [4, 2, 5, 1, 3]
    call inorder(6)  (3.right)[1, 3, 6]                    [4, 2, 5, 1, 3]
      call inorder(null)      [1, 3, 6, null]              [4, 2, 5, 1, 3]  base case -> return
    visit 6                   [1, 3, 6]                    [4, 2, 5, 1, 3, 6]
      call inorder(null)      [1, 3, 6, null]              [4, 2, 5, 1, 3, 6]  base case -> return
    return from 6             [1, 3]                       [4, 2, 5, 1, 3, 6]
  return from 3               [1]                          [4, 2, 5, 1, 3, 6]
return from 1                 []                           [4, 2, 5, 1, 3, 6]  stack empty -> done
```

The stack is never taller than 4 frames: the 3 generations plus one `null` call. That is the O(h) space.

Trace 3: `levelOrder(root)`. `sz` is read once at the start of each round and frozen.

```
round   queue at start   sz   pop and push                                level   queue after
1       [1]              1    pop 1, push 2, 3                             [1]     [2, 3]
2       [2, 3]           2    pop 2, push 4, 5; pop 3, push 6              [2, 3]  [4, 5, 6]
3       [4, 5, 6]        3    pop 4 (no kids), pop 5 (no kids), pop 6      [4, 5, 6]  []
4       []               -    queue empty -> loop stops
result: [[1], [2, 3], [4, 5, 6]]
```

Trace 4 (short): preorder with your own `std::stack` (push right, then left).

```
round   pop   out after            stack after (bottom..top)
1       1     [1]                  [3, 2]        pushed 3 then 2, so 2 is on top
2       2     [1, 2]               [3, 5, 4]
3       4     [1, 2, 4]            [3, 5]        4 has no children
4       5     [1, 2, 4, 5]         [3]
5       3     [1, 2, 4, 5, 3]      [6]           3.left is nullptr, only 6 pushed
6       6     [1, 2, 4, 5, 3, 6]   []
7       stack empty -> loop stops
```

What if you forget `if (!n) return;`? The call `inorder(4->left)` runs `n->left` on `nullptr` and the program crashes (segmentation fault) before printing anything.
What if you read `q.size()` inside the `for` condition instead of freezing `sz`? In round 2 the queue grows while you pop, so 2, 3, 4, 5, 6 all land on one line and the levels blend.
What if `destroy` deletes node 2 before its children? The addresses 0x1060 and 0x1080 are gone with it, so nodes 4 and 5 can never be freed (a memory leak).

## Learn
### 1. The problem
A linked list has one `next` pointer per node, so it can only describe a line: train coach after train coach. Many real things branch instead: a folder holds two sub-folders, a DNS name splits into sub-domains, a manager has two reports. We need a node that can point to more than one node. A **binary tree** gives every node two pointers, `left` and `right`. "Binary" means "at most two children".

### 2. The words

| Term | Meaning |
|---|---|
| node | one box in memory holding a value and two pointers |
| pointer | a variable that holds the address of another node (or `nullptr`, meaning "nothing") |
| root | the top node, the only one with no parent |
| child / parent | if `a->left == b`, then b is a child of a and a is the parent of b |
| edge | one parent-to-child link (one pointer) |
| leaf | a node with no children (`left == right == nullptr`) |
| depth | number of edges from the root down to the node (root depth = 0) |
| height | in this track: number of nodes on the longest root-to-leaf path (empty = 0, one node = 1) |
| subtree | a node plus everything below it; every subtree is itself a binary tree |

Some books count height in edges (a single node = 0). Always say which one you use.

```cpp
struct TreeNode {
    int val;
    TreeNode* left;   // nullptr if no left child
    TreeNode* right;  // nullptr if no right child
    TreeNode(int v) : val(v), left(nullptr), right(nullptr) {}
};
```

### 3. The key idea, "a tree is made of smaller trees"
The left pointer of the root leads to a complete binary tree (maybe empty), and so does the right pointer. That is why recursion fits trees so well: solve the problem for the left subtree, solve it for the right subtree, then combine at the node. The empty tree (`nullptr`) is the base case that stops the recursion.

### 4. Building a tree from level-order input
You write this one in the lab (`build`).

Judges give a tree as a line like `1 2 3 4 5 -1 6`, where `-1` means "no node". The naive way, "the children of index i are at 2i+1 and 2i+2", breaks as soon as a `-1` appears, because missing nodes have no children listed. The correct way uses a queue (first in, first out) of nodes that still need their two slots filled:
1. If there are no tokens or the first is -1, return `nullptr` (empty tree).
2. Make the root from token 0 and push it into the queue. Set `i = 1`.
3. While the queue is not empty and tokens remain: pop the front node.
4. Token `i` is its left child. If it is not -1, create it with `new` and push it. Move `i` on.
5. Token `i` is its right child. Same rule. Move `i` on.
6. When tokens run out, the loop stops; the nodes left in the queue simply have no children.

```cpp
TreeNode* build(const vector<int>& tokens) {
    // empty tree? return nullptr
    // root from token 0; a queue of nodes that still need children; i = 1
    // while someone waits and tokens remain:
    //     take the front node
    //     token i is its LEFT child:  -1 -> nothing, else create, link, queue it; i moves on
    //     token i is its RIGHT child: the same (is there still a token to read?)
    // return the root
}
```
Cost: O(n) time, because each token is read once. O(n) extra space for the queue in the worst case.

### 5. Depth-first walks (DFS)
DFS means "go as deep as possible down one branch before trying the next". Each walk is three lines of recursion; only the position of "visit" changes.

A full example on a different problem: the sum of all values.
```cpp
int sumValues(TreeNode* n) {
    if (!n) return 0;                    // base case: an empty subtree adds nothing
    int left = sumValues(n->left);       // trust the call: the sum of the left subtree
    int right = sumValues(n->right);     // the same for the right subtree
    return left + right + n->val;        // combine at this node
}
```
Read it as one sentence: "my sum is the left sum, plus the right sum, plus me". Every recursive tree function has these parts: base case, left, right, and the work at the node.

You write the three walks in the lab (`preorder`, `inorder`, `postorder`):

```cpp
void inorder(TreeNode* node, vector<int>& out) {
    // base case: an empty subtree adds nothing
    // three lines: the whole left subtree, this node's value, the whole right subtree
    // the table below gives the order for the other two walks
}
```

| Walk | Order | Typical use |
|---|---|---|
| preorder | node, left, right | copy or serialize a tree |
| inorder | left, node, right | sorted output of a BST (next lesson) |
| postorder | left, right, node | free memory, compute sizes and heights |

How the call stack works: every call gets a **stack frame**, a small block of memory holding its own `n`. When `inorder(1)` calls `inorder(2)`, frame 1 is paused on the stack and waits. Only when frame 2 returns does frame 1 continue to its "visit" line. Trace 2 above shows every frame being pushed and popped. The deepest the stack ever gets is the height of the tree plus one `null` call, so the extra space is O(h). Time is O(n): every node is entered once, and there are n + 1 `null` calls, each O(1).

### 6. Preorder with your own stack
Recursion uses the system stack; you can use a `std::stack` instead, which avoids stack overflow on very deep trees.
1. If the root is `nullptr`, stop. Otherwise push the root.
2. Pop the top node and visit it.
3. Push its right child, then its left child (only the ones that exist). The stack is last in, first out, so left comes out first.
4. Repeat until the stack is empty.

```cpp
// preorder without recursion: turn the four steps above into code
// stack of TreeNode*, the root goes in first (if there is one)
// while the stack is not empty: pop, visit, push the children
//     (which child must be pushed FIRST, so that left is visited first?)
```
Cost: O(n) time. O(h) extra space: at any moment the stack holds at most one waiting right child per level on the current path, plus one.

### 7. Level order (BFS)
You write this one in the lab (`levelOrder`).

BFS, breadth-first search, means "finish one level before going down". Use a queue:
1. If the root is `nullptr`, return no levels. Otherwise push the root.
2. While the queue is not empty, read `sz = q.size()` and freeze it. Exactly `sz` nodes belong to this level.
3. Pop `sz` nodes. Record each value and push its left child, then its right child, if they exist.
4. Save the level and go to step 2.
Cost: O(n) time (each node pushed and popped once), O(w) extra space where w is the widest level. For a full tree the last level holds about n/2 nodes, so w can be O(n).

### 8. Small recursive facts (post-order combine)
Ask each child for a number, then combine at the parent, exactly like `sumValues`. You write these three in the lab:
| Function | Empty tree | Combine at the node |
|---|---|---|
| `height` | 0 | the taller of the two subtrees, plus this node's own level |
| `countNodes` | 0 | both counts, plus this node |
| `countLeaves` | 0 | both counts; but a node with no children is a leaf and counts itself |

Dry run on the family tree above: node 4 has height 1, so node 2 has height 2 and node 1 has height 3. The leaves are 4, 5 and 6: `countLeaves` gives 2 from the left subtree and 1 from the right, 3 in total.
Each is O(n) time and O(h) space. The "max path" family (diameter, max path sum) uses the same idea.

### 9. Freeing a tree
You write this one in the lab (`destroy`). Delete children before the parent (post-order). If you delete the parent first, you lose the addresses of its children and leak them. Take the pointer by reference so the caller's pointer becomes `nullptr`:
```cpp
int destroy(TreeNode*& node) {
    // empty subtree: nothing freed
    // free both subtrees first and add up how many nodes they freed
    // now this node: delete it, make the pointer nullptr, count it
}
```

### Edge cases
- Empty tree (`n = 0` or first token -1): `build` returns `nullptr`; every walk prints nothing; height, nodes, leaves are 0.
- One node: all three walks print it; one level; height 1; it is a leaf.
- Skewed tree (every node has one child, like `1 2 -1 3 -1 4`): height = n, so the recursion depth is n. For 10^6 nodes that can overflow the system stack; use the explicit stack or queue.
- Duplicates and negative values: trees do not care about values; walks print them as they are. Only -1 is special in the input format.
- Input that ends early: missing children are treated as `nullptr`.

**Complexity** (n nodes, h height, w widest level):

| Operation | Time | Extra space |
|---|---|---|
| build from level order | O(n) | O(n) queue |
| pre / in / post order | O(n) | O(h) stack |
| level order | O(n) | O(w) queue |
| height, count, leaves | O(n) | O(h) |
| destroy | O(n) | O(h) |

h is O(log n) for a balanced tree but O(n) for a skewed one.

### Common mistakes
- Forgetting the `if (!n) return;` base case, then dereferencing `nullptr` (crash).
- Mixing up height in nodes and height in edges (off by one).
- In level order, using `q.size()` inside the loop condition while you push, so levels blend together.
- Deleting a node before its children (memory leak).
- Pushing the left child first in the stack version of preorder (gives node, right, left).
- Building with the `2i+1, 2i+2` formula when the input has `-1` gaps (children attach to the wrong parent).
- Checking only `n->left` to decide "leaf" (a node with only a right child is not a leaf).

### Cheat sheet
```
build(level order + queue)     O(n) time   O(n) space
preorder   node L R            O(n) time   O(h) space   copy / serialize
inorder    L node R            O(n) time   O(h) space   sorted order in a BST
postorder  L R node            O(n) time   O(h) space   free memory, heights, sizes
levelOrder queue, freeze sz    O(n) time   O(w) space   rows, side views, min depth
height(nullptr) = 0;  height(n) = 1 + max(height(L), height(R))
leaf: !n->left && !n->right
h = O(log n) balanced,  h = O(n) skewed
```

## Do it
Lab: **Build a tree and walk it** (implement-it-yourself, raw pointers, no STL tree). You write `build`, the three DFS walks, level order, height, node and leaf counts, and `destroy`.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz. Aim for 6/7 before moving on.

## Interview angle
- Expect "max depth", "level order", "is it symmetric", "diameter", "lowest common ancestor". Most are one walk plus a twist.
- Say the base case first (`nullptr` returns 0 or nothing), then the combine step. Interviewers listen for that.
- State complexity as O(n) time and O(h) space, and explain that h can be n for a skewed tree.
- Be ready to write preorder or inorder without recursion (explicit stack). It is a common follow-up.
- AI-pair: AI-written tree code often misses the empty tree or counts height in the wrong unit. Test with empty, one node and a skewed tree.
