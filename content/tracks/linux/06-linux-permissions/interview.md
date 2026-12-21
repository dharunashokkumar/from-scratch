### Q: What does chmod 755 mean, and when would you use it?
**Mode:** no-ai

Three digits, one per class: owner 7 = rwx, group 5 = r-x, others 5 = r-x. The
owner can read, change and run it; everyone else can read and run it but not
change it. It is the normal mode for directories and for programs or scripts
that everyone should run, like files in /usr/local/bin. For a private file you
would use 600, for a private directory 700.

**Follow-ups:**
- What would 644 mean on a directory, and why is it a bad idea? (No x, so nobody can enter it, even with r.)
- How is 4755 different? (setuid: the program runs as the file's owner.)

### Q: A web app returns 403 or "permission denied" on a file. How do you debug it?
**Mode:** no-ai

1. Find who is asking: the process user, e.g. `ps -o user= -C nginx` or the
   `User=` in the systemd unit. Testing as root proves nothing, because root
   skips the checks.
2. Walk the whole path: `namei -l /srv/site/index.html` shows owner and mode of
   every directory. Each parent needs `x` for that user.
3. Check the file: owner, group and mode, and whether the process user is in the
   group (`id www-data`).
4. Reproduce as that user: `sudo -u www-data cat /srv/site/index.html`.
5. Fix the smallest thing: add the user to a group, `chmod g+r`, or fix ownership
   after a deploy that ran as root. Never `chmod -R 777`.
6. If modes look right but it still fails, check SELinux/AppArmor (`dmesg`,
   `ausearch`, `aa-status`), ACLs (`getfacl`), and mount options like `noexec`.

**Follow-ups:**
- The file is 644 and still denied. What else could it be? (A parent dir without x, AppArmor, an ACL, a root-owned symlink target.)
- How would you stop deploys from leaving files owned by root? (Run the deploy as the app user, set ownership in the deploy step, use a setgid shared folder.)

### Q: What is a umask and what umask would you set for a service that writes private data?
**Mode:** no-ai

The umask is a mask of bits removed from the default mode of new files (666)
and directories (777). The default 022 gives 644 files and 755 directories.
For a service writing private data, 077 makes files 600 and directories 700,
so only the service user can read them. In systemd you set it with
`UMask=0077` in the unit.

**Follow-ups:**
- Does umask change existing files? (No, only new ones.)
- Why do new files never get x by default? (The starting mode for files is 666, not 777.)

### Q: Explain setuid, setgid and the sticky bit with one real example each.
**Mode:** no-ai

- setuid on a program: it runs as the file's owner. `/usr/bin/passwd` is owned
  by root with setuid so a normal user can update `/etc/shadow`. It is a security
  risk, so audit them with `find / -perm -4000 -type f`.
- setgid on a directory: new files inherit the directory's group. Good for a
  team folder like `/srv/shared` with group `devs`.
- sticky bit on a directory: only a file's owner can delete or rename it. `/tmp`
  is `1777` so users cannot delete each other's files.

**Follow-ups:**
- Why is setuid ignored on shell scripts? (Race conditions and environment tricks made it unsafe, so Linux ignores it for interpreted scripts.)
- How do you find unexpected setuid binaries after an incident?

### Q: An AI assistant suggested this fix for "Permission denied" on an uploads folder: `sudo chmod -R 777 /var/www`. Review it.
**Mode:** ai-pair

It "works" but it is the wrong fix:
- It makes every file under /var/www writable by every user and process on the
  box, so any compromised service can change the site's code.
- `-R` hits everything, including config files that may hold secrets.
- It hides the real cause, usually wrong ownership after a deploy or a missing
  group.

Better: find the process user (say `www-data`), then give only the uploads
folder to it: `chown -R www-data:www-data /var/www/app/uploads` and
`chmod 750` (dirs) / `640` (files). Keep code owned by a deploy user and
read-only for the web server. Check with `sudo -u www-data touch
/var/www/app/uploads/test`.

When you work with an AI in an interview, say what you checked in its answer:
"it fixed the symptom but widened access; here is the least-privilege version,
and here is how I verified it."

**Follow-ups:**
- How would you undo the damage if someone already ran it? (Restore modes from a package manager or backup, or reset with find + chmod by type, then audit for changed files.)
- How do ACLs (setfacl) help when two services need the same folder?
