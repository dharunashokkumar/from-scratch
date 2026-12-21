### Q: Explain absolute and relative paths, and when you would use each.
**Mode:** no-ai

An absolute path starts at `/` and points to the same file no matter where you
are: `/var/log/nginx/error.log`. A relative path starts from the current
working directory: `nginx/error.log` only works if you are in `/var/log`. `.`
is the current directory, `..` its parent, `~` your home. In interactive work
relative paths save typing; in scripts, cron jobs, systemd units and configs
use absolute paths, because the working directory is often not what you
expect.

**Follow-ups:**
- How does a script find its own folder? (`dir=$(dirname "$(realpath "$0")")`, then build paths from it.)
- What does `cd -` do? (Goes back to the previous directory, from `$OLDPWD`.)

### Q: You land on an unfamiliar Linux server. Where do you look for config, logs, and the app itself?
**Mode:** no-ai

- Config: `/etc` (`/etc/nginx`, `/etc/systemd/system`, `/etc/<app>`).
- Logs: `/var/log`, plus `journalctl -u <service>` on systemd machines.
- Programs: `/usr/bin`, `/usr/local/bin` (locally built), `/opt/<vendor>`
  (bundled apps).
- App data: `/var/lib/<app>` (databases, state), `/srv` (sites).
- Home folders: `/home/<user>`, `/root`.

To find a specific service's files fast: `systemctl cat <svc>` shows its
command line and config paths, and `ls -l /proc/<pid>/cwd` shows where it runs.

**Follow-ups:**
- What is the difference between /usr/bin and /usr/local/bin? (Package-managed vs installed by hand; /usr/local is never touched by apt.)
- Why might /tmp be empty after a reboot? (It is often tmpfs or cleaned at boot by systemd-tmpfiles.)

### Q: What is /proc and why does it take no disk space?
**Mode:** no-ai

`/proc` is a virtual filesystem (procfs) created by the kernel. Its files are
generated when you read them: `/proc/cpuinfo`, `/proc/meminfo`, and one folder
per process (`/proc/<pid>/cmdline`, `/proc/<pid>/status`, `/proc/<pid>/fd`).
Tools like `ps`, `top` and `free` just read these files. Some files under
`/proc/sys` can be written to change kernel settings at runtime (that is what
`sysctl` does).

**Follow-ups:**
- How would you see which files a process has open without lsof? (`ls -l /proc/<pid>/fd`.)
- What is /sys? (Another virtual filesystem, for devices and drivers.)

### Q: A deploy script runs `cd $APP_DIR && rm -rf ./build/*`. Is it safe?
**Mode:** no-ai

No. If `APP_DIR` is empty or unset, `cd` with no argument goes to the home
directory and the script deletes `~/build/*` instead, or worse with other
paths. If `cd` fails, `&&` saves you here, but many scripts use `;` or a new
line. Fixes: quote and guard the variable, `cd "${APP_DIR:?APP_DIR not set}"`,
use `set -euo pipefail`, and prefer absolute paths:
`rm -rf -- "${APP_DIR:?}/build/"*`.

**Follow-ups:**
- What does `${VAR:?msg}` do? (Exits with an error if VAR is unset or empty.)
- What does `--` do in `rm -rf -- "$x"`? (Ends options, so a name starting with `-` is not read as a flag.)

### Q: An AI assistant says "relative paths in a systemd unit are resolved from the unit file's folder, so `ExecStart=bin/server` works if bin/ sits next to the unit." Review it.
**Mode:** ai-pair

Wrong on two counts. systemd requires `ExecStart=` to be an absolute path (or
a bare name it looks up in its own fixed search path, not the unit's folder),
and the process's working directory is `/` unless you set
`WorkingDirectory=`. So a relative path is not resolved against the unit
file's folder. Verify instead of trusting it: `systemd-analyze verify
myapp.service` reports bad paths, and `systemctl show -p WorkingDirectory
myapp` shows the real directory. The fix:
```
WorkingDirectory=/opt/myapp
ExecStart=/opt/myapp/bin/server
```
Say how you checked: docs (`man systemd.service`, section on command lines)
plus a dry run with `systemd-analyze verify`.

**Follow-ups:**
- The app opens `config.yaml` relatively. What breaks, and how do you fix it? (It looks in `/`; set WorkingDirectory or pass an absolute config path.)
- How do you see a running process's current directory? (`readlink /proc/<pid>/cwd`.)
