---
id: linux-files
title: Files and directories
track: linux
level: 0
minutes: 15
prerequisites: []
skills: [ls, cd, paths]
interview_modes: [no-ai]
---
## Why it matters
Everything on a Linux server is a file. You cannot debug what you cannot find.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 Real-life picture: the file system is a building with rooms inside rooms.

`/` = the front door of the building.
`/home` = the corridor where everyone's rooms are.
`/home/you` = your own room.

```
pwd           which room am I standing in?   prints /home/you
cd /home      walk to the corridor            now in /home
cd you        walk into the room "you"        now in /home/you (relative)
cd ..         step back one room              now in /home
```

🎬 What the shell does, step by step

```
cd /          stand at the front door        pwd -> /
ls            look around                     bin etc home ...
cd home       enter the corridor              pwd -> /home
cd you        enter your room                 pwd -> /home/you
cd notes      no such room                    error: No such file or directory
```

Without the leading `/`, `cd home` only works when you are already at the front door.

## Learn
A **path** is the address of a file. `/` is the root. `ls` lists, `cd` moves.

## Do it
Open the lab and make your first directory.

## Check yourself
Take the quiz.

## Interview angle
Expect "what is the difference between an absolute and a relative path?"
