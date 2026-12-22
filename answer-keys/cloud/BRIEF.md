# Brief for Cloud-track lesson writers (shared by all workers)

You write lessons for the Cloud (AWS) track of the "from-scratch" learning platform.
Repo folder: /mnt/project-files/from-scratch. Your output goes ONLY in
content/tracks/cloud/NN-<lesson-id>/ for the lessons assigned to you, plus reference
solutions (if any extra files) under /mnt/project-files/cloud-verify/<lesson-id>/.

## Read first (in this order)
1. /mnt/project-files/from-scratch/docs/CONTRACT.md (file format)
2. /mnt/project-files/from-scratch/docs/STYLE-EXPLAIN.md (owner's explanation style, REQUIRED)
3. /mnt/project-files/from-scratch/content/tracks/cloud/README.md (track rules, lab env, LAB RULES)
4. /mnt/project-files/from-scratch/content/tracks/cloud/track.yaml (lesson ids and order)
5. Reference lessons (all 5 files each), match their depth, tone and structure:
   content/tracks/linux/06-linux-permissions/ and content/tracks/docker/06-docker-dockerfile-basics/

## The owner's words (the learner, a CS student aiming at backend/DevOps/cloud interviews)
"remember i need a massive library and from detalled steps and detalled cave man explanations"
So: long, concrete, zero-knowledge, step by step. Never short notes. The learner knows Linux,
networking (IP, CIDR, ports, TCP, DNS, HTTP) and Docker, and NOTHING about the cloud.

## Each lesson = 5 files
- lesson.md: frontmatter (id, title, track: cloud, level (README levels), minutes, prerequisites
  [earlier cloud lesson ids; first lesson may use linux/networking/docker lesson ids that exist],
  skills [kebab-case], interview_modes [no-ai, ai-pair]); sections exactly, in order:
  ## Why it matters / ## Picture (with ![diagram](diagram.d2)) / ## 💡 Understand it simply / ## Learn /
  ## Do it / ## Check yourself / ## Interview angle.
  - "Understand it simply" (~600-1000 words): 🏠 **Real-life picture.** one everyday analogy (Indian
    everyday life works well: an apartment society, a railway station, a bank locker, a hostel) that
    maps EVERY moving part; a list `term = thing in the picture (what it does)`; an options/modes table
    in a code block; 🎬 **What ... does, step by step.** a code-block trace: left = command/event,
    right = exact state after it (resources, rules, routes, policies, decisions), EVERY round including
    the one that stops; end with ONE "What if ..." / "Without ..." line: the classic mistake and its effect.
  - "Learn" (~900-1500 words): numbered ### subsections, numbered walkthroughs, worked examples. CLI
    output you show must be COPIED FROM A REAL RUN in the lab env (fake AWS), never invented. Add an
    "AWS / Azure / GCP" name table where useful. Be honest where the fake AWS differs from real AWS.
- diagram.d2: must compile: `d2 <file> /tmp/x-<you>.svg` (d2 0.7.1 is installed). Clear, labelled.
- lab.yaml: env docker:cloud-sim, kind terminal (unless told otherwise), 5-7 cumulative steps, each with
  prompt, hint, check, solution. Follow EVERY lab rule in the README (read-only checks, look up by
  name/tag, answers in /lab/answers/*.txt for reasoning steps, final-state rule). Prompts tell the
  learner exactly which names/tags/CIDRs to use so the check can find things.
- quiz.yaml: 8-10 questions, mostly mcq plus at least 1 short and 1 order. Every q, explain, option
  and short answer is a STRING (quote anything with a colon). Spread mcq answer indices over 0-3.
- interview.md: 5-7 `### Q:` blocks, each with `**Mode:** no-ai` or `**Mode:** ai-pair`, a model
  answer, `**Follow-ups:**` list. At least one ai-pair question (review an AI's suggestion, e.g. a
  Terraform snippet or IAM policy it wrote: what is wrong, the fix, how you verify).

## Tools in this sandbox
- Docker daemon runs here. Lab image: fromscratch/lab-cloud:dev. Start a scratch lab to try commands
  and copy real output:
    docker run -d --init --network none --name scratch-<you> fromscratch/lab-cloud:dev
    sleep 3; docker exec -w /lab scratch-<you> bash -c 'aws ec2 describe-vpcs'
  Remove your scratch containers when done (docker rm -f <name>). Never touch containers you did not start.
- Verify each lab (setup -> check fails -> solution -> check passes -> all checks pass at the end):
    cd /mnt/project-files/from-scratch/content/tracks/cloud && python3 -I /mnt/project-files/cloud-verify/run_lab.py NN-lesson-id
  Iterate until RESULT: PASS for every lab you own.
- Validator: cd /mnt/project-files/from-scratch && python3 .claude/scripts/content_check.py --track cloud
  Zero errors for YOUR lessons (errors/warnings about lessons other writers have not finished are fine).
- Moto quirks seen so far: default VPC exists (172.31.0.0/16, 3 subnets); `aws iam simulate-*` does
  NOT work (use policy-eval); Lambda invoke does not work; instances never boot; Terraform needs the
  README provider block (s3_use_path_style = true). Try every command before you rely on it.

## Rules
- English only. Write files only in your assigned lesson folders (and /mnt/project-files/cloud-verify/).
  Do not edit README.md, track.yaml, .lab-env, other workers' folders, or anything outside the cloud
  track. Do not run git. Do not install packages on the host.
- Do not call any mcp__hearthbot__ tools. Your final message is your report: per lesson, word counts of
  "Understand it simply" and "Learn", runner result per lab, validator result for your lessons, and
  anything you could not verify (be honest), plus anything the lab env would need that it lacks.
