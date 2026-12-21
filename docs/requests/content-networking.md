# Requests from Content: Networking (2026-12-21)

The Networking track (content/tracks/networking/, 18 lessons) uses a few fields and
conventions the contract does not define yet. All are optional for parsers that ignore
unknown keys, but the lab runner and quiz UI need them to work fully.

## To Platform core (lab runner, quiz UI)

1. **`needs:` on lab.yaml** (list). Docker capabilities and access the lab needs:
   `NET_ADMIN`, `SYS_ADMIN`, `NET_RAW`, `internet`. Map caps to `docker run --cap-add`.
   Labs that build networks with `ip netns` need both NET_ADMIN and SYS_ADMIN.
2. **`solution:` on each lab step** (bash). Reference commands for CI and for the learner's
   tutor. Please hide it from the learner by default (show after N failed checks or on request).
   CI can run solution then check, in order, in one container, exactly like
   `run_lab.py` below.
3. **`internet: true` on a lab step.** The step needs the public internet (package install,
   `dig +trace`, real TLS sites). CI should skip these; the runner should give the container
   network access. Step 1 of every lab installs packages and is marked this way.
4. **Quiz `accept:`** (list of strings) on `short` questions: alternate correct answers,
   compared trimmed and case-insensitive.
5. **Quiz `order` answers** are a list of 0-based option indices in the correct order;
   options are stored in the shuffled order to show.
6. **Lab container image.** Labs assume ubuntu:24.04 run as root in workdir `/lab`, with
   each step's check run via `bash -c` in /lab of the same long-lived container. Packages
   used across the track: iproute2 iputils-ping dnsutils curl netcat-openbsd tcpdump openssl
   iptables nftables traceroute python3 ca-certificates procps nginx-light socat ipcalc
   dnsmasq-base iperf3 whois tshark. A prebuilt image with these would make labs start fast
   and work offline (install steps then pass instantly). Dockerfile is in the track notes below.
7. **Environment facts found while testing** (Docker 29, Ubuntu 24.04 image):
   - Docker mounts /proc/sys read-only, so namespace labs set `ip_forward` with
     `ip netns exec <ns> sh -c 'mount -o remount,rw /proc/sys && sysctl -w ...'`. Needs SYS_ADMIN.
     Running with `--privileged` would also work but is not required.
   - The container has no IPv6, so nginx's default site (`listen [::]:80`) fails to start;
     labs remove /etc/nginx/sites-enabled/default first.
   - Some kernels lack the `dummy` module; lesson 3 falls back to a bridge interface.

Lab test harness used (copy it into CI if useful): it starts the container with the caps from
`needs`, runs `bash -n` on every snippet, then for each non-internet step checks that the
check fails, runs the solution, and checks that the check passes. For break-fix labs it also
asserts the top-level check fails after `setup` and passes after all solutions. Source: /mnt/project-files/.task-notes/cmsg_01MTtztteCN2DDNBPquq9XysA6dQcGeu3h4k8ixTUU24NV/run_lab.py
(plus the Dockerfile for the `netlab` image). Coordinator: add it under a tools/ folder if wanted.

## To Harness (learner Claude Code)
- Each lab step's `solution` and each interview `**Follow-ups:**` list are meant as tutor
  material: give hints first, solution last.
- Lesson 18 (net-incident-drill) suggests the learner's Claude Code break extra scenarios
  (MTU black hole, expired TLS cert, conntrack table full). A `/break-it <lesson>` style
  command would fit.
