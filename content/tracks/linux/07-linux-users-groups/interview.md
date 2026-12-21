### Q: A developer needs to restart the app service on production but must not get full root. How do you set that up?
**Mode:** no-ai

Least privilege with a sudoers drop-in, not the `sudo` group:

```
# /etc/sudoers.d/dev-restart-app   (mode 0440, no dot in the name)
%appdevs ALL=(root) /usr/bin/systemctl restart app.service
```

1. Put developers in a group (`usermod -aG appdevs priya`) so access is managed
   by group, not by editing sudoers per person.
2. Use the full path and the exact arguments. A rule like
   `/usr/bin/systemctl *` would allow `systemctl edit`, which opens an editor as root.
3. Write it with `visudo -f /etc/sudoers.d/dev-restart-app` (or check a temp file
   with `visudo -cf` and `install -m 0440`).
4. Verify: `sudo -l -U priya`.
5. sudo logs every use (journal or /var/log/auth.log), which gives an audit trail.

**Follow-ups:**
- Why is allowing `sudo vim /etc/app.conf` dangerous? (vim can run `:!bash` as root. Use `sudoedit` instead.)
- How do you remove access when someone leaves? (Remove them from the group, lock the account with `usermod -L`, expire it with `chage -E0`, and revoke SSH keys.)

### Q: After you ran usermod on a user, they lost access to docker and sudo. What happened and how do you fix it?
**Mode:** no-ai

Someone ran `usermod -G newgroup user` without `-a`. `-G` sets the full list of
supplementary groups, so every other group was dropped. Fix:

1. See what is left: `id user`.
2. Find what they had: backups of `/etc/group` (`/etc/group-` is the previous
   copy that shadow-utils keeps), config management, or teammates' accounts.
3. Re-add with append: `usermod -aG docker,sudo user` (or `gpasswd -a user docker`).
4. Tell the user to log in again, because groups are read at login.

Prevention: always `-aG`, and manage groups through config management (Ansible
`user:` with `append: true`).

**Follow-ups:**
- Where else can group membership come from besides /etc/group? (LDAP or SSSD via nsswitch; `getent group` shows the merged view.)
- How do you remove one group from a user without touching the others? (`gpasswd -d user group`.)

### Q: What is the difference between a system user and a normal user, and how would you create one for a new service?
**Mode:** no-ai

A system user has a UID below 1000 (on Ubuntu), usually no home in /home, no
password and a nologin shell. It exists only so a service runs with its own
identity and owns only its own files.

```
useradd -r -s /usr/sbin/nologin -d /var/lib/myapp -M myapp
install -d -o myapp -g myapp -m 750 /var/lib/myapp
```

Then run the service as it (`User=myapp` in its systemd unit). If the service
is hacked, the attacker gets only `myapp`'s files, not root.

**Follow-ups:**
- What does systemd's `DynamicUser=yes` do? (Creates a throwaway UID for the service at start, no account file needed.)
- Why not run everything as www-data? (One compromised app could then read all the others' data.)

### Q: Walk me through /etc/passwd, /etc/shadow and /etc/group. Why is the hash not in /etc/passwd?
**Mode:** no-ai

- `/etc/passwd`: `name:x:UID:GID:comment:home:shell`, readable by everyone,
  because many programs need to map UIDs to names (`ls -l`, `ps`).
- `/etc/shadow`: `name:hash:lastchange:min:max:warn:inactive:expire:`, readable
  only by root (mode 640, group shadow). The hash moved here so normal users
  cannot copy hashes and crack them offline. Ubuntu 24.04 uses yescrypt (`$y$`).
  A `!` in front of the hash means the password is locked.
- `/etc/group`: `name:x:GID:member1,member2`, the supplementary members.
  Primary group membership is the GID in passwd, so a user is often not listed here.

Use `getent passwd name`, not `grep`, because accounts can also come from LDAP.

**Follow-ups:**
- Does `passwd -l` stop SSH key logins? (No, it only locks the password. Also set the shell to nologin, expire the account or remove authorized_keys.)
- What do the shadow fields max and expire control? (Password age and account expiry, see `chage -l user`.)

### Q: An AI assistant wrote this to give the deploy user rights to restart nginx. Review it before we apply it.
**Mode:** ai-pair

```
echo "deploy ALL=(ALL) NOPASSWD: ALL" >> /etc/sudoers
usermod -G sudo deploy
```

Problems:
1. `NOPASSWD: ALL` gives full passwordless root, far more than "restart nginx".
   If the deploy key leaks, the box is gone.
2. Appending to `/etc/sudoers` with echo skips validation. One typo and sudo
   breaks for everyone; on a box with a locked root password that can mean a
   console rescue.
3. `usermod -G sudo` without `-a` wipes deploy's other groups (maybe the group
   that owns the app folder), and it also grants full sudo again.

Fixed version:

```
echo 'deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart nginx' > /tmp/deploy-nginx
visudo -cf /tmp/deploy-nginx
install -m 0440 -o root -g root /tmp/deploy-nginx /etc/sudoers.d/deploy-nginx
sudo -l -U deploy        # shows exactly one command
```

How to say it in the round: "The AI solved a bigger problem than we have. I
narrowed it to one command, validated before it went live, and checked the
result with sudo -l."

**Follow-ups:**
- The pipeline also needs `systemctl reload nginx`. How do you add it safely? (Add a second exact command to the same rule, comma separated, and re-validate.)
- How would you catch this in code review automatically? (Run `visudo -cf` in CI and lint for `ALL` or `NOPASSWD: ALL` in sudoers changes.)
