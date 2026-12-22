---
id: cicd-jenkins-gitlab
title: "Jenkins and GitLab CI: the same idea, other words"
track: cicd
level: 2
minutes: 35
prerequisites: [cicd-jobs-cache-artifacts, cicd-secrets]
skills: [gitlab-ci, jenkins, tool-comparison]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
You have learned GitHub Actions, but the job advert says Jenkins or GitLab. That is
normal: many companies in India still run Jenkins, and many have their own GitLab.
You do not start from zero. The pipeline is the same, only the words change. In an
interview you can say: "I know the idea, and I can read your file."

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Three ways to get **dinner**, with the same meal at the end.

- GitHub Actions = a restaurant next to your office: you order, others own the kitchen
- GitLab CI = a restaurant in the same building as your office: code, tickets and kitchen in one house
- Jenkins = your own kitchen: you decide everything, and you also repair the stove
- plugin in Jenkins = a machine that you buy for your kitchen, one for each special wish
- runner or agent = the cook
- controller in Jenkins = the head cook, who gives out the orders and does not cook
- pipeline file = the recipe, written in another language in each house

The dictionary for all three:

```
idea               GitHub Actions          GitLab CI            Jenkins
-----------------  ----------------------  -------------------  ---------------------
file               .github/workflows/*.yml .gitlab-ci.yml       Jenkinsfile
language           YAML                    YAML                 Groovy
machine            runner                  runner               agent
group of commands  job                     job                  stage
order              needs                   stages, needs        order in the file
commands           run                     script               sh
get the code       actions/checkout        automatic            automatic
condition          if                      rules                when
keep a file        upload-artifact         artifacts            archiveArtifacts
secret             secrets                 CI/CD variables      credentials
change request     pull request            merge request        depends on the host
```

🎬 **What the system does, step by step.** Anu pushes the same change to GitLab and to a
repository that Jenkins watches.

```
step  GitLab                               Jenkins
----  -----------------------------------  -------------------------------------
1     reads .gitlab-ci.yml                 gets a message from the repository
2     makes the jobs lint, test, package   reads Jenkinsfile
3     stage check: lint and test together  looks for a free agent, gets the code
4     both green, stage package begins     stage Lint, then stage Test
5     package keeps dist/ as an artifact   stage Package archives dist/menu.txt
6     green tick at the merge request      runs the block post, build is green
```

If the disk of the Jenkins server is full, nobody can deliver, and your own team must
repair it. With GitHub or GitLab as a service, that is the work of somebody else.

## Learn

### 1. GitLab CI: stages and jobs

One file in the top folder, `.gitlab-ci.yml`. Here is the pipeline of the tea shop:

```
stages: [check, package]

lint:
  stage: check
  script:
    - make lint

test:
  stage: check
  script:
    - make test

package:
  stage: package
  script:
    - make package
  artifacts:
    paths:
      - dist/
    expire_in: 1 week
```

There is no key `jobs`. Every name at the top that is not a known word is a job.

A **stage** is a group of jobs. All jobs of one stage run at the same time, and the next
stage starts when the whole stage before it is green. If you write no `stages`, there
are three: `build`, `test` and `deploy`. A job without the key `stage` belongs to `test`.

Three things are easier than in GitHub:

- The code is there from the start, without a checkout step.
- Artifacts of earlier stages come into the folder by themselves.
- All lines of `script` run in **one** shell, so a `cd` in line 1 is still true in line 2.

With `needs` a job can start before the whole stage is finished. It means the same as in
GitHub, and then the job gets only the artifacts of the jobs in its list.

### 2. GitLab CI: rules, images and variables

`rules` decide whether a job is in the pipeline at all. GitLab reads them from top to
bottom and takes the first one that fits. If none fits, the job is left out:

```
deploy:
  stage: deploy
  image: python:3.14-slim
  script:
    - ./deploy.sh
  rules:
    - if: $CI_COMMIT_BRANCH == "main"
      when: manual
```

- `image` is the container in which the commands run. So the tools come from an image, not from a list of setup steps.
- `when: manual` shows a button. Somebody must press it.
- `$CI_COMMIT_BRANCH` is one of many ready variables. `$CI_COMMIT_SHA` and `$CI_PIPELINE_SOURCE` are used often too.

Secrets are **variables** in the settings of the project. Two check boxes are important.
**Masked** hides the value in the log. **Protected** gives it only to protected branches
and tags, so a job on a feature branch does not see the password of production. This is
the same idea as an environment in lesson 8.

In old files you will see `only: main`. That is the older way, `rules` is the newer one.

### 3. Jenkins: a server of your own

Jenkins is a free program that your company installs. It has two parts:

- The **controller** has the web page, the settings and the history. It decides what runs where.
- The **agents** do the work. Each has a few **executors**, which are places for one build at a time.

Do not run builds on the controller itself. A build is foreign code, and there it could
read all the settings and passwords.

Jenkins alone can do little. Git, containers, test reports: each comes as a **plugin**.
There are more than a thousand. That is its strength and its weakness. You can build
everything, but each plugin needs updates, and some are no longer cared for.

In old Jenkins jobs somebody has clicked the steps together on a web page. Nobody can
review that, and there is no history. The modern way is a file in the repository, the
**Jenkinsfile**. A **multibranch pipeline** looks for this file in each branch and
starts the builds by itself.

### 4. The Jenkinsfile, line by line

```
pipeline {
    agent any
    stages {
        stage('Lint') {
            steps {
                sh 'make lint'
            }
        }
        stage('Test') {
            steps {
                sh 'make test'
            }
        }
        stage('Deploy') {
            when { branch 'main' }
            environment { TOKEN = credentials('shop-token') }
            steps {
                sh './deploy.sh'
            }
        }
    }
    post {
        always { cleanWs() }
        failure { echo 'The build is red' }
    }
}
```

It is not YAML. Curly brackets show what belongs together, and the spaces are only for
the reader.

- `agent any`: take any free agent. `agent { label 'linux' }` takes one with this label.
- `stage`: one box on the page. Stages run **one after the other**. For side by side there is the block `parallel`.
- `sh`: run a shell command. If the code is not 0, the build is red and the next stages are skipped.
- `when`: the condition for a stage.
- `credentials('shop-token')`: Jenkins keeps the value, the file knows only its **id**.
- `post`: what happens at the end. `always` runs also after a failure, for example to clean up. `cleanWs` comes from a plugin.

This form is called **declarative**. There is an older one, **scripted**, that begins with
`node { ... }` and is free Groovy code. For new files take the declarative one. It is
easier to read, and Jenkins can check it before it runs.

### 5. Two traps in Jenkins

**The folder is not new.** A GitHub runner starts empty. A Jenkins agent often keeps its
folder, the **workspace**, from one build to the next. Look what can happen:

```
$ ls dist
menu.txt
$ git status --short
$ make try
the package has 2 lines
```

It is green. But nobody has built the package in this run, the file is from yesterday.
Git says nothing, because `dist/` is ignored. In a clean folder the truth comes out:

```
$ git clean -fdxq
$ make try
dist/menu.txt is missing
make: *** [Makefile:3: try] Error 1
```

So clean the workspace, or use a new container for each build:
`agent { docker { image 'python:3.14-slim' } }`.

**The quotes decide who reads the secret.** In Groovy, double quotes put the value into
the text before the shell starts. Then the secret is a part of the command, and other
programs on the agent can see it:

```
sh "curl -H 'Authorization: Bearer ${TOKEN}' https://shop.example.com"    // bad
sh 'curl -H "Authorization: Bearer $TOKEN" https://shop.example.com'      // better
```

With single quotes Groovy leaves the text alone, and the shell reads the variable. Jenkins
also shows a warning for the first form.

### 6. Which one, and how to move

```
                 GitHub Actions       GitLab CI            Jenkins
---------------  -------------------  -------------------  ----------------------
who runs it      GitHub               GitLab, or you       you
start            one file             one file             server, agents, plugins
strong at        ready actions        all in one place     special wishes, own network
costs            minutes              minutes or a server  a server and work time
typical place    open source, small   companies with own   big and older companies
                 teams                servers
```

The usual answer is: take the tool that lives where your code lives. Jenkins makes sense
when it already works well, or when the builds need special machines.

To translate a pipeline from one tool to another, do not go line by line:

1. Write down the jobs, their order, and what each one needs and produces.
2. Look which steps are only commands. They move without a change.
3. Look which steps are actions or plugins. For each one, find the same thing in the new tool, or write the command yourself.
4. Move the secrets by hand, and take the chance to make new ones.
5. Let both pipelines run side by side for a few days and compare. Only then turn off the old one.

Now you see why lesson 2 put everything into `make lint` and `make test`. A pipeline that
only calls these commands moves in an afternoon.

## Do it
Open the lab. You repair a GitLab file, then translate one GitHub workflow into GitLab CI
and into a Jenkinsfile, with a deploy that takes its secret from Jenkins. Two small
programs in the lab play GitLab and Jenkins.

## Check yourself
Take the quiz: the words of the three tools, stages, and what stays in a workspace.

## Interview angle
Somebody asks: "We use Jenkins, you know only GitHub Actions. Is that a problem?" Answer
in one minute. Name three words that change and one thing that is really different.
