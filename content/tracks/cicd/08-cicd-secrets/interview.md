### Q: You pushed an API key to GitHub. What do you do?
**Mode:** no-ai

First I make the key useless. I create a new one, store it in the secret store,
check that the app works, and revoke the old one. If it may be in use by strangers,
or it is very powerful, I revoke it immediately, even if something stops for a
moment. Then I look at the access logs to see whether it was used. I remove it from
the code. Rewriting the history is optional, because copies may exist. I inform the
team, and I turn on secret scanning, so that such a push is found or blocked.

**Follow-ups:**
- Why is a new commit without the key not enough? (The old commit still contains it, and so do clones and forks.)

### Q: How do you handle secrets in a pipeline?
**Mode:** no-ai

They are not in the code and not in the image. They live in the secret store of the
CI tool or in a tool such as Vault. A job gets only the secrets that it needs,
through an environment variable of that step, and never prints them. Production
secrets belong to an environment with an approval. For the cloud I prefer OIDC, so
there is no stored key at all. And every secret has an owner and can be replaced
without a big project.

**Follow-ups:**
- Is masking in the log enough? (No. It finds only the exact text, so an encoded or shortened value gets through.)
- Who can read a repository secret in practice? (Anybody who can change a workflow and run it. So write access must be limited, too.)

### Q: Explain OIDC between GitHub Actions and a cloud.
**Mode:** no-ai

The job does not store a cloud key. It asks GitHub for a signed token that says which
repository, branch or environment it is. It needs the permission `id-token: write`
for that. The cloud checks the signature and compares the content with a trust rule
that I have set up before. If it fits, the cloud gives temporary credentials for one
role. After a short time they expire. So there is nothing long-lived to steal.

**Follow-ups:**
- What is the most dangerous mistake? (A trust rule that is too wide, for example one that accepts every repository or every branch.)

### Q: Why pin an action to a commit hash?
**Mode:** no-ai

A tag such as `v2` can be moved to another commit. If the account of the author is
taken over, my pipeline runs foreign code with my rights at the next run. A full
commit hash always means the same content. I write the version as a comment, and a
tool such as Dependabot proposes updates, which I review. I also keep the
permissions small, so that a bad action can do little.

**Follow-ups:**
- Does pinning protect from everything? (No. The pinned version can be bad from the start, or it can download other things while it runs.)
