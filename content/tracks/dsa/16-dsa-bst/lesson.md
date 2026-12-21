---
id: dsa-bst
title: Binary search trees
track: dsa
level: 2
minutes: 50
prerequisites: [dsa-trees, dsa-binary-search]
skills: [bst, bst-delete, bst-validate, balanced-trees]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A binary search tree keeps data sorted while you insert and delete, which an array cannot do cheaply. Balanced versions power `std::set` and `std::map`, and their wider cousin, the B-tree, is the index inside PostgreSQL and MySQL. Interviewers love BSTs because insert, delete and "is this a valid BST" test both pointers and reasoning.

## Picture
![diagram](diagram.d2)
Follow the thick arrows: to find 60 you compare with 50 (go right), then 70 (go left), then hit 60. You never look at the left half of the tree.

![delete cases](diagram-delete.d2)
The three delete cases. Only the third one needs the inorder successor.

![balanced vs skewed](diagram-skewed.d2)
The same five keys can give height 3 or height 5. Insert order decides.

## 💡 Understand it simply

**🏠 Real-life picture** A BST is a housing colony where every fork in the road has a signboard with one number on it, and the same rule is painted on every board: "Smaller numbers, take the LEFT road. Bigger numbers, take the RIGHT road." The main gate has the first signboard, 50. To find house 60 you read 50 (60 is bigger, go right), then 70 (60 is smaller, go left), then you are at 60. You never even look at the left half of the colony. A new house is always built exactly where your walk hits a dead end.

- node = one fork with its signboard
- val = the number painted on the signboard
- left = the road to the side where every number is smaller
- right = the road to the side where every number is bigger
- root = the main gate (first signboard)
- nullptr = a dead end (no road yet), the only place a new house can be built
- search = walk from the gate, compare at each board, turn left or right
- height = the longest walk from the gate to a dead end, counted in boards
- skewed tree = a colony built in sorted order: one long straight road, no forks used
- inorder successor = the next bigger number: one step down the right road, then keep left
- delete with two children = repaint the board with the next bigger number, then remove that other board

Our colony after `insert 50 30 70 20 40 60 80 65` (in that order):

```
            50
          /    \
        30      70
       /  \    /  \
     20   40  60   80
                \
                 65
```

Operations (h = height, here 4; n = number of nodes, here 8):

```
operation          plain meaning                                       cost
insert x           walk like search, build at the dead end; dup = skip  O(h)
find x             walk, compare, turn; dead end means NO               O(h)
min / max          keep going left / keep going right                   O(h)
successor of x     right once, then left until you cannot               O(h)
remove leaf        parent's road to it becomes a dead end               O(h)
remove 1 child     parent's road now leads straight to the child        O(h)
remove 2 children  copy successor's value in, remove successor below    O(h)
inorder            left, node, right: prints in sorted order            O(n)
kth k              inorder with a counter, stop at k                    O(h + k)
validate           pass an allowed (low, high) range down               O(n)
```

**🎬 What the program does, step by step**

Trace 1: the insert path decisions. `insertAt(Node*& node, x)` compares at each board and turns.
Addresses: 50 @0x2000, 30 @0x2020, 70 @0x2040, 20 @0x2060, 40 @0x2080, 60 @0x20a0, 80 @0x20c0, 65 @0x20e0.

```
command      decisions on the way down                          link made
insert 50    root is nullptr -> new 50                          root -> 0x2000
insert 30    50: 30 < 50 left; slot nullptr -> new 30           50.left -> 0x2020
insert 70    50: 70 > 50 right; slot nullptr -> new 70          50.right -> 0x2040
insert 20    50: left; 30: 20 < 30 left; nullptr -> new 20       30.left -> 0x2060
insert 40    50: left; 30: 40 > 30 right; nullptr -> new 40      30.right -> 0x2080
insert 60    50: right; 70: 60 < 70 left; nullptr -> new 60      70.left -> 0x20a0
insert 80    50: right; 70: 80 > 70 right; nullptr -> new 80     70.right -> 0x20c0
insert 65    50: 65 > 50 right; 70: 65 < 70 left;
             60: 65 > 60 right; nullptr -> new 65               60.right -> 0x20e0
insert 40    50: left; 30: right; 40: 40 == 40 -> duplicate      nothing changes (returns false)
inorder      20 30 40 50 60 65 70 80                            sorted, as promised
preorder     50 30 20 40 70 60 65 80
```

Trace 2: `find 45` with the loop `while (cur)`.

```
round 1: cur = 50   45 < 50 -> cur = 50.left  = 30
round 2: cur = 30   45 > 30 -> cur = 30.right = 40
round 3: cur = 40   45 > 40 -> cur = 40.right = nullptr
round 4: cur == nullptr -> loop stops -> print NO   (3 boards read, not 8)
```

Trace 3: `remove 50`, the root, which has two children. Every pointer change shown.

```
line / event                                   state after it
removeAt(root, 50)                             node = root slot -> 50 @0x2000
  50 == 50 -> found                            50.left -> 30, 50.right -> 70 : two children (case 3)
  succ = node->right                           succ -> 70 @0x2040
  while (succ->left): round 1                  70.left is 60 -> succ -> 60 @0x20a0
  while (succ->left): round 2                  60.left == nullptr -> loop stops, succ = 60
  node->val = succ->val                        node @0x2000 now holds 60 (the board is repainted)
                                               tree now has 60 twice: at the root and at 0x20a0
  removeAt(node->right, 60)                    node = root.right slot -> 70
    60 < 70 -> removeAt(70.left, 60)           node = 70.left slot -> 60 @0x20a0
    60 == 60 -> found                          60.left nullptr, 60.right -> 65: case 2
    child = node->right                        child -> 65 @0x20e0
    delete node                                memory at 0x20a0 is freed
    node = child                               70.left -> 65 @0x20e0 (the slot is the reference)
    return true
inorder after                                  20 30 40 60 65 70 80
preorder after                                 60 30 20 40 70 65 80
```

```
        60                 <- same node @0x2000, new value
      /    \
    30      70
   /  \    /  \
 20   40  65   80          <- 65 moved up into 70's left slot
```

What if `insertAt` takes `Node*` instead of `Node*&`? `node = new Node(x)` changes only a local copy, so 50.left stays `nullptr`, the new node is never linked in, and its memory leaks.
What if you `delete node` first and then read `node->right` to find the child? You read freed memory: undefined behaviour, and 65 may be lost.
What if you copy the successor's value but forget `removeAt(node->right, 60)`? 60 now appears twice and inorder prints `20 30 40 60 60 65 70 80`.

## Learn
**Step 1: the problem.** You keep a set of numbers and must answer "is x here?" many times while numbers keep arriving and leaving. A sorted array answers with binary search in O(log n), but inserting into the middle shifts every later element: O(n). A linked list inserts in O(1) once you are at the spot, but finding the spot is O(n). We want both: fast search and fast insert or delete.

**Step 2: the idea.** Take binary search and freeze it into pointers. The root is the middle value. Everything smaller hangs on the left, everything bigger on the right, and the same rule holds inside each side. This is a **binary search tree** (BST).

**The rule.** For every node: all values in its left subtree are smaller, all values in its right subtree are larger. In this lesson duplicates are ignored (insert of an existing value does nothing). Other choices exist (count field, or put equals on the right), but pick one and say it.

```cpp
struct Node {
    int val;
    Node* left;    // all smaller values live down here
    Node* right;   // all bigger values live down here
    Node(int v) : val(v), left(nullptr), right(nullptr) {}
};
```

**Step 3: search.** What it does: tells you whether x is in the tree.
1. Start at the root (`cur = root`).
2. If `cur` is `nullptr`, x is not here: stop with NO.
3. If `x == cur->val`, stop with YES.
4. If x is smaller, go to `cur->left`; if bigger, go to `cur->right`. Back to step 2.

```cpp
bool contains(Node* cur, int x) {
    while (cur) {
        if (x == cur->val) return true;
        cur = (x < cur->val) ? cur->left : cur->right;
    }
    return false;
}
```
Cost: O(h) time, because each round moves one level down. O(1) extra space.

**Step 4: insert.** What it does: adds x in the only place where the rule stays true, which is exactly where search fell off.
1. Walk like search.
2. If you meet x, it is a duplicate: do nothing.
3. When you reach a `nullptr` slot, create the node there.

```cpp
bool insertAt(Node*& node, int x) {      // node is a reference to the parent's pointer
    if (!node) { node = new Node(x); return true; }
    if (x == node->val) return false;    // duplicate: ignore
    return x < node->val ? insertAt(node->left, x) : insertAt(node->right, x);
}
```
Taking `Node*&` means "the pointer variable itself", so assigning to it links the new node into its parent with no extra code. When we call `insertAt(node->left, x)`, the reference is the parent's `left` field. Cost: O(h) time, O(h) recursion stack (a loop version is O(1) space).

**Step 5: sorted order, min and max for free.** An inorder walk (left, node, right) of a BST prints values in increasing order, because everything on the left is smaller and is printed first. Min is the leftmost node: keep following `left` until it is `nullptr`. Max is the rightmost. Each is O(h).

**Step 6: successor.** The inorder successor of a node is the next larger value. If the node has a right subtree, it is the leftmost node of that subtree: one step right, then left as far as you can go. In Trace 3 the successor of 50 is 60. The successor never has a left child (otherwise that child would be smaller and come first). This fact makes delete simple.

**Step 7: delete, three cases.** First walk down to the node like search (O(h)). Then:
1. Leaf: delete it, set the parent's pointer to `nullptr`.
2. One child: the parent's pointer skips to that child, then delete the node.
3. Two children: copy the successor's value into the node, then delete the successor from the right subtree. The successor has no left child, so that delete is case 1 or 2.

```cpp
bool removeAt(Node*& node, int x) {
    if (!node) return false;                          // not found
    if (x < node->val) return removeAt(node->left, x);
    if (x > node->val) return removeAt(node->right, x);
    if (!node->left || !node->right) {                // cases 1 and 2
        Node* child = node->left ? node->left : node->right;
        delete node;
        node = child;                                  // parent's slot now points to child
        return true;
    }
    Node* s = node->right;                             // case 3
    while (s->left) s = s->left;
    node->val = s->val;
    return removeAt(node->right, s->val);
}
```
Cases 1 and 2 share code: for a leaf, `child` is `nullptr`, so the parent's slot becomes `nullptr`. Cost: O(h) time; the successor search continues down the same path, so the total is still one root-to-leaf walk.

**Step 8: balanced or skewed.** Every operation walks one root-to-leaf path, so it costs O(h). If keys arrive in random order, h is about O(log n). If they arrive sorted (1, 2, 3, 4, 5), every node has only a right child and h = n, so the BST becomes a slow linked list. Self-balancing trees (red-black, AVL) rotate nodes to keep h = O(log n) always. `std::set` and `std::map` are red-black trees, so use them in real code and contests.

**Step 9: validating a BST.** The classic wrong answer checks only `left->val < node->val < right->val`. That misses a deep node, for example 6 in the left subtree of 5 (6 can be the right child of 3, which is the left child of 5). Correct: pass down an allowed range (low, high) and narrow it as you go.

```cpp
bool valid(Node* n, long long lo, long long hi) {
    if (!n) return true;
    if (n->val <= lo || n->val >= hi) return false;
    return valid(n->left, lo, n->val) && valid(n->right, n->val, hi);
}
// call: valid(root, LLONG_MIN, LLONG_MAX)    (needs <climits>)
```
Cost: O(n) time, O(h) stack.

**Step 10: k-th smallest.** Do an inorder walk with a counter and stop when it reaches k. If k < 1 or k > size, answer -1 (the lab's rule). Cost: O(h + k) when you stop early.

**Edge cases and what the code does**
- Empty tree: search returns NO, min and max have no answer ("empty" in the lab), kth returns -1, height is 0.
- One node: it is both min and max; removing it makes `root` `nullptr`.
- Duplicate insert: ignored, the tree does not change.
- Removing a value that is absent: the walk reaches `nullptr` and returns false ("not found").
- Removing the root: works the same; the reference is `root` itself.
- Sorted inserts: height grows to n, every operation becomes O(n).
- Values near `INT_MAX` or `INT_MIN`: use `long long` bounds in `valid`.

**Complexity** (h = height):

| Operation | Plain BST | Balanced (std::set) |
|---|---|---|
| search, insert, delete | O(h), worst O(n) | O(log n) |
| min, max, successor | O(h) | O(log n) |
| inorder walk | O(n) | O(n) |
| k-th smallest (plain walk) | O(h + k) | O(h + k) |
| validate | O(n) | O(n) |

Space is O(n) for the nodes plus O(h) stack for recursion.

**Common mistakes**
- Passing `Node*` instead of `Node*&` to insert, so the new node is never linked in.
- Validating with only parent and child comparisons.
- Using int bounds in `valid` when values can be INT_MIN or INT_MAX (use long long).
- Forgetting to update the parent pointer on delete, or deleting the node before saving its child.
- In case 3, using the predecessor when the task (and the lab's preorder tests) expect the successor.
- Forgetting to delete the successor after copying its value (the value appears twice).
- Assuming O(log n) for a plain BST. It is O(h).

**Cheat sheet**
```
rule:      left subtree < node < right subtree (duplicates ignored here)
search     go left if smaller, right if bigger      O(h)
insert     search, build at the nullptr slot         O(h)   use Node*&
min / max  leftmost / rightmost                      O(h)
successor  right once, then left all the way         O(h)
delete     leaf -> nullptr | 1 child -> skip | 2 children -> copy successor, delete it
inorder    sorted output                             O(n)
validate   range (lo, hi) with long long             O(n)
h = O(log n) random or balanced, h = n sorted inserts; std::set/map keep O(log n)
```

## Do it
Lab: **BST from scratch** (implement-it-yourself with raw pointers, no `std::set` or `std::map`). You build insert, remove with all three cases, find, min, max, both walks, height, k-th smallest and the destructor, all driven by commands.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz in `quiz.yaml`. Aim for 6/7 before moving on.

## Interview angle
- "Validate a BST" is the classic. Say "range check, not just children" before you code.
- For delete, name the three cases out loud and draw the two-children case.
- Always say O(h), then explain when h is log n and when it is n. Mention red-black trees and `std::set`.
- K-th smallest and "lowest common ancestor in a BST" reuse the ordering rule: go left or right by comparing.
- AI-pair: generated BST code often validates with only parent and child, or forgets `Node*&`. Test a deep violation and a sorted insert order. See `interview.md`.
