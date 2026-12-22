### Q: Explain semantic versioning.
**Mode:** no-ai

A version has three numbers: major, minor, patch. Patch goes up when I only repair
something. Minor goes up when I add something and everything old still works. Major
goes up when something old stops working, so users must adapt. When a number goes up,
the numbers to its right go back to zero. The question is always what the change
means for the user, not how much work it was.

**Follow-ups:**
- What does 0.4.0 tell you? (The project is in its first development. Anything may change at any time.)
- Is SemVer useful for a web app with one installation? (Less. Nobody chooses a version there, so many teams use a date or the commit hash.)

### Q: What does "build once, deploy many" mean?
**Mode:** no-ai

The pipeline builds one artifact for a version, for example a package or a container
image. The same artifact goes to the test environment, to staging and to production.
Settings come from outside. So production runs exactly what was tested. If I built
again for each environment, a changed library or a changed build machine could give a
different result that nobody has tested.

**Follow-ups:**
- How do you prove that it is the same? (By its checksum, or by the digest of the image.)
- What makes this impossible? (Settings that are compiled in, such as an address inside the code.)

### Q: How do you find out which version is running in production?
**Mode:** no-ai

I want to answer this without guessing. The app shows its version and commit, for
example at `/version` or in its first log line. The deploy tool writes down who
deployed which version and when. The version is a tag in Git, so I can go from the
running system to the exact code, and compare two versions with `git log
v1.4.2..v1.5.0`.

**Follow-ups:**
- Why is "latest" a bad answer? (It says nothing. It can mean another content tomorrow.)

### Q: A checksum fits. Is the file safe?
**Mode:** no-ai

Not necessarily. A checksum shows that the file is the same as the one for which the
sum was made. It finds damage and mix-ups. If an attacker can change the file and
also the sum beside it, both fit again. So I take the sum from a trusted place, or
better, I check a signature, which can only be made with the private key of the
publisher.

**Follow-ups:**
- And if the signature is right too? (Then I know who published it. Whether the content is good is still a question of trust and of scanning.)
