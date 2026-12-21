### Q: You get paged: "shop is down" at 2 a.m. Walk me through the first 15 minutes.
**Mode:** no-ai

1. Acknowledge the page so nobody else gets woken for the same thing.
2. Confirm it from the user's side: `curl -sv -m 5 https://shop/` and the
   dashboards. Scope: all users or some, which regions, since when, what changed
   (deploy log, config changes).
3. Declare: set a severity (all customers down = SEV1/SEV2), open an incident
   channel, name myself IC until someone takes over, and send the first update:
   what is broken, who is hit, what we are doing, next update time.
4. Mitigate with the safest fast lever: roll back the last deploy, restart the
   service, or move traffic to healthy hosts. Save evidence first
   (`journalctl -u shop -n 200 > /tmp/shop.log`, `systemctl status`).
5. Verify with the same check as step 2, keep the incident open until it is
   stable, then hand off the root cause hunt and schedule the postmortem.

**Follow-ups:**
- When would you call in more people? (When the fix is outside your area, or it is SEV1 and you cannot be IC and hands-on at once.)
- What if the rollback does not help? (The deploy was not the cause; widen the scope: dependencies, infra, traffic.)

### Q: A systemd service fails after a deploy. The unit file looks correct. What do you check?
**Mode:** no-ai

- `systemctl status app` and `journalctl -u app -n 50 --no-pager` for the real
  error and exit code.
- `systemctl cat app`: the unit plus every drop-in. Drop-ins in
  `/etc/systemd/system/app.service.d/` (and runtime ones in `/run/systemd/`) can
  override `ExecStart`, `User`, `Environment`. `systemd-delta` lists all
  overrides on the box.
- `systemctl show app -p User,ExecStart,EnvironmentFiles` for the effective values.
- The environment file: does it exist, is it readable, is the variable spelled right.
- Permissions as the service user: `namei -l /srv/app/main.py`,
  `runuser -u app -- cat /srv/app/main.py`.
- Did someone edit files without `systemctl daemon-reload`?

**Follow-ups:**
- Why does a service work when you run the command by hand as root but fail under systemd? (Different user, environment, working directory and permissions.)
- What does `ExecStart=` with an empty value do in a drop-in? (Clears the list so the next line replaces it.)

### Q: What makes a postmortem blameless, and why does it matter?
**Mode:** no-ai

It describes what the system and process allowed, not who made a mistake: "the
deploy ran as root with no health check" instead of "Ravi forgot to check". It
assumes people acted reasonably with the information they had. It matters
because people only report near-misses and the real sequence of events when
they are not punished, and because human error is always possible, so the fix
must be in the system. Structure: summary, impact, timeline, root cause (and why
it was not caught), mitigation, follow-ups with owners and dates.

**Follow-ups:**
- Does blameless mean no accountability? (No: owners are accountable for follow-ups; nobody is punished for an honest mistake.)
- How do you make sure follow-ups actually get done? (Tickets with owners and dates, reviewed in a weekly ops meeting.)

### Q: Mitigation versus root cause: when would you NOT roll back first?
**Mode:** no-ai

Roll back first in most cases, because it is fast and known-safe. Exceptions:
the change included a one-way database migration that the old code cannot
read; the problem is not related to the deploy (a dependency or the network is
down, so a rollback wastes time); or the rollback itself is risky or slow and a
feature flag or traffic shift is quicker. Then pick another mitigation: turn off
the feature flag, fail over, scale out, rate-limit, or serve a degraded
version. The rule is still "restore users first, understand second".

**Follow-ups:**
- How do you make deploys safe to roll back? (Backward-compatible migrations: expand, migrate, contract.)
- What is a canary and how would it have caught this? (Send a small slice of traffic to the new version and compare errors before going wide.)

### Q: An AI assistant drafted this fix for a service failing with "Permission denied" on /srv/shop/app.py: add a drop-in with `User=root`, then `systemctl daemon-reload && systemctl restart shop`. It also drafted a postmortem whose root cause is "The on-call engineer did not check the deploy." Review both.
**Mode:** ai-pair

The fix works but is the wrong fix:
- Running the app as root removes the protection the service user gives. A bug
  in the app now owns the whole box.
- It hides the real cause (files owned by root with mode 700/600 after the
  deploy) and adds one more drop-in that the next person will not see in the
  unit file. That is exactly how leftover drop-ins cause incidents.
- Better: `namei -l /srv/shop/app.py` to confirm, then give the service user
  read access only: `chown -R root:shop /srv/shop; chmod 750 /srv/shop; chmod
  640 /srv/shop/app.py`. Verify with `runuser -u shop -- cat /srv/shop/app.py`,
  restart, `curl`, and `ps -o user= -p $(systemctl show -p MainPID --value shop)`.

The postmortem is not blameless: it names a person and gives no system fix.
Rewrite the root cause as "the deploy copied files as root with umask 077 and
had no post-deploy health check", with follow-ups such as setting ownership in
the deploy step and failing the deploy when the health check fails.

When pairing with AI in an interview, say what you verified and why you changed
its answer: "it restored service but widened privileges and blamed a person;
here is the least-privilege fix and a blameless root cause."

**Follow-ups:**
- How would you find every unit on the box that has drop-ins? (`systemd-delta --type=extended,overridden`.)
- What systemd settings harden a service beyond a non-root user? (`NoNewPrivileges=yes`, `ProtectSystem=strict`, `ReadWritePaths=`.)
