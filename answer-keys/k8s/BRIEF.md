# Brief for Kubernetes-track lesson writers (shared by all workers)

You write lessons for the Kubernetes track of the "from-scratch" learning platform.
Repo folder: /mnt/project-files/from-scratch. Your output goes ONLY in
content/tracks/kubernetes/NN-<lesson-id>/ for the lessons assigned to you.

## Read first (in this order)
1. /mnt/project-files/from-scratch/docs/CONTRACT.md (file format)
2. /mnt/project-files/from-scratch/docs/STYLE-EXPLAIN.md (owner's explanation style, REQUIRED)
3. /mnt/project-files/from-scratch/content/tracks/kubernetes/README.md (track rules, lab env) and track.yaml (ids, order)
4. Reference lessons, all 5 files each: content/tracks/linux/06-linux-permissions/ and
   content/tracks/docker/06-docker-dockerfile-basics/. If content/tracks/kubernetes/04-k8s-pods/lesson.md
   exists, read it too: it is the Kubernetes reference. Match depth, tone and structure.

## The owner's words (the learner, a CS student aiming at backend/DevOps/SRE interviews)
"remember i need a massive library and from detalled steps and detalled cave man explanations"
So: long, concrete, zero-knowledge, step by step. Never short notes.

## Each lesson = 5 files
- lesson.md: frontmatter (id, title, track: kubernetes, level per README, minutes, prerequisites
  [earlier k8s-* ids, or docker-*/linux-*/net-* ids that exist], skills [kebab-case],
  interview_modes [no-ai, ai-pair]); sections exactly:
  ## Why it matters / ## Picture (with ![diagram](diagram.d2)) / ## 💡 Understand it simply / ## Learn /
  ## Do it / ## Check yourself / ## Interview angle.
  - "Understand it simply" (~600-900 words): 🏠 **Real-life picture.** one everyday analogy mapping every
    moving part (a restaurant, a shipping port, a school, an apartment building...); a list
    `term = thing in the picture (what it does)`; an options/modes table in a code block;
    🎬 **What ... does, step by step.** a code-block trace: left = command/event, right = exact
    state after it (pods and their phase, ReplicaSets, endpoints, node, etcd object, restart count),
    EVERY round of every control loop incl. the one that stops; end with ONE "What if ..." /
    "Without ..." line showing the classic mistake and its effect.
  - "Learn" (~900-1500 words): numbered ### subsections, numbered walkthroughs, full YAML manifests,
    worked examples whose output you COPIED FROM A REAL RUN in the lab env (never invented). Use the
    story names: Ravi's `shop` (nginx), Anu's `notes` API, the `orders` worker.
- diagram.d2: must compile with `d2 <file> /tmp/x.svg` (d2 0.7.1 is installed). Look at the reference diagrams.
- lab.yaml: kind terminal (or break-fix where assigned), env: k8s:k3s, 4-6 cumulative steps, each with
  prompt, hint, check, solution. Setup starts with `lab-wait` (`lab-wait traefik` for ingress,
  `lab-wait metrics` for kubectl top/HPA). Checks: bash, exit 0 = pass, read cluster state
  (kubectl get -o jsonpath, kubectl wait --timeout, rollout status --timeout, auth can-i, curl -H Host
  localhost through traefik, kubectl exec), files. Never shell history. Checks never change the cluster.
  Labs have NO internet: only nginx:1.27-alpine nginx:1.28-alpine busybox:1.36 python:3.12-alpine.
  Never :latest. Check must FAIL before the solution and PASS after it (else may_pass_early: true, rarely).
  EVERY check must still PASS after ALL steps are done (final-state recheck): if a later step changes
  an image/replica count/label, the earlier check must accept both states or check something stable.
  Solutions write YAML with heredocs (cat > /lab/x.yaml <<'EOF' ... EOF) and kubectl apply, and wait
  (kubectl rollout status / kubectl wait) so the check right after passes.
- quiz.yaml: 7-9 questions, mostly mcq plus 1 short and 1 order. Spread mcq answer indices over 0-3
  (do not put most answers at one index).
- interview.md: 4-6 `### Q:` blocks, each with `**Mode:** no-ai` or `**Mode:** ai-pair`, a model answer,
  `**Follow-ups:**` list. At least one ai-pair question (review an AI's suggested manifest or command:
  what is wrong, the fix, how you verify).

## Tools in this sandbox
- A Docker daemon runs here. Lab env image: fromscratch/lab-k3s:dev. Start a scratch lab to try commands
  and capture real output (use a short unique name with your initials):
    docker network create --internal k8slab 2>/dev/null
    docker run -d --privileged --cgroupns=host --network k8slab --name scratch-<you> \
      -v /var/lib/rancher/k3s fromscratch/lab-k3s:dev
    docker exec scratch-<you> lab-wait        # ~20-40 s
    docker exec -w /lab scratch-<you> bash -c 'kubectl get nodes'
  Remove your scratch containers when done (docker rm -f -v <name>). Do not touch containers you did not
  start. The machine has 4 CPUs and is shared by several writers: keep at most 2 of your own lab
  containers running at a time.
- Verify each lab (setup -> check fails -> solution -> check passes -> all checks pass in final state):
    cd /mnt/project-files/from-scratch/content/tracks/kubernetes && python3 -I /mnt/project-files/k8s-verify/run_lab.py NN-lesson-id
  Iterate until RESULT: PASS for every lab you own.
- Validator: cd /mnt/project-files/from-scratch && python3 .claude/scripts/content_check.py --track kubernetes
  Zero errors for your lessons (warnings about lessons not written yet by others are fine).
- Reference solutions or scratch files you want to keep go in /mnt/project-files/k8s-verify/<lesson-id>/,
  never in the repo.

## Rules
- English only. Write files only in your assigned lesson folders. Do not edit README.md, track.yaml,
  .lab-env/, lesson 04, or other workers' folders. Do not run git. Do not install packages.
- Do not call any mcp__hearthbot__ tools. Your final message is your report: per lesson, word counts of
  "Understand it simply" and "Learn", runner result per lab, validator result, and anything you could not
  verify (be honest), plus anything the lab runner/platform would need.
