### Q: Describe a CI/CD pipeline for a container image.
**Mode:** no-ai

On a pull request the pipeline checks out the code, runs the quick checks, builds the
image, starts this image and tests it, and scans it for known holes. Nothing is pushed.
After the merge the same steps run on main, and then the job logs in to the registry and
pushes the image with the commit hash as tag. The deploy uses the digest of exactly this
image, first on staging and then in production. Settings come from outside.

**Follow-ups:**
- Why the commit hash as tag? (From the running image I find the exact code.)
- Where do you put the version 1.5.0? (As a second tag on the same image, when it is released. Nothing is built again.)

### Q: What is the difference between an image tag and a digest?
**Mode:** no-ai

A tag is a name that points to an image, for example 1.5.0 or latest. It can be moved to
another image. A digest is a SHA-256 hash of the content, so it always means the same
image. For people I use tags. In the deploy I use the digest, or I protect the tags in
the registry against changes. Then I can say exactly what runs, and a rollback goes to a
known image.

**Follow-ups:**
- What is the problem with latest? (It is just the default tag. It does not even have to be the newest image, and nobody knows what a server pulled last week.)

### Q: Your image build takes eight minutes. What do you do?
**Mode:** no-ai

I look at which step takes the time. Often the packages are installed again on every
build, because the whole code is copied before. I copy the package list first, install,
and copy the code last. A `.dockerignore` keeps big and changing files out. On fresh
runners there are no old layers, so I add a layer cache, for example the GitHub cache of
the build action or one in the registry. A smaller base image also helps with pull and
push.

**Follow-ups:**
- What is a multi-stage build? (One stage has the compiler and builds, a second small stage gets only the result. The final image is smaller.)

### Q: The scanner finds 200 holes in your image. How do you react?
**Mode:** no-ai

I do not try to repair 200 things by hand. I filter for high and critical findings that
have a repaired version. Many of them come from the base image, so I update it and build
again, or I take a smaller one. For the rest I check whether our app uses the part at
all. If we accept a finding for now, we write down the reason and an end date. Then the
gate in the pipeline keeps new serious ones out.

**Follow-ups:**
- Is an image with zero findings safe? (No. The scanner knows only published holes, and not mistakes in our own code.)
