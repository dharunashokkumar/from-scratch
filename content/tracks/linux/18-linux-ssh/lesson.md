---
id: linux-ssh
title: SSH and keys
track: linux
level: 2
minutes: 30
prerequisites: [linux-users-groups, linux-networking-cmds]
skills: [ssh-keys, authorized-keys, ssh-config, sshd-hardening, ssh-tunnels]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
SSH is how you get onto almost every Linux server, how CI deploys, and how Git
talks to GitHub. Knowing how keys work lets you fix "Permission denied
(publickey)" in a minute, and knowing how to harden `sshd` without locking
yourself out is a basic expectation for any ops role.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A server is a private club. At the club's door
(door number 22) stands a **doorman**. Every member account (deploy, alice...)
has its own **guest book page**. You never show a password at the door. Instead
you own a **personal rubber stamp** that never leaves your pocket. You gave the
club a **print of your stamp**, and it is glued into the guest book page of the
account you want to use. At the door the doorman hands you a note that is unique
to this visit. You stamp it, and he compares the stamp with the prints in the
book. If they match, you are in.

- ssh = you, walking up to the door (the client program)
- sshd = the doorman (the server daemon, listening on TCP port 22)
- private key (`~/.ssh/id_ed25519`) = your rubber stamp: only you hold it, it never leaves your pocket
- public key (`id_ed25519.pub`) = a print of your stamp: harmless, give copies to anyone
- `authorized_keys` = the guest book page of one account: the list of stamp prints allowed in
- signature = your stamp on the doorman's note for this visit (proves you hold the stamp)
- passphrase = a tiny lock on the stamp itself, in case your pocket is stolen
- ssh-agent = a pocket that holds the unlocked stamp so you open its lock only once
- host key = the club's own badge, worn by the doorman (proves this is the real club)
- `known_hosts` = your notebook of club badges you have already seen
- StrictModes = the doorman ignores a guest book page that anyone could have scribbled in
- `sshd_config` and drop-ins = the doorman's rule sheets; for each rule the first sheet he reads wins
- reload (SIGHUP) = you hand the doorman new rule sheets; people already inside stay inside
- `~/.ssh/config` = your own address book of nicknames ("box" = which club, which account, which stamp)
- `ssh -L` = a private corridor from your house to a back room of the club
- `ssh -J` = walking through the lobby of a first club (the bastion) to reach the second one

The doorman's most important rules, and the client flags you will use most:

```
rule / flag                      plain meaning                          consequence
-------------------------------  -------------------------------------  ----------------------------------------
PubkeyAuthentication yes         stamps (keys) are accepted             the normal, safe way in (default)
PasswordAuthentication no        passwords are no longer accepted       guessing bots get nothing; keys only
PermitRootLogin no               account "root" may not come in at all  log in as a user, then use sudo
PermitRootLogin prohibit-password  root only with a stamp               Ubuntu default (sshd -T shows without-password)
StrictModes yes                  check the guest book is not open       777 on ~/.ssh -> keys silently ignored
ssh -i FILE                      use this stamp                         try one key on purpose
ssh -p 2222                      knock on door 2222, not 22             for servers on another port
ssh -v                           talk out loud while knocking           shows which keys were offered
ssh -G NAME                      read my address book entry             prints the final settings, connects nowhere
ssh -L 5433:localhost:5432 box   corridor: my 5433 -> club's 5432       reach a database that listens only inside
ssh -J bastion box               go through the bastion lobby first     reach servers with no public door
```

🎬 **What the system does, step by step.** This is the lab. You are root on
the client side. The account on the server is `deploy`. Its `.ssh` folder was
"fixed" with `chmod 777`, and an old drop-in `10-migration.conf` still says
`PasswordAuthentication yes`. sshd runs as PID 490.

```
command (who runs it)                          state after it
---------------------------------------------  ----------------------------------------------------------
ssh-keygen -t ed25519 -f ~/.ssh/id_ed25519     id_ed25519      -rw------- 399 bytes (private stamp)
   -N '' -C root@lab   (root)                  id_ed25519.pub  -rw-r--r--  90 bytes "ssh-ed25519 AAAAC3... root@lab"
cat id_ed25519.pub >> ~deploy/.ssh/            authorized_keys: 1 line, the print of root's stamp
   authorized_keys; chown deploy:deploy
ssh deploy@127.0.0.1          (root)           client: badge unknown -> "Permanently added '127.0.0.1' (ED25519)"
                                               server: .ssh is drwxrwxrwx -> guest book ignored
                                               sshd.log: "Authentication refused: bad ownership or modes
                                                          for directory /home/deploy/.ssh"
                                               client:   "deploy@127.0.0.1: Permission denied (publickey,password)."
chmod 700 .ssh; chmod 600 authorized_keys      drwx------ deploy .ssh   -rw------- deploy authorized_keys
ssh deploy@127.0.0.1          (root)           1 client offers key   2 "Server accepts key"   3 client signs
                                               4 server checks with the .pub line -> match
                                               sshd.log: "Accepted publickey for deploy from 127.0.0.1 ... ED25519"
add "Host box" to ~/.ssh/config; chmod 600     ssh -G box -> hostname 127.0.0.1, user deploy, port 22
write 50-hardening.conf                        PasswordAuthentication no, PermitRootLogin no
sshd -t                                        no output, exit 0 (rule sheets are valid)
sshd -T | grep -E 'password|rootlogin'         permitrootlogin no
                                               passwordauthentication yes   <- 10-migration.conf read first, it wins
comment out the line in 10-migration.conf      sshd -T -> passwordauthentication no
ssh -o PubkeyAuthentication=no deploy@...      still "(publickey,password)": the running doorman has old sheets
kill -HUP $(cat /run/sshd.pid)                 sshd still PID 490, new rules loaded, open sessions untouched
ssh -o PubkeyAuthentication=no deploy@...      "deploy@127.0.0.1: Permission denied (publickey)."  password gone
ssh box true                                   exit 0: key login still works, hardening is done
```

What if you set `PasswordAuthentication no`, reload, and close your only
session before testing a fresh key login? If the key login was broken, nobody
can get in any more, and you need the cloud provider's console to repair it.

## Learn

### 1. What SSH is

**SSH** (Secure Shell) gives you an encrypted shell on another machine.
"Encrypted" means anyone watching the network sees only scrambled bytes. The
client program is `ssh`. The server is the **daemon** (a background service)
`sshd`, usually listening on TCP port 22. On Ubuntu its systemd unit is called
`ssh`. Check the client version with `ssh -V`:

```
OpenSSH_9.6p1 Ubuntu-3ubuntu13.20, OpenSSL 3.0.13 30 Jan 2024
```

### 2. Key pairs: two linked files

A key pair is two files made together. The **private key** stays on your
machine and proves who you are. The **public key** can be shown to anyone.
Something signed with the private key can be checked with the public key, but
the public key cannot be used to make the private one.

```
$ ssh-keygen -t ed25519 -f ~/.ssh/id_ed25519 -N '' -C root@lab
Generating public/private ed25519 key pair.
Your identification has been saved in /root/.ssh/id_ed25519
Your public key has been saved in /root/.ssh/id_ed25519.pub
The key fingerprint is:
SHA256:L6Dg/0h/patmj6MnMOZJrMt3gttidxGYSqCsntADIlo root@lab
```

Step by step:
1. `-t ed25519` picks the key type. Ed25519 is short, fast and modern. Use
   `rsa -b 4096` only for very old servers.
2. `-f` sets the file name. The public key gets the same name plus `.pub`.
3. `-N ''` sets the **passphrase** (a password that locks the private key file).
   Empty is fine for a lab or a robot. For your laptop, set one.
4. `-C` is a comment, usually who and where. It ends up at the end of the `.pub` line.
5. The **fingerprint** (`SHA256:...`) is a short summary of the key. Compare
   fingerprints instead of long keys: `ssh-keygen -l -f ~/.ssh/id_ed25519.pub`.

The public key is a single line: type, key data, comment.
`ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIBtODBI4... root@lab`

### 3. Putting your key on the server

The server keeps allowed public keys in `~/.ssh/authorized_keys` of the user
you log in as, one key per line.

1. Easy way: `ssh-copy-id deploy@server`. It logs in once with a password and
   appends your `.pub` line for you.
2. By hand (when there is no password, as in the lab): append the `.pub` line
   to `/home/deploy/.ssh/authorized_keys` and `chown deploy:deploy` it.
3. Never copy the **private** key anywhere. If a file starts with
   `-----BEGIN OPENSSH PRIVATE KEY-----`, it does not belong on a server.

### 4. What happens during a key login

Run `ssh -v box true` to watch it. The interesting lines:

```
debug1: Authentications that can continue: publickey,password
debug1: Offering public key: /root/.ssh/id_ed25519 ED25519 SHA256:s1gF... explicit
debug1: Server accepts key: /root/.ssh/id_ed25519 ED25519 SHA256:s1gF... explicit
Authenticated to 127.0.0.1 ([127.0.0.1]:22) using "publickey".
```

1. The client and server set up encryption, and the server proves its identity
   with its **host key** (section 5).
2. The server lists the login methods it allows (`publickey,password`).
3. The client offers a public key. The server looks for that exact line in
   `authorized_keys` and answers "accepts key".
4. The client signs data that is unique to this connection with the private key.
5. The server checks the signature with the public key. Match: you are in.
   No password and no private key ever crosses the network.

### 5. Host keys and known_hosts

Keys work in both directions. The server has its own **host key** in
`/etc/ssh/ssh_host_*_key`. The first time you connect, `ssh` asks you to trust
it and saves it in `~/.ssh/known_hosts` (on Ubuntu the host names in that file
are hashed, so the lines look like `|1|a7u9x1...`). If the key changes later you
get a loud warning:

```
@    WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!     @
IT IS POSSIBLE THAT SOMEONE IS DOING SOMETHING NASTY!
```

It could be a rebuilt server, or someone in the middle of your connection.
Check with the server's owner first. Only then remove the old line with
`ssh-keygen -R host`, which keeps a copy in `known_hosts.old`.

### 6. Permissions: StrictModes

With `StrictModes yes` (the default) sshd ignores your keys if other users could
change them:

| Path | Mode |
|---|---|
| `~/.ssh` | 700 |
| private key | 600 |
| `authorized_keys` | 600 (644 also accepted) |
| home folder | not group- or world-writable |

Two surprises:
- The client only ever says `Permission denied (publickey)`. The **reason** is
  in the server's log: `Authentication refused: bad ownership or modes for
  directory /home/deploy/.ssh`. On a systemd server read it with
  `journalctl -u ssh`.
- The **owner** matters as much as the mode. sshd reads `authorized_keys` as
  the user who logs in. A 600 file owned by root (a classic result of editing
  it with `sudo`) cannot be opened by deploy, and the log says
  `Could not open user 'deploy' authorized keys ...: Permission denied`.

### 7. ~/.ssh/config saves typing

```
Host box
    HostName 10.0.0.5
    User deploy
    IdentityFile ~/.ssh/id_ed25519
```

Now `ssh box` is enough. `ssh -G box` prints the final settings without
connecting (`hostname 10.0.0.5`, `user deploy`, `port 22`). The client also
refuses a config file that other users can write, so `chmod 600 ~/.ssh/config`.

### 8. Hardening sshd without locking yourself out

Put your changes in a drop-in file such as
`/etc/ssh/sshd_config.d/50-hardening.conf`:

```
PasswordAuthentication no
PermitRootLogin no
```

For each setting, **the first value sshd reads wins**. Ubuntu's
`/etc/ssh/sshd_config` has `Include /etc/ssh/sshd_config.d/*.conf` on line 12,
so the drop-ins are read in name order before the rest of the main file. An
older `10-*.conf` quietly beats your `50-*.conf`. In the lab:

```
$ sshd -T | grep -E '^(passwordauthentication|permitrootlogin) '
permitrootlogin no
passwordauthentication yes        <- 10-migration.conf was read first
```

The safe sequence:
1. Make sure a key login works and keep that session open.
2. `sshd -t` tests the syntax. Silence means OK. A typo prints
   `Bad configuration option: PasswordAuthentcation` and exits 255.
3. `sshd -T` shows the values sshd will really use.
4. Reload: `systemctl reload ssh`, or `kill -HUP $(cat /run/sshd.pid)`. The PID
   stays the same, and existing sessions survive.
5. Open a **new** terminal and log in again. Only then close the old session.

Until you reload, the running sshd keeps the old rules. That is why the lab
still offers `publickey,password` after you fixed the files.

### 9. Moving files and ports

- `scp file box:/tmp/` and `rsync -av dir/ box:/srv/dir/` copy over SSH.
- `ssh -L 5433:localhost:5432 box` forwards your local port 5433 to port 5432
  on the server: reach a database that only listens on the server's localhost.
  Add `-N` (run no command) and `-f` (go to the background) for a tunnel only.
- `ssh -J bastion box` jumps through a bastion host (a guarded entry server).
- `ssh-agent` holds unlocked keys in memory; `ssh-add` loads one, so you type
  the passphrase once.

### 10. Recipe for "Permission denied (publickey)"

1. Client side: `ssh -v` shows which keys were offered. No "Offering" line for
   your key? Wrong file, wrong user, or a typo in `~/.ssh/config` (`ssh -G`).
2. Server side: read the log (`journalctl -u ssh` or `/var/log/auth.log`).
3. Check modes and owners: `stat -c '%A %a %U %n' ~ ~/.ssh ~/.ssh/authorized_keys`.
4. Check the key really is in `authorized_keys`, on one line, not broken.
5. Check the effective rules: `sshd -T | grep -E 'pubkey|authorizedkeys'`.

## Do it
Open the lab: make a key, authorize it for user `deploy`, fix a permissions
problem sshd refuses to accept, add a `Host` alias, then harden sshd and
reload it without losing key access.

## Check yourself
Take the quiz: which key goes where, permission modes, and which sshd value
wins.

## Interview angle
Expect "user gets Permission denied (publickey), debug it" and "how do you
disable password logins safely". Good answers read the server log, check modes
and ownership, test with `sshd -t`, and keep a session open while reloading.
