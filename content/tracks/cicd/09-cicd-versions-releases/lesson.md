---
id: cicd-versions-releases
title: "Versions and releases: build once, promote the same file"
track: cicd
level: 2
minutes: 30
prerequisites: [cicd-secrets]
skills: [semantic-versioning, releases, changelog, checksums]
interview_modes: [no-ai]
---

## Why it matters
"Which version is running in production?" Many teams cannot answer this at once,
and during a failure it costs them an hour. A version number, a tag and one fixed
file per version solve it. They also make a rollback easy, because the old file is
still there. In interviews you will be asked what 2.0.0 means after 1.9.4, and why
you should not build again for production.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a factory for **medicine**.

- version = the batch number printed on each box
- release = a batch that is approved and may be sold
- tag = the entry in the factory book: batch 1.5.0 was made from exactly this recipe
- changelog = the leaflet: what is new, what was repaired
- artifact = the sealed box itself
- checksum = the seal: if one pill is changed, the seal does not match
- promote = the same sealed box goes from the test shelf to the shop shelf
- building again = mixing a new batch and hoping that it is the same

What the three numbers in 1.4.2 tell the user:

```
part    example          raise it when                 what a user must do
------  ---------------  ----------------------------  --------------------
MAJOR   1.4.2 -> 2.0.0   something old stops working   read, then adapt
MINOR   1.4.2 -> 1.5.0   new things, the old works on  nothing, just update
PATCH   1.4.2 -> 1.4.3   only repairs                  nothing, just update
```

🎬 **What the system does, step by step.** Ravi releases 1.5.0.

```
step                       store of releases     staging   production
-------------------------  --------------------  --------  ----------
start                      1.4.2                 1.4.2     1.4.2
tag v1.5.0 is pushed       1.4.2                 1.4.2     1.4.2
pipeline builds ONCE       1.4.2, 1.5.0 (a3f1)   1.4.2     1.4.2
promote to staging         no change             a3f1      1.4.2
tests on staging: green    no change             a3f1      1.4.2
promote to production      no change             a3f1      a3f1
problem: promote 1.4.2     no change             a3f1      1.4.2
```

`a3f1` is the start of the checksum. If the pipeline built again for production, a
newer library could slip in, and nobody would have tested that box.

## Learn

### 1. Semantic versioning

**Semantic versioning** (SemVer) gives the three numbers a meaning:
MAJOR.MINOR.PATCH. It always asks: what does this mean for the people who *use* my
program or library?

- You repair a wrong total: PATCH.
- You add a new command, and everything old works as before: MINOR, and PATCH goes back to 0.
- You rename a command, so scripts of users break: MAJOR, and the other two go back to 0.

The numbers do not tell how much work it was. A repair that took a week is still a
PATCH, and a rename that took a minute is still a MAJOR.

If a release has a repair and a new feature, the biggest change decides: MINOR.
The numbers are not decimal: 1.10.0 comes after 1.9.0.

```
$ printf '1.10.0\n1.9.0\n1.2.0\n' | sort
1.10.0
1.2.0
1.9.0
$ printf '1.10.0\n1.9.0\n1.2.0\n' | sort -V
1.2.0
1.9.0
1.10.0
```

`sort` compares letters and gets it wrong, `sort -V` knows versions. Versions that
begin with 0, such as 0.3.1, say: "still in development, anything may change". A name
such as `2.0.0-rc.1` is a **pre-release**, a try before 2.0.0.

### 2. The tag connects number and code

A version is worth something only if you can find the code behind it. A Git **tag**
does that:

```
$ git log --oneline v1.4.2..main
be6cde4 fix: open on Sunday
66e18f3 feat: add juice
$ git tag -a v1.5.0 -m "Version 1.5.0"
$ git push origin v1.5.0
To /home/ravi/server.git
 * [new tag]         v1.5.0 -> v1.5.0
$ git describe
v1.5.0
```

`-a` makes an annotated tag with author, date and message. `git push` does not send
new tags by itself, so you name the tag. `git describe` answers "which version is
this?".

Two rules: tag only a commit whose checks are green, and never move a published tag.
If 1.5.0 is broken, release 1.5.1. Others may already have the old 1.5.0, and two
different things with the same number are a nightmare.

On GitHub a **release** is a page for a tag, with notes and files to download. A
workflow can start with `on: push: tags: ["v*"]`.

### 3. A changelog is for people

`git log` is written for developers. A **changelog** is written for users: what is
new, what was repaired, what must I do?

```
$ cat CHANGELOG.md
# Changelog

## 1.5.0 - 2026-12-01
### Added
- Juice is on the menu.
### Fixed
- The shop page is open on Sunday.

## 1.4.2 - 2026-11-20
### Fixed
- The price of tea is 12.
```

The newest version stands at the top. For a MAJOR version the most important part
is the way to adapt: "rename `--cost` to `--price`".

Tools can prepare the text. Many teams write commit messages in a fixed form, called
**Conventional Commits**: `fix:` for a repair, `feat:` for a feature, and a `!` or
the words `BREAKING CHANGE` for something that breaks. A program can read them, propose
the next number, and collect the lines. Read the result before you publish it. "fix:
typo again" helps no user.

### 4. Build once

The pipeline builds the version **one time** and stores the result in a place for
releases. Then staging and production get this same file.

Why not build again for production? Because the same source does not guarantee the
same result. Between two builds a library can get a new version, the build machine
can be updated, or somebody has moved a tag. Then the thing that you tested is not
the thing that you deploy.

The file must not know in which environment it runs. So settings such as the address
of the database do not belong inside. They come from outside at the start, usually as
environment variables. Then one file fits everywhere:

```
$ SHOP_URL=https://staging.example.com python3 app.py
shop at https://staging.example.com
$ SHOP_URL=https://shop.example.com python3 app.py
shop at https://shop.example.com
```

If your build has a line such as "if production, then compile differently", you
have two products, and you test only one of them.

### 5. The checksum proves that it is the same file

A **checksum** is a short fingerprint of a file. SHA-256 is the usual kind:

```
$ sha256sum tea-app-1.5.0.txt > SHA256SUMS
$ cat SHA256SUMS
5871707984e5ca9d1ff9239ee37fc270a381206fa67f3d05341f4eb29bfa2fac  tea-app-1.5.0.txt
$ sha256sum -c SHA256SUMS
tea-app-1.5.0.txt: OK
$ echo " " >> tea-app-1.5.0.txt
$ sha256sum -c SHA256SUMS
tea-app-1.5.0.txt: FAILED
sha256sum: WARNING: 1 computed checksum did NOT match
$ echo $?
1
```

One extra space, and the check fails with exit code 1. So a deploy script checks the
sum before it installs the file, and stops if it does not fit.

A checksum finds damage and mix-ups. It does not prove *who* made the file: an
attacker who can replace the file can replace the sum next to it as well. For that
you need a **signature**, which needs a key that the attacker does not have.

### 6. Promote, and go back

To **promote** means: the same version moves on to the next environment. Nothing is
built, only copied and started:

```
build -> store: tea-app 1.5.0 (sum a3f1...)
                  |-> staging      today, 10:00, tests green
                  |-> production   today, 14:00, the same a3f1...
```

This has three good effects:

- **You know what runs.** Each environment has one version number. Let the app show it, for example at the address `/version`.
- **A rollback is only another promotion.** Version 1.4.2 still lies in the store, so you deploy it again. No build under pressure.
- **Approval is simple.** A person approves "1.5.0", not "whatever is on main right now".

Keep old versions for some time, and delete them by a rule, for example "keep the last
ten". Never write over a stored version. A good store refuses a second 1.5.0.

## Do it
Open the lab. You choose version numbers, write a changelog and a tag, build a
release once, and write a promote script that checks the seal.

## Check yourself
Take the quiz: the three numbers, tags, and building once.

## Interview angle
Say it as one chain: a tag starts the build, the build makes one file with a
checksum, staging and production get this same file, settings come from outside. Then
the rollback is "deploy the previous version from the store".
