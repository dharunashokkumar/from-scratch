---
name: diagram-style
description: House style for every diagram the tutor draws (D2 first, ASCII in the terminal, Mermaid allowed). Use whenever you explain a concept, start a lesson, answer "draw it", or put a picture in a proposal or lab.
user-invocable: false
---

# Diagram style

The learner thinks in pictures. Every explanation starts with one. A picture
comes before the words, and the words then walk through the picture.

## Pick the format

| Where it will be seen | Format |
|---|---|
| Terminal chat (default in Claude Code) | ASCII, max 72 columns |
| A file the platform renders (lesson, proposal, lab) | D2 (`diagram.d2`, `diagram-<name>.d2`) |
| Learner asks for Mermaid, or a sequence the D2 renderer makes ugly | Mermaid |

In chat, draw ASCII even when a D2 file exists; offer the D2 source only if asked.

## Pick the kind

| The idea is about... | Draw a... | Example |
|---|---|---|
| Messages over time between parties | sequence | TCP handshake, HTTP request, OAuth |
| Steps or decisions | flow | troubleshooting loop, "who are you?" permission check |
| Things stacked on things | layers | OSI/TCP-IP, kernel/user space, container on host |
| Parts and how they connect | boxes and arrows | load balancer -> app -> db |
| Memory or data layout | grid / table | array cells, prefix sums, permission bits |
| State changes | state machine | TCP states, process states |

## Rules (both formats)

1. One concept per diagram. Two ideas = two diagrams.
2. At most 12 nodes. If it needs more, zoom out or split.
3. Every arrow has a label that says what moves or why ("SYN", "reads", "yes").
4. Use the real names the learner will type or see (`ls -l`, `SYN-ACK`, `/etc/passwd`).
5. Left to right for flow and time; top to bottom for layers (top = closest to the user).
6. After the picture: 1-3 sentences that walk through it in order.
7. Never decorate. No legend unless colours carry meaning.

## D2 template

```d2
direction: right

title: "What this shows, in one line" {shape: text; style.font-size: 20}

client: Client
server: Server {shape: rectangle}
db: Database {shape: cylinder}

client -> server: "1. request"
server -> db: "2. query"
db -> server: "3. rows"
server -> client: "4. response"
```

D2 shapes to use: `rectangle` (default), `cylinder` (storage), `diamond`
(decision), `hexagon` (command the learner types), `person` (a user), `text`
(captions), `sequence_diagram` for sequences. Containers group related nodes
(`host: Host { app; db }`). Colours only for meaning: green `#d8f3dc` = allowed /
healthy, yellow `#fff3bf` = partial, red `#ffe3e3` = denied / broken.

## ASCII rules

- Width <= 72 columns, so it fits a split terminal.
- Boxes with `+--+` and `|`, or Unicode box chars (`┌─┐│└┘`). Do not mix both in one diagram.
- Arrows: `-->`, `<--`, `|` + `v` for down. Label arrows on the line or just above it.
- Sequence diagrams: one vertical lane per party, time goes down.
- Put the diagram in a fenced code block so spacing survives.

## Example 1: TCP three-way handshake (sequence)

ASCII (chat):
```
  Client                                Server
    |                                     |   (LISTEN)
    |------ SYN  seq=100 ---------------->|
    |                                     |   (SYN-RECEIVED)
    |<----- SYN-ACK seq=300 ack=101 ------|
    |                                     |
    |------ ACK  ack=301 ---------------->|
 (ESTABLISHED)                       (ESTABLISHED)
```
Walk-through: the client picks a starting number, the server answers with its
own number and "I got yours + 1", the client confirms. Now both sides can send.

D2 (file):
```d2
shape: sequence_diagram
client: Client
server: Server
client -> server: "SYN seq=100"
server -> client: "SYN-ACK seq=300 ack=101"
client -> server: "ACK ack=301"
client <-> server: "data flows (ESTABLISHED)"
```

## Example 2: Linux permission bits (grid + decision)

ASCII (chat):
```
  ls -l:   -  rwx  r-x  ---   alice devs deploy.sh
           |   |    |    |
        type owner group other
                7    5    0      -> chmod 750 deploy.sh
              4+2+1 4+0+1  0

  Who is asking?
  owner? --yes--> use owner bits
     |no
  in group? --yes--> use group bits
     |no
  use other bits   (only ONE set is ever checked)
```

D2 (file): see `content/tracks/linux/06-linux-permissions/diagram.d2` style:
a `grid-columns: 3` container for u/g/o, a hexagon for the `chmod` command, and a
`check` container with two diamonds for the decision.

## Bad vs good

Bad: 20 boxes for "how the internet works", unlabelled arrows, a legend.
Good: 4 boxes (browser, DNS, server, response) with numbered labelled arrows,
then a second small diagram if they ask about DNS.
