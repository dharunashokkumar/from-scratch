---
id: cicd-yaml
title: "YAML: the language of pipeline files"
track: cicd
level: 1
minutes: 25
prerequisites: [cicd-pipeline-idea]
skills: [yaml, config-files]
interview_modes: [no-ai]
---

## Why it matters
GitHub Actions, GitLab CI, Docker Compose, Kubernetes and Ansible all read YAML
files. YAML looks like a simple list of notes, and that is the trap: one missing
space changes the meaning, and often there is no error message. Many red first
pipelines are YAML mistakes, not program mistakes. An hour with the rules saves you
days of "push and hope".

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **cupboard with labelled drawers**.

- map = the cupboard: each drawer has a label and something inside (`key: value`)
- key = the label on a drawer, each label only once
- value = what lies in the drawer
- list = a numbered stack in a drawer, one thing on the other (`- item`)
- nested map = a small cupboard inside a drawer
- indentation = how deep you have reached into the cupboard (spaces at the start of a line)
- parser = the person who reads your labels aloud, exactly as written

How to write each kind of value:

```
you write          the parser reads        note
-----------------  ----------------------  ---------------------------------
port: 8080         the number 8080         no quotes
version: "3.10"    the text 3.10           quotes keep it a text
debug: true        yes or no: true         also called a boolean
owner: null        nothing, empty          the same as writing no value
stages: [a, b]     a list of two texts     short form of two lines with -
run: |             several lines of text   keeps each line break
note: >            one long line of text   turns line breaks into spaces
```

🎬 **What the parser does, step by step.** It reads a small file line by line.

```
line in the file          state after it (what the parser has built)
------------------------  -------------------------------------------
job: test                 {job: test}
steps:                    {job: test, steps: ?}
  - run: make lint        steps = [ {run: make lint} ]
  - run: make test        steps = [ {run: make lint}, {run: make test} ]
    name: Tests           the second item gets a name too
retries: 2                back at the edge: {job, steps, retries: 2}
end of the file           finished: 3 keys, steps has 2 items
```

If `name: Tests` stood two spaces further left, it would no longer belong to the
second step, and the parser would report an error.

## Learn

### 1. Maps: a label and a value

A **map** is a set of pairs: key, colon, space, value. The space after the colon is
required. A value can be a map again. Then it stands on the next lines, a bit
further to the right:

```
$ cat app.yaml
name: tea-app
server:
  host: shop.example.com
  port: 8080
$ python3 show.py app.yaml
{
  "name": "tea-app",
  "server": {
    "host": "shop.example.com",
    "port": 8080
  }
}
```

`show.py` is a script of two lines that reads YAML and prints JSON, a format with
visible brackets. It shows what the parser really understood.

The spaces at the start of a line decide what belongs together. All keys of one map
must begin in the same column. Two spaces per level is the usual style. A tab is not
allowed there.

The path to a value is written with dots in most documents: `server.port` is 8080.
So the sentence "set `server.port`" means: under `server`, one level deeper, the key
`port`.

### 2. Lists, and lists of maps

A **list** has one dash and a space for each item. In pipeline files you mostly see
a list of maps, and this is where beginners get lost:

```
$ cat steps.yaml
branches: [main, dev]
steps:
  - name: Check
    run: make lint
  - name: Tests
    run: make test
$ python3 show.py steps.yaml
{
  "branches": [
    "main",
    "dev"
  ],
  "steps": [
    {
      "name": "Check",
      "run": "make lint"
    },
    {
      "name": "Tests",
      "run": "make test"
    }
  ]
}
```

Each dash starts a **new item**. `name` and `run` belong to the same item, because
they begin in the same column. A common mistake is a dash before both:

```
  - name: Check
  - run: make lint
```

That is correct YAML, but it means two steps: one that has only a name and does
nothing, and one without a name. The parser cannot know that you wanted something
else. The tool that uses the file complains later, or it does not.

`[main, dev]` is the short form of a list, useful for a few simple words.

### 3. Text, number or true and false

You do not write the type, the parser guesses it. Its guess can surprise you:

```
$ cat types.yaml
python: 3.10
quoted: "3.10"
country: no
switch: on
code: 007
time: "08:30"
$ python3 show.py types.yaml
{
  "python": 3.1,
  "quoted": "3.10",
  "country": false,
  "switch": true,
  "code": 7,
  "time": "08:30"
}
```

`3.10` became the number 3.1, because a number has no zero at the end. A pipeline
would now install Python 3.1. This happens in real projects. The code of Norway,
`no`, became `false`, and `on` became `true`.

The reason for the last two is the version of the language. YAML 1.1 reads `yes`,
`no`, `on` and `off` as true or false, and this Python module follows it. YAML 1.2
reads only `true` and `false` that way. You often do not know which one a tool uses.
So the safe rule is: put quotes around every text that looks like a number, a date,
a time, or one of these words. Versions always get quotes.

### 4. Several lines of text: | and >

A step often needs several commands. The sign `|` keeps the line breaks, and `>`
folds the lines into one:

```
$ cat text.yaml
run: |
  make lint
  make test
note: >
  This job checks
  every pull request.
$ python3 show.py text.yaml
{
  "run": "make lint\nmake test\n",
  "note": "This job checks every pull request.\n"
}
```

`\n` is the sign for a line break. With `|` the shell gets two commands on two
lines. With `>` it would get one line, `make lint make test`, and that is a
different command: `make` would look for a target called `make`.

So take `|` for scripts and `>` for long sentences. The text belongs to the block
as long as it is further to the right than the key. Inside the block YAML signs
such as `#` and `:` are normal text.

Both signs keep one line break at the very end. `|-` and `>-` remove it. You need
that when the exact text matters, for example for a password or a file name.

### 5. The classic mistakes

```
$ cat -T tab.yaml
job:
^Iname: test
$ python3 show.py tab.yaml 2>&1 | tail -n 3
yaml.scanner.ScannerError: while scanning for the next token
found character '\t' that cannot start any token
  in "tab.yaml", line 2, column 1
$ cat colon.yaml
message: Note: closed on Sunday
$ python3 show.py colon.yaml 2>&1 | tail -n 3
            self.get_mark())
yaml.scanner.ScannerError: mapping values are not allowed here
  in "colon.yaml", line 1, column 14
$ cat space.yaml
port:8080
$ python3 show.py space.yaml
"port:8080"
$ cat twice.yaml
run: make test
run: make build
$ python3 show.py twice.yaml
{
  "run": "make build"
}
```

1. **A tab** at the start (`cat -T` shows it as `^I`). Set your editor to insert spaces.
2. **A colon with a space inside a text.** Put the whole text in quotes.
3. **No space after the colon.** There is no error: the whole line is one text.
4. **The same key twice.** This parser keeps the last one silently. Others report an error.

Also, `#` after a space starts a comment. In `color: #ff0000` the value is empty.

### 6. Correct YAML can still be wrong

There are two separate questions:

- **Is it YAML?** A parser answers this. Every language has one, and `show.py` is enough.
- **Does the tool understand it?** `runs_on: ubuntu` is perfect YAML, but GitHub Actions knows only the key `runs-on`.

For the second question you need the documentation of the tool, or a checker made for
it. **actionlint** checks GitHub workflow files, and GitLab has a **CI Lint** page.
Many editors show mistakes while you type, if you install their YAML extension.

A good habit before each push: look at the change, read the file through a parser,
and ask "is this item where I think it is?". When you copy an example from a
website, check the indentation first, because it often gets lost on the way.

Comments are allowed and useful. Write *why* something is there: `# 3.10, because
the server has no newer one`.

## Do it
Open the lab. You write three YAML files from plain descriptions, repair values with
the wrong type, and find the mistakes in a broken file.

## Check yourself
Take the quiz: indentation, types, and the two signs for long texts.

## Interview angle
A favourite question is "What is wrong with `python: 3.10`?". Say what the parser
makes of it, why, and the rule you follow: versions always in quotes.
