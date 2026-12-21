### Q: Users say the site is down. You have a root shell on the box. What are your first five minutes?
**Mode:** no-ai

Nothing changes in the first five minutes. I reproduce from the user side:
`curl -si` the URL users hit, and note the exact symptom: refused, a timeout,
a wrong answer from a different server, or a 5xx. Then I scope it: which
endpoints fail and which work (/health vs the real path), who is hurt (this
box, every box, one region), and since when (the uptime probe, the deploy
log, "what changed?"). I say the scope out loud in one sentence, then my
first hypothesis, and only then start the evidence loop: who owns the port
(`ss -tlnp`), is the app running (`ps`, `pgrep`), what does its log say.

**Follow-ups:**
- curl says "connection refused". What are your next three commands?
- curl hangs. How is that different from refused?
- Why not just restart the service first and look later?

### Q: The app will not start: "Permission denied" on its config file, which holds a database password. How do you fix it?
**Mode:** no-ai

I read the evidence first: `ls -l` shows the owner and mode (say root:root
0600 after a root deploy with umask 077), and the app runs as its own user,
say `orders`. The smallest safe fix is to let root keep ownership and give the
app's group read access: `chown root:orders` and `chmod 640`. Not 644: that
makes a password readable by every user on the box. Not running the app as
root: that hides the bug and makes every future bug worse. I prove it as the
app user (`setpriv --reuid=orders ... cat`, or `sudo -u orders cat`), start
the app again and read the new last lines of its log, because the next fault
often only appears now.

**Follow-ups:**
- How do you stop the next deploy from doing it again?
- When would you make the app user the owner instead?

### Q: A stale process holds the port your app needs. Walk me through removing it safely.
**Mode:** no-ai

`ss -tlnp 'sport = :8080'` for the pid, then `ps -o pid,user,lstart,cmd -p
<pid>` to see what it is, who started it and when. If it is not the app (for
example a `python3 -m http.server` someone started from /tmp at 02:14), I say
what I am about to do, then `kill <pid>` (SIGTERM first), wait, check that it
is gone, and `kill -9` only if it ignores SIGTERM. I never `pkill python3`:
other services on the box may be Python too. Then `ss` again to see the port
is free, start the app the normal way, and curl from the user side.

**Follow-ups:**
- ss does not show a pid for the listener. Why might that be, and what do you use instead?
- How would you prevent a forgotten debug server next time?

### Q: Explain "scope the blast radius before the root cause". Why does the order matter?
**Mode:** no-ai

Scope tells you how bad it is and where to look: one endpoint or all, one box
or all, since when, after what change. It decides urgency (page more people,
roll back now) and it narrows the search: "only uploads fail, reads work"
points at the disk, not the network. Chasing a root cause first often means
an hour on the wrong layer while users are still hurting, and it is exactly
what the rubric's "scope first" dimension marks down.

**Follow-ups:**
- What is the cheapest way to know "since when" on a box with no dashboards?
- How does scope change if the problem is on every server?

### Q: You may use an AI assistant while practising break-fix. How do you use it without it doing the round for you?
**Mode:** ai-pair

Only as a reference and a coach, never as the fixer. During the drill I ask
it to explain things I do not know ("what does errno 98 mean?", "what does
`ss -tlne` show in the uid column?"), not "what is wrong with this box". After
the drill I give it my command history and notes and ask where I skipped
scoping, changed two things at once, or never verified from the user side.
Real break-fix rounds are No-AI, so the skill only counts when I can do the
whole loop alone, out loud, under a timer.

**Follow-ups:**
- The assistant suggests `chmod -R 777 /var/log`. What do you say?
- How would you check its explanation of an error is right?
