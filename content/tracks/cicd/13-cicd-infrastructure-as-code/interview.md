### Q: What is infrastructure as code, and why use it?
**Mode:** no-ai

Servers, networks and settings are described in files instead of clicked together. The files
are in Git, so changes have a history and a review. A tool creates the real things from them.
I can build the same environment again after a failure, or a second one for tests, and both
are alike. The most important rule is that nobody changes things by hand past the files,
because then description and reality drift apart.

**Follow-ups:**
- How do you find drift? (Run a plan regularly. If it is not empty although the files did not change, somebody has changed something.)

### Q: What does declarative mean? Compare it with imperative.
**Mode:** no-ai

Imperative means that I give the steps: create a server, then open a port. Declarative means
that I describe the goal: there are two servers with this port open. The tool compares the goal
with reality and finds the steps itself. If everything already fits, it does nothing. That makes
it safe to run again. Terraform and Kubernetes work this way. A shell script is imperative,
unless I write the checks myself.

**Follow-ups:**
- What does idempotent mean? (Running it once or several times leads to the same result.)

### Q: Explain terraform plan, apply and state.
**Mode:** no-ai

`plan` compares my files with the state and with the real cloud, and shows what would be created,
changed or destroyed. It does not change the infrastructure. `apply` carries out such a plan. The
state is the memory of Terraform: which resource in my files belongs to which real thing. In a team
it lies in a shared backend with a lock, because two applies at the same time can damage it. It can
contain secrets, so access is limited.

**Follow-ups:**
- What do you look for in a plan? (First the number to destroy, and the sign `-/+`, which means that something is replaced.)
- A server was created by hand. How do you bring it under control? (Write the resource, import it, and run plan until it shows no unwanted changes.)

### Q: What is the difference between Terraform and Ansible?
**Mode:** no-ai

Terraform mainly creates infrastructure: servers, networks, databases in a cloud. It keeps a state
and can remove what is no longer in the files. Ansible mainly sets up what is inside existing
machines: packages, files, services. It normally connects over SSH, needs no agent, and works through
a playbook from top to bottom. They overlap, but a common way is: Terraform makes the machine, Ansible
sets it up.

**Follow-ups:**
- Do you need Ansible when everything runs in containers? (Less. The image describes the inside of the app. The machines below still need some setup, unless the cloud manages them.)
