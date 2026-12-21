### Q: A user gets "Permission denied (publickey)" when logging in with their key. How do you debug it?
**Mode:** no-ai

Work from both ends:
1. Client: `ssh -v user@host` shows which keys it offered ("Offering public
   key: ...") and the server's answer. Wrong key file, or the agent offers too
   many keys and hits `MaxAuthTries`.
2. Server log (the real reason): `journalctl -u ssh -n 50` or
   `/var/log/auth.log`. Look for "bad ownership or modes", "Invalid user",
   "User not allowed because ... not listed in AllowUsers".
3. On the server: is the public key in `~user/.ssh/authorized_keys` (one line,
   not wrapped)? Modes: `~/.ssh` 700, `authorized_keys` 600, owned by the
   user, home not group-writable.
4. Config: `sshd -T | grep -Ei 'pubkey|authorizedkeysfile|allowusers'`.
5. Fix the smallest thing, test with a new connection.

**Follow-ups:**
- The server is Ubuntu 24.04 and the client is a very old tool that signs RSA keys only with SHA-1 (ssh-rsa). Why does it fail? (OpenSSH 8.8+ refuses ssh-rsa SHA-1 signatures; update the client so it uses rsa-sha2-256/512, or switch to ed25519.)
- How do you check whether the home directory is the problem? (`namei -l ~user/.ssh/authorized_keys`.)

### Q: How do you disable password authentication on a fleet without locking anyone out?
**Mode:** no-ai

1. Make sure every admin has a working key (and that break-glass access
   exists: a console, or a separate admin user).
2. Drop-in `/etc/ssh/sshd_config.d/00-hardening.conf` (low number so it wins):
   `PasswordAuthentication no`, `KbdInteractiveAuthentication no`,
   `PermitRootLogin no`.
3. `sshd -t`, then `sshd -T | grep -i passwordauthentication` to see the
   effective value: a cloud-init drop-in can still say yes.
4. Reload (`systemctl reload ssh`); existing sessions stay.
5. From a second terminal, log in fresh with a key, and try a password login
   to confirm it is refused.
6. Roll out with config management to a canary first, then the rest.

**Follow-ups:**
- Why reload instead of restart? (Both keep sessions on Ubuntu, but reload never stops the listener; and always run sshd -t first.)
- What is ssh.socket on Ubuntu 24.04? (Socket activation: systemd listens on port 22 and starts sshd on demand. After changing Port, run systemctl daemon-reload and restart ssh.socket.)

### Q: Explain local port forwarding and a jump host with a real use case.
**Mode:** no-ai

Local forwarding: `ssh -L 5433:localhost:5432 db1` opens port 5433 on your
laptop; anything sent there goes through the SSH connection and db1 connects
to its own `localhost:5432`. Use it to reach a Postgres that only listens on
localhost, without opening a firewall port. Then `psql -h localhost -p 5433`.

Jump host: private servers have no public IP; you reach them through a
bastion. `ssh -J bastion app1`, or in `~/.ssh/config`:
```
Host app1
    HostName 10.0.1.15
    ProxyJump bastion
```
The connection to app1 is end-to-end encrypted through the bastion, and your
private key never goes to the bastion (unlike agent forwarding).

**Follow-ups:**
- What is -R? (Remote forwarding: a port on the server forwards back to your side.)
- Why is `ForwardAgent yes` risky on a shared bastion? (root there can use your agent to log in as you while you are connected.)

### Q: What is the difference between the host key and your user key?
**Mode:** no-ai

The host key belongs to the server (`/etc/ssh/ssh_host_*_key`) and proves the
server's identity to you; your client remembers it in `~/.ssh/known_hosts`.
Your user key (`~/.ssh/id_ed25519`) proves your identity to the server, which
checks it against `authorized_keys`. Host key check happens first, during the
key exchange; user authentication comes after the channel is encrypted. A
changed host key warning means the server's identity changed: rebuilt
machine or a man in the middle.

**Follow-ups:**
- How do you avoid host key prompts for 500 new VMs safely? (Publish host keys via SSH certificates (@cert-authority in known_hosts) or collect them at provisioning; do not set StrictHostKeyChecking=no.)
- What is `StrictHostKeyChecking=accept-new`? (Trust unknown hosts the first time, but still refuse changed keys.)

### Q: An AI assistant gave you this to "fix" a CI job that fails to SSH into a server. Review it.
**Mode:** ai-pair

```
chmod -R 777 ~/.ssh
echo "StrictModes no" >> /etc/ssh/sshd_config
ssh -o StrictHostKeyChecking=no deploy@prod "./deploy.sh"
```

Problems:
- `chmod 777 ~/.ssh` makes the private key readable by everyone, and the
  client then refuses to use it ("UNPROTECTED PRIVATE KEY FILE"); on the
  server side it is the very thing StrictModes rejects.
- `StrictModes no` turns off a safety check for every user instead of fixing
  one folder. Appending to the end of sshd_config can also be overridden by
  an earlier value (first one wins), and nothing reloads sshd.
- `StrictHostKeyChecking=no` accepts any host key, so the CI job would push
  code to whoever answers as "prod".

Better: `chmod 700 ~/.ssh; chmod 600 ~/.ssh/id_ed25519` in CI; on the server
fix `~deploy/.ssh` to 700 and `authorized_keys` to 600; pin the host key by
adding the known `prod` line to `known_hosts` from a CI secret (or use
`accept-new` only on first contact). Verify with `ssh -v` from CI and read
the server log.

**Follow-ups:**
- How would you limit what the CI key can do? (A dedicated user, and in authorized_keys `restrict,command="/srv/deploy.sh"` on that key.)
- How do you rotate the CI key? (Add the new public key, switch CI, then remove the old line.)
