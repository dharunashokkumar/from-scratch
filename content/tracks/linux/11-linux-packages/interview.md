### Q: What is the difference between apt update, apt upgrade and apt full-upgrade?
**Mode:** no-ai

- `apt update`: downloads the package lists from the repositories. Changes no
  installed software.
- `apt upgrade`: installs newer versions of installed packages, but never removes
  a package. If an upgrade needs a removal, that package is held back.
- `apt full-upgrade` (`dist-upgrade` in apt-get): also removes or adds packages
  when dependencies changed. More powerful, more risk.

On a production server: `apt update`, then `apt list --upgradable` to see what
would change, upgrade in a maintenance window or a canary box first, and check
`/var/run/reboot-required` afterwards for kernel or libc updates.

**Follow-ups:**
- Why might a service still use an old library after an upgrade? (Running processes keep the old file mapped until restarted; `needrestart` finds them.)
- What does "N packages kept back" mean? (Upgrades that need new or removed packages; `upgrade` skips them, `full-upgrade` applies them.)

### Q: An apt upgrade last night broke production. How do you respond?
**Mode:** no-ai

1. Scope: which hosts, which service, since when. Correlate with
   `/var/log/apt/history.log` (what changed, when) and `/var/log/dpkg.log`.
2. Mitigate: if one package is the cause, downgrade to the previous version:
   `apt-cache policy pkg` (or the history log) for the old version, then
   `apt install pkg=1.2.3-1ubuntu1`, then `apt-mark hold pkg`. If the old
   `.deb` is in `/var/cache/apt/archives/` you can use that. Or roll back the
   VM snapshot or redeploy the previous image.
3. Verify the service works again.
4. Root cause: read the changelog (`apt changelog pkg`), reproduce on staging.
5. Prevent: stage upgrades (canary hosts first), pin or hold critical packages,
   use an internal mirror or snapshot repo so every host gets the same versions.

**Follow-ups:**
- The old version is no longer in the repository. Now what? (`/var/cache/apt/archives`, snapshot.ubuntu.com, your own mirror or image.)
- Would you disable unattended-upgrades? (No for security updates; instead blacklist risky packages and control restarts.)

### Q: How do you find out which package a file belongs to, and what a package put on disk?
**Mode:** no-ai

- File to package: `dpkg -S /usr/sbin/useradd` prints `passwd: /usr/sbin/useradd`.
  For a file that is not installed yet, `apt-file search` (needs the apt-file
  package and its own update).
- Package to files: `dpkg -L jq`.
- Status and version: `dpkg -l jq` or `dpkg-query -W -f='${Version}\n' jq`.
- Changed files: `dpkg --verify jq` (or `debsums`) compares files against the
  checksums in the package, useful after a suspected compromise or a "who edited
  this binary?" question.

If `dpkg -S` finds nothing, the file was not installed by a package: someone
copied it, a script made it, or it came from pip, npm or a tarball.

**Follow-ups:**
- How do you list everything that was installed by hand, not as a dependency? (`apt-mark showmanual`.)
- Where does apt keep the logs of what it did? (`/var/log/apt/history.log`, `/var/log/apt/term.log`, `/var/log/dpkg.log`.)

### Q: How do you make sure all 50 servers run the same version of a package?
**Mode:** no-ai

- Pin the version in config management or the image build:
  `apt-get install -y nginx=1.24.0-2ubuntu7` and `apt-mark hold nginx`, or an
  apt preferences file in `/etc/apt/preferences.d/` with `Pin: version ...`.
- Point all hosts at the same repository state: an internal mirror or a dated
  snapshot, so `apt update` gives the same candidates everywhere.
- Better still, build immutable images (Packer, container images) with fixed
  versions and replace servers instead of upgrading them in place.
- Check it: compare `dpkg-query -W nginx` across hosts with your inventory tool.

**Follow-ups:**
- What does a pin priority above 1000 do? (Lets apt even downgrade to the pinned version.)
- Why do unpinned Dockerfiles with `apt-get install` build different images on different days? (The candidate changes when the repository updates.)

### Q: An AI assistant wrote this install step for our Dockerfile and server bootstrap. Review it.
**Mode:** ai-pair

```
curl -fsSL https://get.example-tool.io/install.sh | sudo bash
apt-get install nodejs
apt-get upgrade -y
```

Problems:
1. `curl | sudo bash` runs code you never read as root. The server can serve a
   different script per request, a cut-off download runs half a script, and no
   signature is checked. Download it, read it, check the published checksum,
   or better use the vendor's signed apt repository.
2. `apt-get install nodejs` has no `apt-get update` before it (in a fresh
   container the index is empty, so it fails), no `-y` (it waits for input and
   the build hangs or fails), and no version pin.
3. `apt-get upgrade -y` in a bootstrap or Dockerfile makes every build
   different and can pull in unplanned changes. Pin base images and versions
   instead.

Fixed version (container):

```
RUN apt-get update \
 && apt-get install -y --no-install-recommends nodejs=18.19.1+dfsg-6ubuntu5 \
 && rm -rf /var/lib/apt/lists/*
```

and for the tool: `curl -fsSLo install.sh URL && sha256sum -c install.sh.sha256 && less install.sh && sudo bash install.sh`.

How I verify the AI's version numbers: `apt-cache policy nodejs` in the same
base image, because an invented or outdated version string fails the build.

**Follow-ups:**
- Why `rm -rf /var/lib/apt/lists/*` in a Dockerfile? (The index is not needed at runtime and makes the image bigger.)
- What does `--no-install-recommends` change? (Installs only hard dependencies, not "recommended" extras, so images stay small.)
