### Q: What is Git, and how is it different from GitHub?
**Mode:** no-ai

Git is a version control program that runs on my own computer. It saves
snapshots of a project, called commits, with author, date and message, and it
can compare them, go back to them and join the work of several people. GitHub
is a website that hosts Git repositories and adds things around them: pull
requests, code review, issues and automatic checks. Git works without GitHub,
and there are other hosts, such as GitLab and Bitbucket.

**Follow-ups:**
- Do you need internet to commit? (No. Only sharing, that is push, pull and clone from a server, needs a network.)
- Name one thing GitHub has that Git does not. (Pull requests. They belong to the website, not to Git.)

### Q: Why use version control at all? Why not keep copies of the folder?
**Mode:** no-ai

Copies tell you nothing. With `report_final_v2` nobody knows what changed, who
changed it or why, and two people cannot join their edits. Version control
gives me:

1. History: every change with an author, a date and a reason.
2. Safety: any committed version can come back.
3. Teamwork: people work in parallel and the tool joins the changes.
4. Debugging: I can find the exact commit that caused a bug.

**Follow-ups:**
- Which files should not go in? (Secrets, build output, big media files, downloaded packages.)
- What did you gain from it in your own project? (Give one real moment, for example an old version you restored before a demo.)

### Q: What does "distributed version control" mean?
**Mode:** no-ai

Every clone is a full repository with the complete history. I can commit, look
at history and make branches offline, and any clone can restore a lost server.
In a centralised system such as Subversion the history lives on one server and
committing needs a connection to it. Teams that use Git still agree on one
shared copy, usually on GitHub, but that is a habit, not a technical need.

**Follow-ups:**
- What is the cost of this design? (A clone of a very big old project is large. A shallow clone, `git clone --depth 1`, takes only recent history.)
- If the server is lost, how do you recover? (Push from the most up-to-date clone to a new server.)

### Q: You asked an AI "delete all files except the report" and it gave you `rm -rf *`. What do you do?
**Mode:** ai-pair

I do not run it. `rm -rf *` deletes everything in the current folder,
including the report, and there is no bin to restore from. I would:

1. Run `pwd` and `ls` to see where I am and what is there.
2. Check whether the work is committed, because then a mistake can be undone.
3. Ask for a safer way: name the files to delete one by one, or move the
   report out first.
4. Read every part of the new command before I press Enter.

I tell the interviewer the rule I follow: a command from an AI is a
suggestion, and anything that deletes gets read twice.

**Follow-ups:**
- How can you test a dangerous pattern safely? (Use `ls` or `echo` with the same pattern first and look at what it matches.)
- Would Git save you here? (Only for committed files, and only if the `.git` folder survives. `rm -rf *` leaves hidden names alone, but `rm -rf` on the folder itself does not.)
