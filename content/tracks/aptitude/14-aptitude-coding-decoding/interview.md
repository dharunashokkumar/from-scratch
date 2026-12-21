### Q: You find the text "Uryyb" in a config file during a security review. What is it likely to be, and how do you check?
**Mode:** no-ai

1. Same length as a short word, only letters, capital first letter kept: it
   looks like a letter-shift code, not a hash (hashes are fixed-length hex) and
   not Base64 (which usually has mixed case, digits and often ends in "=").
2. Try the most common shift, ROT13 (every letter moves 13 places; doing it
   twice gives the original):
   - U (21) - 13 = 8 = H
   - r (18) - 13 = 5 = e
   - y (25) - 13 = 12 = l, twice
   - b (2) - 13 = -11 -> wrap: -11 + 26 = 15 = o
3. Result: "Hello". The rule works on every letter, so it is ROT13.

I would add that ROT13 is not security at all: anyone can reverse it, so any
secret stored this way must be treated as exposed and rotated.

**Follow-ups:**
- If ROT13 did not work, what next? (Try all 25 shifts, it takes seconds; then mirror alphabet; then Base64 or hex decoding.)
- How would you store that secret properly? (A secret manager or encrypted store, not the repo.)

### Q: An AI solved a sentence-code question. Check its work.
**Mode:** ai-pair

Question: "ri to pa" means "boys play cricket", "to mu ka" means "cricket is
fun", "ka pa ze" means "fun boys enjoy". What is the code for "boys"?

The AI wrote:

```
"boys" is the first word of sentence 1, and "ri" is the first code.
So boys = ri.
```

The mistake: the AI assumed the codes are in the same order as the words. In
these questions the order is hidden; only shared words and shared codes tell
you anything.

Correct method:
1. Sentences 1 and 3 share the word "boys" and the code "pa". So boys = **pa**.
2. Check with the others: sentences 1 and 2 share "cricket" and "to"; sentences
   2 and 3 share "fun" and "ka". In sentence 1 that leaves ri = play. Every code
   is used exactly once, so the answer is consistent.

**Follow-ups:**
- What is the code for "enjoy"? (Sentence 3: ka = fun, pa = boys, so ze = enjoy.)
- When is "cannot be determined" the right answer? (When two unknown words appear only in the same single sentence, their codes cannot be told apart.)

### Q: I give you three input-output examples of a hidden function. How do you work out what it does?
**Mode:** no-ai

This is coding-decoding with code instead of letters.

1. Line the examples up and look at what changes and what stays the same
   (length, characters, order, type).
2. Form the simplest rule that explains the first example.
3. Test it on the second and third examples. If one fails, refine the rule;
   do not ignore the example that does not fit.
4. Predict the output for a new input I choose myself, especially an edge case
   (empty input, wrap-around like "z", repeated characters), and ask to run it.
5. Say clearly if two different rules still fit all examples; then ask for one
   more example that tells them apart.

**Follow-ups:**
- Give an example where two rules fit the same examples. (Inputs 1, 2 -> outputs 2, 4 fit "double it" and also "2 to the power n". Input 3 tells them apart: 6 or 8.)
- How does this relate to debugging? (You infer the bug's rule from failing and passing cases, then test the hypothesis on a new case.)

### Q: If TIGER is coded as 59, what is the code for LION? Explain aloud.
**Mode:** no-ai

1. Guess the simplest number code: the sum of letter positions.
2. Check on TIGER: T 20 + I 9 + G 7 + E 5 + R 18 = 59. It matches, so the rule
   is the sum of positions.
3. LION: L 12 + I 9 + O 15 + N 14 = **50**.

I would say that one example fits several rules (sum, or sum of positions from
the end gives 5 x 27 - 59 = 76, which does not match, so that one is out). If
the interviewer gave a second example I would confirm the rule on it before
answering.

**Follow-ups:**
- What if the code were 64 for TIGER? (59 + 5 = 64: maybe sum + number of letters; LION would be 50 + 4 = 54. Ask for a second example to be sure.)
- How do you find positions fast? (EJOTY anchors: E5 J10 O15 T20 Y25.)
