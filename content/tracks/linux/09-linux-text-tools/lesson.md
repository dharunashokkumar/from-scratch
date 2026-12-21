---
id: linux-text-tools
title: "Text tools: grep, cut, sort, uniq, sed, awk"
track: linux
level: 1
minutes: 35
prerequisites: [linux-pipes-redirection]
skills: [grep, cut, sort-uniq, tr, sed, awk, log-parsing]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Servers speak in text: logs, configs, command output. "Which IP sends the most
requests?" or "how many 500s in the last hour?" are real on-call questions, and
a common interview round (practical scripting / log parsing) asks exactly that,
live, in a terminal. Small tools joined with pipes answer them in one line.

## Picture
![diagram](diagram.d2)

How awk sees one line of a web server log:

![fields](diagram-fields.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A log file is a **big pile of postcards** in a post
office sorting room. Each line is one postcard. On every postcard the same
boxes are filled in the same order, separated by spaces: sender IP, time,
request, status, size, browser. A team of clerks stands along **conveyor
belts**; each clerk does one small job and passes the pile on.

- line = one **postcard**
- field / column = one **box** on the postcard ($1 = first box, $9 = ninth box)
- delimiter = the **line drawn between boxes** (a space, a `:`, a `,`)
- `|` = the **conveyor belt** between two clerks
- grep = the **sieve clerk**: keeps only postcards that contain a word or pattern (`-v`: keeps the others)
- regex = the **description** the sieve clerk looks for ("starts with 5, then two digits")
- cut = the **scissors clerk**: cuts one box out of every postcard
- sort = the **ordering clerk**: puts the postcards in order
- uniq = the **stacking clerk**: merges postcards that are equal **and lying next to each other**; `-c` writes how many
- head / tail = **take the top few** / the bottom few of the pile
- tr = the **rubber-stamp clerk**: swaps or erases single letters
- sed = the **correction-tape clerk**: find and replace text on every postcard
- awk = the **accountant** with a calculator and a notebook: reads boxes, checks conditions, adds up, keeps tallies, and reports at the END

Which clerk to call:

```
tool + flag        plain meaning                          consequence
-----------------  -------------------------------------  ------------------------------------------
grep word          keep lines containing word             case matters: Firefox != firefox
grep -i            ignore upper/lower case                Firefox = firefox
grep -v            keep lines that do NOT match           filter noise out
grep -c            print only how many lines match        a number, not the lines
grep -E            extended regex: + ? | ( ) work          ' (500|502|503) '
grep -o            print only the matching part           one match per line
cut -d: -f1,7      split on ":", keep boxes 1 and 7        one-character delimiter only
sort               text order                              10 comes before 9
sort -n            number order                            9, 10, 100
sort -r / -u / -k2 reverse / drop repeats / by box 2
uniq -c            merge NEIGHBOUR repeats, count them     sort first, or counts are wrong
tr 'a-z' 'A-Z'     swap letters                            works on characters, not words
sed 's/a/b/'       replace the FIRST a on each line        later matches on that line stay
sed 's/a/b/g'      replace EVERY a on each line
sed -i             edit the file itself                    no undo: preview first, or -i.bak
awk '{print $7}'   print box 7 of each line                splits on any run of spaces
awk 'END {...}'    run once after the last line            totals, reports
```

🎬 **What the pipeline does, step by step.** Take the first 5 lines of the
lab's access log (`head -n 5 logs/access.log > five.log`). Boxes 1, 9 and 10:

```
line 1   198.51.100.23  status 200  bytes 831
line 2   198.51.100.23  status 403  bytes 3135
line 3   192.0.2.99     status 503  bytes 4765
line 4   198.51.100.23  status 200  bytes 2050
line 5   192.0.2.99     status 403  bytes 672
```

Question: which IP sent the most requests?

```
stage of the pipeline                 what comes out of it
------------------------------------  ---------------------------------------------------------------
awk '{print $1}' five.log             .23  .23  .99  .23  .99      (one IP per line, 5 lines)
  | uniq -c       (the mistake)       2 .23 / 1 .99 / 1 .23 / 1 .99  (only neighbours merged: WRONG)
  | sort          (the fix)           .99  .99  .23  .23  .23      (equal lines are now neighbours)
  | uniq -c                           2 192.0.2.99 / 3 198.51.100.23
  | sort -nr                          3 198.51.100.23 / 2 192.0.2.99  (biggest number first)
  | head -n 1                         3 198.51.100.23
  | awk '{print $2}'                  198.51.100.23
```

Now the same answer plus the total bytes in **one** awk, round by round:

```
awk '{c[$1]++; s += $10} END {for (k in c) print c[k], k; print "bytes", s}' five.log

round                                 state after it
------------------------------------  ---------------------------------------------------------------
start                                 c = { }                                  s = 0
line 1  198.51.100.23 ... 831         c = { 198.51.100.23: 1 }                 s = 831
line 2  198.51.100.23 ... 3135        c = { 198.51.100.23: 2 }                 s = 3966
line 3  192.0.2.99    ... 4765        c = { 198.51.100.23: 2, 192.0.2.99: 1 }  s = 8731
line 4  198.51.100.23 ... 2050        c = { 198.51.100.23: 3, 192.0.2.99: 1 }  s = 10781
line 5  192.0.2.99    ... 672         c = { 198.51.100.23: 3, 192.0.2.99: 2 }  s = 11453
no line 6: input ends -> END runs     prints  3 198.51.100.23 / 2 192.0.2.99 / bytes 11453
```

What if you run `sed 's/old-api\.internal/api.prod.internal/' upstream.conf`
without the `g`? The health-URL line has the name twice, and only the first
one changes: `http://api.prod.internal:8080/health http://old-api.internal:8081/health`.
Half-migrated configs like this cause outages.

## Learn

Each tool does one job. You chain them with `|`. The examples use the lab's
access log, where one line looks like this:

```
198.51.100.23 - - [21/Dec/2026:10:00:00 +0000] "GET /api/users HTTP/1.1" 200 831 "-" "kube-probe/1.31"
```

Split on spaces, box 1 is the IP, box 7 the path, box 9 the status and box 10
the size in bytes.

### 1. grep: keep the lines (rows) that match a pattern

| Flag | Meaning |
|---|---|
| `-i` | ignore upper/lower case |
| `-v` | invert: keep lines that do NOT match |
| `-c` | print only the count of matching lines |
| `-E` | extended regex: `grep -E ' (500\|502\|503) '` |
| `-o` | print only the matching part, one per line |
| `-r` | search all files in a folder tree |

Two more you will use: `-n` prints line numbers, `-m 2` stops after 2 matches.

```
$ grep -c 'firefox' logs/access.log
0
$ grep -ci 'firefox' logs/access.log
135
```

Surprise: the first answer is 0 because the log says `Firefox` with a capital
F. When a count looks wrong, try `-i`.

### 2. Regex: describing a pattern

A **regex** (regular expression) is a pattern: `^` = line start, `$` = line end,
`.` = any character, `[0-9]` = one digit, `+` = one or more (with `-E`).

More pieces, built up step by step for "a 5xx status":
1. `5` matches the digit 5 anywhere, even inside `4765` (a byte size). Too loose.
2. `5[0-9][0-9]` (or with `-E`, `5[0-9]{2}`) means 5 then two digits. Better,
   but still too loose: it also matches the `500` inside a size like `15003`.
3. `" 5[0-9]{2} ` adds the quote and space that sit before the status and the
   space after it. Now only the status box matches. `{2}` means "exactly twice".
4. In a pattern, `.` is "any character", so to match a real dot write `\.`
   (`old-api\.internal`).

### 3. cut: keep some columns

`cut -d: -f1,7 /etc/passwd` splits on `:` (the
**delimiter**) and keeps fields 1 and 7:

```
$ cut -d: -f1,7 /etc/passwd | head -n 2
root:/bin/bash
daemon:/usr/sbin/nologin
```

It splits on exactly one character, so it struggles with runs of spaces:
`echo '  a   b' | cut -d' ' -f2` prints an empty line (box 2 is the empty
text between the first two spaces), while `awk '{print $2}'` prints `b`. Use
`cut` for clean `:` or `,` data, awk for space-aligned output.

### 4. sort: put lines in order

**sort** orders lines: `-n` numeric, `-r` reverse, `-k2` by the 2nd column,
`-u` drop duplicates. Without `-n`, `10` sorts before `9` (text order):

```
$ printf '10\n9\n100\n' | sort        ->  10 100 9
$ printf '10\n9\n100\n' | sort -n     ->  9 10 100
```

Text order compares character by character, and `1` comes before `9`.

### 5. uniq: merge neighbours, and why sort comes first

**uniq** merges *neighbouring* equal lines; `uniq -c` adds a count. It only
sees neighbours, so always `sort` first. The famous counting idiom:

```
... | sort | uniq -c | sort -nr | head
```

Read it as four steps:
1. `sort`: put equal lines next to each other.
2. `uniq -c`: turn each run into one line with its count in front.
3. `sort -nr`: order by that count, biggest first (`-n` because counts are numbers).
4. `head`: keep the top 10 (or `head -n 3` for three).

### 6. head, tail and tr

**head / tail** keep the first / last lines (`-n 3`). **tr** swaps or deletes
characters: `tr 'a-z' 'A-Z'`, `tr -d '"'`, `tr -s ' '` (squeeze repeats).

```
$ echo 'GET /Api' | tr 'a-z' 'A-Z'
GET /API
$ echo 'a    b' | tr -s ' '
a b
```

`tr` reads only stdin and works on single characters: `tr 'abc' 'xyz'` maps a
to x, b to y, c to z. It cannot replace a word; that is sed's job.

### 7. sed: find and replace in a stream

**sed** edits a stream. The workhorse is substitute:
`sed 's/old/new/g' file` (`g` = every match on the line, not just the first).
`sed -i` edits the file **in place** (no undo, so try it without `-i` first, or
use `-i.bak` to keep a backup).

The safe routine:
1. Preview: `sed 's/old-api\.internal/api.prod.internal/g' upstream.conf`
   prints the changed text; the file is untouched.
2. Apply with a backup: `sed -i.bak 's/.../.../g' upstream.conf` writes the
   new file and keeps the old one as `upstream.conf.bak`.
3. Check: `diff upstream.conf.bak upstream.conf` shows exactly what changed.

Other useful sed jobs: `sed -n '2p' file` prints only line 2, `sed '/^#/d' file`
deletes comment lines.

### 8. awk: a tiny language for columns

**awk** is a tiny language for columns. It splits each line on spaces into
`$1, $2, ...`; `$0` is the whole line and `NF` is the number of fields. Any
run of spaces counts as one separator. `-F:` sets another separator:
`awk -F: '$3 >= 1000 {print $1}' /etc/passwd` lists human users. (On Ubuntu
`awk` is `mawk`; the basics are the same in `gawk`.)

An awk program is `pattern {action}`. For each line, step by step:
1. awk reads the line and splits it into fields.
2. If the pattern is true (or there is no pattern), it runs the action.
3. After the last line it runs the `END { ... }` block once.

| Goal | awk |
|---|---|
| print column 7 | `awk '{print $7}'` |
| only some rows | `awk '$9 >= 500 {print $1}'` |
| sum a column | `awk '{s += $10} END {print s}'` |
| count per key | `awk '{c[$1]++} END {for (k in c) print c[k], k}'` |

`END { ... }` runs once after the last line. `c[$1]++` is an **array** keyed by
the IP, counting as it goes. Variables start at 0, so no setup is needed. The
`for (k in c)` loop prints in no fixed order; add `| sort -nr` to rank.

`$9 ~ /^5/` means "field 9 matches the regex `^5`": a status starting with 5.
Gotcha: the user agent box `"Mozilla/5.0 (X11; Linux x86_64) Firefox/133.0"`
contains spaces, so on those lines `NF` is larger. Count fields from the left
(boxes 1 to 10 are always the same), never from the right.

### 9. Building a pipeline live

The habit interviewers want, for "count 5xx per path":
1. Look at the raw data: `head -n 3 logs/access.log`.
2. Keep the rows: `awk '$9 ~ /^5/' logs/access.log | head -n 3`.
3. Keep the column: add `| awk '{print $7}'`, check with `head` again.
4. Count: add `| sort | uniq -c | sort -nr`.
5. Only then remove the `head` and run it on everything.

Rule of thumb: grep for rows, cut or awk for columns, sort + uniq for counting,
sed for find-and-replace, awk when you need math or conditions.

## Do it
Open the lab: you get a 400-line web server access log and a config file. Find
the top IP, count server errors, rank paths, sum bytes, list status codes, and
fix a hostname with `sed -i`.

## Check yourself
Take the quiz: which flag does what, why `uniq` needs `sort`, and reading awk.

## Interview angle
Expect a live log-parsing task: "top 10 IPs", "count of 5xx per path". Talk
while you build the pipeline step by step, check the output of each stage with
`head`, and mention edge cases (quotes in user agents, numeric vs text sort).
