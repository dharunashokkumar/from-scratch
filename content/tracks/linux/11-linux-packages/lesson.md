---
id: linux-packages
title: "Installing software: apt and dpkg"
track: linux
level: 1
minutes: 20
prerequisites: [linux-users-groups]
skills: [apt, dpkg, repositories, dependencies, apt-mark-hold, deb-files, supply-chain-basics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every server you build starts with installing software, and many outages start
with an upgrade nobody planned. You need to install the right version, know
which package a file came from, stop a critical package from changing, and
clean up without leaving junk. Interviewers also check that you would not pipe a
random script from the internet into a root shell.

## Picture
![diagram](diagram.d2)

Dependencies: you ask for one package, apt brings what it needs:

![deps](diagram-deps.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Installing software is like **furnishing a flat from
a big furniture warehouse**. The warehouse prints a **catalogue** of every box
it has. Each box is **flat-pack furniture**: the parts, a building guide, and a
note like "needs the screw kit and the hinge kit". You do not drive to the
warehouse yourself. You tell your **shopping assistant** what you want. The
assistant reads the catalogue, buys the box plus every kit it needs, and hands
each box to the **fitter**, who builds one box at a time and writes it in the
**flat's inventory book**.

- package (`.deb`) = one flat-pack box (program, default settings, install steps, list of needs)
- dependency = "this box needs the screw kit" (another package that must be there first)
- repository = the warehouse (a server full of packages)
- package index = the catalogue (list of boxes and versions, signed by the warehouse)
- `apt update` = get the newest catalogue (buys nothing)
- `apt upgrade` = swap your furniture for newer models from the catalogue
- apt = the shopping assistant (reads the catalogue, works out the kits, fetches, calls the fitter)
- dpkg = the fitter (builds ONE box you hand over; never shops, never fetches missing kits)
- dpkg database = the inventory book (`/var/lib/dpkg`: what is built, which parts came from which box)
- Candidate = the model the assistant would buy today, from the current catalogue
- config files in `/etc` = your own adjustments to the furniture (shelf heights)
- remove = take the furniture away but keep the note of your shelf heights
- purge = take it away AND throw the note away
- autoremove = take back kits that no furniture needs any more
- hold = a "do not replace" sticker on one piece
- signature = the warehouse's seal on the catalogue; `curl | sudo bash` = a stranger at the door with an unsealed box

The commands, and what they really change:

```
command                     plain meaning                          what changes
apt update                  fetch the new catalogue                index only; no program changes
apt upgrade                 newer versions of what you have        programs change; never removes any
apt install jq              buy and build jq plus its kits         jq + dependencies installed
apt install ./tool.deb      build a box you already have           file installed, missing kits fetched
apt remove nano             take it away, keep settings            program gone, /etc files stay (rc)
apt purge nano              take it away with settings             program and /etc files gone
apt autoremove              return kits nobody needs               auto-installed leftovers removed
apt-mark hold jq            "do not replace" sticker               upgrade skips jq (state hi)
dpkg -i tool.deb            fitter only, no shopping               fails if a kit is missing (iU)

dpkg -l states:  ii = installed   rc = removed, config left   hi = held + installed
                 iU = unpacked but not configured (a dependency was missing)
```

🎬 **What the system does, step by step.** A fresh Ubuntu 24.04 container, as
in the lab: setup installed nano and then only *removed* it, and downloaded
`tree_2.1.1-2ubuntu3.24.04.2_amd64.deb` into `/lab/debs`.

```
command (you, as root)                 state after it
-------------------------------------  -----------------------------------------------------
apt install jq   (before any update)   "E: Unable to locate package jq": the catalogue is empty
apt update                             catalogue fetched into /var/lib/apt/lists; nothing installed
apt-cache policy jq                    Installed: (none)   Candidate: 1.7.1-3ubuntu0.24.04.3
apt install -y jq                      assistant works out the kits, one round per new name:
  round 1: jq needs libc6, libjq1        libc6 is there; libjq1 is missing -> add it
  round 2: libjq1 needs libc6, libonig5  libonig5 is missing -> add it
  round 3: libonig5 needs libc6          nothing new to add -> stop
  fitter builds in order                 libonig5, then libjq1, then jq ("3 newly installed")
echo '{"ok": true}' | jq .ok           prints: true
dpkg -l jq                             ii  jq  1.7.1-3ubuntu0.24.04.3
dpkg -S /usr/sbin/useradd              passwd: /usr/sbin/useradd   (the box it came from)
dpkg -L jq                             /usr/bin/jq, /usr/share/man/man1/jq.1.gz, docs ...
apt-mark hold jq                       "jq set on hold."   dpkg -l shows hi
apt install -y ./debs/tree_*.deb       "Setting up tree (2.1.1-2ubuntu3.24.04.2)"
dpkg -l | grep '^rc'                   rc  nano  7.2-2ubuntu0.2   (left by setup; /etc/nanorc still there)
apt purge -y nano                      "Purging configuration files for nano"; /etc/nanorc gone
dpkg -l | grep -c '^rc'                0
```

What if you only `apt remove nano` and reinstall it later to get a clean start?
Your old `/etc/nanorc` is still there and comes straight back; only
`apt purge` gives you the package's default settings again.

## Learn

### 1. Package, dependency, repository

A **package** is an archive (on Ubuntu a `.deb` file) with a program, its
default config, install scripts, and a list of other packages it needs, its
**dependencies**. A **repository** is a server full of packages plus a signed
index of them. Ubuntu 24.04 lists its repositories in
`/etc/apt/sources.list.d/ubuntu.sources`:

```
Types: deb
URIs: http://archive.ubuntu.com/ubuntu/
Suites: noble noble-updates noble-backports
Components: main universe restricted multiverse
Signed-By: /usr/share/keyrings/ubuntu-archive-keyring.gpg
```

Read it line by line:
1. `URIs` is the server address.
2. `Suites` are the shelves: `noble` (the release, 24.04), `noble-updates`
   (bug fixes), `noble-backports` (newer features). A second block adds
   `noble-security`.
3. `Components` are sections: `main` (supported by Canonical), `universe`
   (community), `restricted` and `multiverse` (non-free).
4. `Signed-By` is the key used to check the index has not been tampered with.

### 2. Two layers: dpkg and apt

- **dpkg** installs, removes and lists single `.deb` files. It does not download
  anything or fix dependencies.
- **apt** is the planner on top: it downloads the index, works out dependencies,
  fetches the `.deb` files and calls dpkg.

You can see the split for yourself. Give dpkg a box whose kits are missing:

```
$ dpkg -i jq_1.7.1-3ubuntu0.24.04.3_amd64.deb
dpkg: error processing package jq (--install):
 dependency problems - leaving unconfigured
$ dpkg -l jq | tail -1
iU  jq   1.7.1-3ubuntu0.24.04.3 ...
$ apt-get install -f -y        # "fix": apt fetches what is missing
Setting up libonig5:amd64 (6.9.9-1build1) ...
Setting up libjq1:amd64 (1.7.1-3ubuntu0.24.04.3) ...
Setting up jq (1.7.1-3ubuntu0.24.04.3) ...
```

That is why `apt install ./tool.deb` is better than `dpkg -i tool.deb`: the
`./` tells apt "this is a file, not a name", and apt fetches the kits.

### 3. The everyday commands

| Task | Command |
|---|---|
| Refresh the package list (no installs) | `apt update` |
| Install newer versions of what you have | `apt upgrade` |
| Install a package | `apt install jq` |
| Remove the program, keep its config | `apt remove nano` |
| Remove program **and** config | `apt purge nano` |
| Remove dependencies nobody needs now | `apt autoremove` |
| Search / details | `apt search json`, `apt show jq` |
| Installed vs available version | `apt-cache policy jq` |
| Install a downloaded file | `apt install ./tool.deb` |
| What would change? | `apt list --upgradable` |

`apt update` only refreshes the list; run it before installing, or apt may try
to fetch old files that are gone (or, in a fresh container, find nothing at
all). In scripts use `apt-get` (its output does not change between versions)
with `-y` (answer yes), and `DEBIAN_FRONTEND=noninteractive` so no install
script stops to ask a question.

### 4. Reading versions before you change them

**apt-cache policy** shows the *Installed* version and the *Candidate*, the one
apt would install now, and which repository it comes from:

```
$ apt-cache policy jq
jq:
  Installed: (none)
  Candidate: 1.7.1-3ubuntu0.24.04.3
  Version table:
     1.7.1-3ubuntu0.24.04.3 500
        500 http://archive.ubuntu.com/ubuntu noble-updates/main amd64 Packages
        500 http://security.ubuntu.com/ubuntu noble-security/main amd64 Packages
     1.7.1-3build1 500
        500 http://archive.ubuntu.com/ubuntu noble/main amd64 Packages
```

Two versions exist: the one shipped with 24.04 (`1.7.1-3build1`) and a newer
fix from updates/security. Both have priority **500**, so the highest version
wins and becomes the Candidate. To install an exact older version, name the
matching library version too:

```
$ apt install jq=1.7.1-3build1
 jq : Depends: libjq1 (= 1.7.1-3build1) but 1.7.1-3ubuntu0.24.04.3 is to be installed
$ apt install jq=1.7.1-3build1 libjq1=1.7.1-3build1     # works
```

### 5. "What is on this box?" with dpkg

| Question | Command |
|---|---|
| Is it installed, which version? | `dpkg -l jq` (`ii` = installed, `rc` = removed, config left) |
| Which files did it install? | `dpkg -L jq` |
| Which package owns this file? | `dpkg -S /usr/bin/jq` |
| Everything about one package | `dpkg -s jq` |
| What is inside a `.deb` file? | `dpkg -c tool.deb`, `dpkg -I tool.deb` |

Real answers:

```
$ dpkg -S /usr/sbin/useradd
passwd: /usr/sbin/useradd
$ dpkg -S /etc/hosts
dpkg-query: no path found matching pattern /etc/hosts
```

The second one is a surprise: some files are created at install or boot time,
not shipped in any package, so no package owns them.

### 6. Config files, remove and purge

**Config files** live in `/etc`. `remove` keeps them on purpose, so a reinstall
gets your settings back. `purge` deletes them. Step by step with nano:

1. `apt install nano`: `dpkg -l nano` shows `ii`, `/etc/nanorc` exists.
2. `apt remove nano`: the program is gone, `dpkg -l` shows `rc`, and
   `/etc/nanorc` is still there (11424 bytes).
3. `apt purge nano`: "Purging configuration files for nano", `/etc/nanorc` is gone
   and `dpkg -l nano` says "no packages found matching nano".

### 7. autoremove: manual and automatic

apt remembers *why* each package is there. You asked for jq, so jq is
**manual**. libjq1 and libonig5 came only as dependencies, so they are
**automatic** (`apt-mark showmanual`, `apt-mark showauto`). Remove jq and apt
says:

```
The following packages were automatically installed and are no longer required:
  libjq1 libonig5
Use 'apt autoremove' to remove them.
```

Read the autoremove list before you say yes. If you once installed a library by
hand and later depend on it, mark it manual with `apt-mark manual NAME`.

### 8. Holding a version

**Holding** a package freezes its version: `apt-mark hold postgresql-16`.
`apt upgrade` then skips it until `apt-mark unhold`. `apt-mark showhold` lists
holds, and `dpkg -l` shows the state as `hi`. Useful for databases and kernels
you upgrade only on purpose.

**unattended-upgrades** is a service that installs security updates
automatically on Ubuntu. Good for most servers; hold or blacklist packages that
must not restart on their own.

### 9. Other formats and trust

**snap** and **flatpak** bundle an app with its libraries; Ubuntu ships some
tools as snaps. On servers you mostly use apt and containers.

apt checks repository signatures. A `.deb` from a website, or
`curl https://... | sudo bash`, skips that: you run unknown code as root, it can
change between your review and your run, and a dropped connection can run half a
script. The safe order:
1. Download to a file.
2. Read it.
3. Compare its checksum (`sha256sum file`) with the one the vendor publishes.
4. Only then run or install it.

## Do it
Open the lab: check a candidate version, install jq, find which package owns a
file, list a package's files, hold a version, install a `.deb` file, and purge
leftover config.

## Check yourself
Take the quiz: update vs upgrade, remove vs purge, dpkg -S vs -L, and holds.

## Interview angle
Expect "update vs upgrade", "how do you pin a version?", and "an upgrade broke
production, what now?". Show that you check versions before changing them
(`apt-cache policy`, `apt list --upgradable`), hold what must not move, and
never pipe the internet into root.
