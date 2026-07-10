# My Git Games compilations;
https://gitbybit.com/
https://youtu.be/e9lnsKot_SQ?si=TDhReQR0aCA2Kd4C
https://kodekloud.com/studio/labs/git/
https://learngitbranching.js.org/

# Git for DevOps: 10-Level Hands-On Mastery Track

![Git](https://img.shields.io/badge/Git-F05032?style=flat&logo=git&logoColor=white)
![Levels](https://img.shields.io/badge/levels-10-blue)
![Skill Level](https://img.shields.io/badge/level-beginner%20to%20advanced-brightgreen)
![Format](https://img.shields.io/badge/format-hands--on%20labs-orange)
![DevOps](https://img.shields.io/badge/focus-DevOps%20%2F%20DevSecOps-informational)
![Maintained](https://img.shields.io/badge/maintained-yes-success)
![License](https://img.shields.io/badge/license-MIT-lightgrey)
![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen)

> **Who this is for:** DevOps/DevSecOps engineers who already touch Terraform, Kubernetes, CI/CD pipelines, and infra-as-code repos daily, but want Git to move from "I know enough to survive" to "I understand what's actually happening under the hood and can fix any mess in a team repo."

> **How this works:** This is not a reference doc to passively read. Every level has:
> 1. **Knowledge-gap questions** (answer BEFORE you read the explanation; write your guess down, even if wrong)
> 2. **Concept explainer** (the *why*, not just the *what*)
> 3. **Hands-on lab** (real terminal commands, real repos, real breakage)
> 4. **Checkpoint questions** (prove you understood it)
> 5. **DevOps angle** (how this shows up in CI/CD, GitOps, team workflows)
>
> Do the levels in order. Don't skip the questions; the whole point is to expose what you *think* you know versus what's actually true, before Git corrects you.

---

## Table of Contents

- [Before You Start: Setup](#before-you-start-setup)
- [Level 0: The Mental Model](#level-0-the-mental-model-do-this-before-touching-commands)
- [Level 1: Local Basics: The Daily Loop](#level-1-local-basics-the-daily-loop)
- [Level 2: Branching: Cheap Pointers, Not Copies](#level-2-branching-cheap-pointers-not-copies)
- [Level 3: Undoing Things Safely](#level-3-undoing-things-safely)
- [Level 4: Remotes & Collaboration](#level-4-remotes--collaboration)
- [Level 5: Merge Conflicts (On Purpose)](#level-5-merge-conflicts-on-purpose)
- [Level 6: Rebase, Squash, Cherry-Pick](#level-6-rebase-squash-cherry-pick)
- [Level 7: Team Workflows](#level-7-team-workflows-gitflow-vs-trunk-based-vs-github-flow)
- [Level 8: Tags, Releases & Semantic Versioning](#level-8-tags-releases--semantic-versioning-cicd-triggers)
- [Level 9: Hooks, .gitignore, .gitattributes & Repo Hygiene](#level-9-hooks-gitignore-gitattributes--repo-hygiene)
- [Level 10: DevOps-Native Git](#level-10-devops-native-git-gitops-bisect-worktrees-submodules-signed-commits)
- [The Cheat Sheet](#the-cheat-sheet)
- [Suggested Order of Attack](#suggested-order-of-attack)
- [Contributing](#contributing)
- [License](#license)

---

## Before You Start: Setup

```bash
git --version              # confirm git is installed (2.30+ recommended)
git config --global user.name "Samuel Nartey Otuafo"
git config --global user.email "narteyotuafosamuel@gmail.com"
git config --global init.defaultBranch main
git config --global core.editor "vim"   # or "code --wait" if you prefer VS Code
```

**Knowledge-gap question before you type anything:**
> Why does Git need your name/email configured *before* you make a single commit; what would break if it didn't have this?

<details>
<summary>Reveal after you've answered</summary>
Every commit is a permanent, cryptographically-hashed object that records *who* made it, *when*, and *what changed*. In a team/audit context (think: who deployed the change that broke prod, who approved a Terraform apply), that authorship metadata is non-negotiable; it's baked into the commit object itself, not stored separately in some external database.
</details>

Create a sandbox for this whole track:

```bash
mkdir -p ~/git-mastery/level-0 && cd ~/git-mastery
```

---

## Level 0: The Mental Model (Do This Before Touching Commands)

**Knowledge-gap questions; answer before reading:**
1. Is Git a "cloud backup" for your code, or something else entirely?
2. What do you think a "commit" actually *contains*; is it a diff, or a snapshot?
3. What's the difference between your working directory, staging area, and the repository?

### The concept

Most engineers coming from "save my files somewhere" tools think of Git as versioned cloud storage. It isn't. Git is a **content-addressable filesystem with a commit graph on top**.

Three things you must internalize:

| Concept | What it really is |
|---|---|
| **Working Directory** | The actual files on your disk right now |
| **Staging Area (Index)** | A draft of your *next* commit; you build it up file by file |
| **Repository (.git)** | The permanent, immutable history; a graph of snapshots |

**Critical correction of a common misconception:** a commit is **not** a diff. Git stores a **full snapshot** of your entire project's file tree at that point (though it's smart about not duplicating unchanged files; it just points to the same blob). Diffs are *computed on the fly* for display purposes (`git diff`, `git log -p`). This is why Git can check out any commit instantly regardless of history size, and why operations like rebase/cherry-pick work by replaying snapshots, not stacking patches blindly.

Everything in `.git` is one of four object types, all addressed by SHA-1/SHA-256 hash of their content:
- **blob**; file contents
- **tree**; a directory listing (points to blobs and other trees)
- **commit**; points to one tree (the snapshot) + parent commit(s) + metadata
- **tag**; a named pointer to a commit (annotated tags are their own object)

### Hands-on lab

```bash
cd level-0
git init demo && cd demo
echo "hello devops" > app.txt
git add app.txt
git commit -m "initial commit"

# Now look INSIDE .git: this is the part most people never do
find .git/objects -type f
git cat-file -p HEAD                       # the commit object
git cat-file -p HEAD^{tree}                 # the tree it points to
git cat-file -p $(git rev-parse HEAD:app.txt)   # the actual blob content
```

**Checkpoint questions:**
- You just saw a commit object print out. What three things did it reference?
- If you change one line in a 500-file repo and commit, does Git store 500 new blobs or 1?

<details><summary>Answers</summary>

- A commit object references: a **tree** (root snapshot), a **parent** commit hash (none, since this is the first commit), and metadata (author, committer, timestamp, message).
- Only **1** new blob (the changed file). The tree objects for unchanged directories are also reused unchanged; Git structurally shares everything that didn't change. This is why Git repos scale well even with huge histories.
</details>

### DevOps angle
This model is *why* Git works so well as the backbone of GitOps (ArgoCD, Flux): the entire desired-state of your cluster/infra at any commit is a **complete, addressable snapshot**; not an accumulated diff; so "sync to commit X" is unambiguous and reproducible.

---

## Level 1: Local Basics: The Daily Loop

**Knowledge-gap questions:**
1. What's the actual difference between `git add .` and `git add -A`?
2. Does `git status` read from disk, the index, or both?
3. If you run `git commit` with nothing staged, what happens?

### The concept
The daily loop is: **modify → stage → commit**. `git status` compares three things simultaneously: working directory vs. index, and index vs. last commit (HEAD).

| Command | What it touches |
|---|---|
| `git add <file>` | Working dir → Staging |
| `git commit` | Staging → Repository (creates new commit, moves HEAD/branch pointer) |
| `git status` | Read-only comparison of all three |
| `git diff` | Working dir vs. Staging (unstaged changes) |
| `git diff --staged` | Staging vs. last commit (what *will* be committed) |
| `git log` | Walks the commit graph from HEAD backwards |

### Hands-on lab

```bash
cd ~/git-mastery && mkdir level-1 && cd level-1
git init infra-repo && cd infra-repo

cat > main.tf << 'EOF'
resource "aws_s3_bucket" "logs" {
  bucket = "paro-cyber-logs"
}
EOF
git status                       # untracked file
git add main.tf
git status                       # staged, ready to commit
git diff --staged                # see exactly what will be committed
git commit -m "add s3 bucket for logs"

# Now make TWO changes: one you want, one you don't
echo 'resource "aws_s3_bucket" "artifacts" { bucket = "paro-artifacts" }' >> main.tf
echo "DEBUG=true" > .env.local
git status
git add main.tf                  # stage ONLY the intended file
git status                       # .env.local still untracked; good
git commit -m "add artifacts bucket"
git log --oneline --graph --all
```

**Checkpoint questions:**
- Why did staging `main.tf` alone (not `git add .`) matter here in a real infra repo?
- What does `git diff --staged` show you that plain `git diff` doesn't?

<details><summary>Answers</summary>

- Because `.env.local` likely contains a local secret/debug flag that has no business being committed. `git add .` is a habit that causes secret leaks and accidental commits in real teams; always review `git status`/`git diff` before staging blindly.
- `git diff` shows unstaged changes (working dir vs index). `git diff --staged` shows exactly what's queued for the next commit (index vs HEAD); the actual diff that will become permanent history.
</details>

### DevOps angle
In CI pipelines, "clean tree" checks (`git status --porcelain`) are used to fail builds if generated files (Terraform `.tfstate`, build artifacts) got accidentally committed. Understanding the three-tree model is what lets you write a pre-commit hook or CI gate that actually enforces this correctly.

---

## Level 2: Branching: Cheap Pointers, Not Copies

**Knowledge-gap questions:**
1. When you create a branch, does Git copy all your files into a new folder?
2. What *is* a branch, technically?
3. What's the difference between `git branch <name>` and `git switch -c <name>` (or `git checkout -b <name>`)?

### The concept
A branch is **a 40/64-character file containing one commit hash**. That's it. `.git/refs/heads/main` literally just contains a SHA. Creating a branch is instant and cheap because no files are copied; Git just writes a new pointer.

`HEAD` is a pointer to *the branch you're currently on* (usually). When you commit, Git creates a new commit object, then moves your current branch pointer to it.

```
main:    A---B---C          <- refs/heads/main (a file with C's hash)
                  ^
                 HEAD        <- refs/HEAD (points to "main")
```

When you branch and commit:
```
main:    A---B---C
                   \
feature:            D---E   <- refs/heads/feature
                         ^
                        HEAD
```

### Hands-on lab

```bash
cd ~/git-mastery/level-1/infra-repo   # reuse repo

git branch                              # list branches
git switch -c feature/add-vpc           # create + switch (modern syntax)
# older equivalent: git checkout -b feature/add-vpc

cat > vpc.tf << 'EOF'
resource "aws_vpc" "main" { cidr_block = "10.0.0.0/16" }
EOF
git add vpc.tf
git commit -m "add vpc module"

git switch main
ls                                       # vpc.tf is GONE; proof branches isolate work
git switch feature/add-vpc
ls                                       # it's back

git log --oneline --graph --all          # visualize the divergence
cat .git/refs/heads/feature/add-vpc      # literally just a commit hash
```

**Checkpoint questions:**
- `vpc.tf` disappeared when you switched to `main`. Was it deleted from your disk permanently?
- Why is branching in Git so much cheaper than in older tools like SVN?

<details><summary>Answers</summary>

- No; Git swapped the working directory contents to match the `main` branch's snapshot. The file still exists in the `feature/add-vpc` commit; it's fully recoverable by switching back.
- Because a branch is just a pointer (a few bytes), not a full copy of the codebase. SVN-style branching often meant copying entire directory trees on the server.
</details>

### DevOps angle
This is the entire foundation of trunk-based development and feature-branch CI: every PR/MR is cheap to spin up because it's just a pointer + a few new commits, not a duplicated repo. This is also why you can have hundreds of ephemeral branches in a GitOps repo without storage blowing up.

---

## Level 3: Undoing Things Safely

**Knowledge-gap questions:**
1. What's the actual difference between `git reset` and `git revert`? Which one is safe to use on a shared branch, and why?
2. What does `--soft`, `--mixed`, and `--hard` mean on `git reset`?
3. If you `git reset --hard` and lose a commit, is it gone forever?

### The concept

| Command | Effect | Safe on shared/pushed branches? |
|---|---|---|
| `git restore <file>` | Discards working-dir changes to a file | Yes (only touches your local uncommitted work) |
| `git reset --soft <commit>` | Moves branch pointer, keeps changes staged | Only if not yet pushed |
| `git reset --mixed <commit>` (default) | Moves branch pointer, unstages changes, keeps in working dir | Only if not yet pushed |
| `git reset --hard <commit>` | Moves branch pointer, **discards all changes** | **Dangerous**; rewrites history |
| `git revert <commit>` | Creates a **new commit** that undoes a previous one | **Yes, always safe on shared branches** |

The golden rule: **never rewrite history that's already been pushed and might be pulled by teammates** (reset, rebase, force-push). If it's shared, use `revert`; it adds to history instead of rewriting it.

And critically: `--hard` reset "losing" a commit almost never means permanently gone; Git doesn't garbage-collect unreferenced commits immediately (default ~90 days), and `git reflog` tracks every place HEAD has pointed.

### Hands-on lab

```bash
cd ~/git-mastery && mkdir level-3 && cd level-3
git init undo-lab && cd undo-lab
echo "v1" > config.yaml && git add . && git commit -m "v1"
echo "v2" > config.yaml && git add . && git commit -m "v2"
echo "v3 - broken deploy config" > config.yaml && git add . && git commit -m "v3 - BROKEN"

git log --oneline

# Scenario A: this was already pushed to origin/main and teammates pulled it.
# Safe fix: revert
git revert HEAD --no-edit
git log --oneline               # notice: history grows forward, nothing erased
cat config.yaml                 # back to v2 content

# Scenario B: this was a LOCAL-only mistake, never pushed
git reset --hard HEAD~1         # blow away the revert commit itself
git log --oneline

# Now recover using reflog as a safety net
git reflog                      # shows every HEAD movement, including the "lost" commit
git reset --hard HEAD@{1}       # jump back using the reflog reference
git log --oneline
```

**Checkpoint questions:**
- You force-pushed a `reset --hard` to a shared branch by accident. A teammate already pulled the old history. What breaks for them?
- Why does `revert` create a *new* commit instead of removing the bad one?

<details><summary>Answers</summary>

- Their local branch now diverges from the rewritten remote history. Their next `git pull` will either create a confusing merge of two unrelated histories or fail/warn depending on their pull strategy; this is the classic "history rewrite chaos" that breaks team trust in force-push. Recovery requires everyone to `fetch` + `reset --hard origin/main` and potentially lose local work.
- Because shared history should never be mutated once others may have based work on it. A revert commit is additive and auditable; the mistake AND its correction both remain visible in history, which matters for compliance/audit trails in infra repos.
</details>

### DevOps angle
In production infra repos (Terraform, K8s manifests under GitOps), **you almost always revert, never reset --hard + force-push**, because ArgoCD/Flux and your teammates are watching that branch live. A bad `terraform apply` from a reset history rewrite can desync your entire cluster's source of truth.

---

## Level 4: Remotes & Collaboration

**Knowledge-gap questions:**
1. What's the difference between `git fetch` and `git pull`?
2. What does `origin/main` (with the slash) actually represent locally?
3. Why can `git push` be rejected even though your code compiles fine?

### The concept

A **remote** is just a named URL (`origin` is a convention, not magic). Your local repo keeps **remote-tracking branches** (`origin/main`) as a local snapshot of what the remote looked like *at your last fetch*; they update only when you fetch/pull/push, never automatically.

`git pull` = `git fetch` + `git merge` (or `rebase`, if configured) in one step. This is why `pull` can be surprising; it silently does two operations, one of which (merge) can create a merge commit or conflict you weren't expecting.

```
Before fetch:      origin/main (stale, your last known view of remote)
git fetch:         updates origin/main to match actual remote; YOUR files untouched
git merge:         actually integrates origin/main into your current branch; files change
```

### Hands-on lab (simulate a remote locally: no GitHub needed for this drill)

```bash
cd ~/git-mastery && mkdir level-4 && cd level-4
git init --bare origin.git                       # simulate a "GitHub" remote

git clone origin.git dev-a
git clone origin.git dev-b

cd dev-a
echo "pipeline: v1" > .gitlab-ci.yml
git add . && git commit -m "add ci pipeline"
git push origin main

cd ../dev-b
git fetch origin
git log --oneline origin/main         # you can SEE it without merging yet
git status                            # your local main hasn't moved
git pull                              # now actually integrate it
cat .gitlab-ci.yml

# Now simulate the classic rejected push
echo "stage: build" >> .gitlab-ci.yml
git add . && git commit -m "dev-b adds build stage"

cd ../dev-a
echo "stage: test" >> .gitlab-ci.yml
git add . && git commit -m "dev-a adds test stage"
git push origin main                  # SUCCEEDS; dev-a pushed first

cd ../dev-b
git push origin main                  # REJECTED; non-fast-forward
git fetch origin
git log --oneline --graph --all       # see the divergence
git pull                              # integrate, resolve if needed
git push origin main                  # now succeeds
```

**Checkpoint questions:**
- Why did `dev-b`'s push get rejected; what rule was being enforced?
- What would `git fetch` alone have changed in your working directory? (Trick question.)

<details><summary>Answers</summary>

- Git enforces that pushes must be **fast-forwards** by default: your local branch must contain the remote's current tip as an ancestor. dev-b's local history didn't include dev-a's newly pushed commit, so pushing would silently discard it; Git refuses and forces you to integrate first.
- Nothing in your working directory changes on `fetch`; it only updates the remote-tracking ref (`origin/main`) and downloads new objects. This is exactly why `fetch` is always safe to run.
</details>

### DevOps angle
This is the mechanism behind branch protection rules in GitHub/GitLab ("require branches to be up to date before merging"); they're just enforcing the fast-forward rule at the platform level, on top of what Git already does locally.

---

## Level 5: Merge Conflicts (On Purpose)

**Knowledge-gap questions:**
1. What actually triggers a conflict; is it two people editing the same file, or something more specific?
2. What do `<<<<<<<`, `=======`, `>>>>>>>` each mean?
3. After resolving a conflict, do you `git commit` or something else?

### The concept
A conflict happens only when Git **cannot automatically decide** how to combine two changes to the *same lines* (or one side modifies, the other deletes) of the same file. Two people editing *different lines* of the same file merges cleanly; that surprises people who assume "same file = conflict."

During a conflict, Git pauses mid-merge and writes conflict markers directly into the file:
```
<<<<<<< HEAD              (your current branch's version)
replicas: 3
=======
replicas: 5
>>>>>>> feature/scale-up  (the branch being merged in)
```
You edit the file to the correct final state, remove the markers, `git add` the file (this tells Git "conflict resolved"), then `git commit` (or `git merge --continue`) to finalize the merge commit.

### Hands-on lab

```bash
cd ~/git-mastery && mkdir level-5 && cd level-5
git init conflict-lab && cd conflict-lab

cat > deployment.yaml << 'EOF'
apiVersion: apps/v1
kind: Deployment
spec:
  replicas: 2
EOF
git add . && git commit -m "initial deployment"

git switch -c feature/scale-up
sed -i 's/replicas: 2/replicas: 5/' deployment.yaml
git commit -am "scale up for load test"

git switch main
sed -i 's/replicas: 2/replicas: 3/' deployment.yaml
git commit -am "bump baseline replicas"

git merge feature/scale-up          # CONFLICT; same line, both sides changed

git status                          # shows "both modified: deployment.yaml"
cat deployment.yaml                 # see the markers

# Resolve it: decide the real answer (let's say ops wants 5)
cat > deployment.yaml << 'EOF'
apiVersion: apps/v1
kind: Deployment
spec:
  replicas: 5
EOF
git add deployment.yaml
git commit -m "merge: resolve replica count conflict, use 5"
git log --oneline --graph --all
```

**Checkpoint questions:**
- If you'd instead edited two *different* keys in the YAML on each branch, would you have gotten a conflict?
- What's the danger of using `git merge --strategy-option ours` blindly to "make conflicts go away"?

<details><summary>Answers</summary>

- No; Git's line-based 3-way merge would auto-combine non-overlapping line changes without any conflict at all.
- `-X ours` silently discards the incoming branch's conflicting changes without you ever reviewing them. In an infra repo this can silently drop someone's security fix or scaling change; always resolve conflicts by reading both sides, not by auto-picking one.
</details>

### DevOps angle
Merge conflicts in `values.yaml`/Helm charts and Terraform `.tf` files are extremely common in platform teams. Knowing to read *both* sides and understanding *why* a conflict triggered (not just mechanically deleting markers) prevents silently reverting a teammate's infra fix.

---

## Level 6: Rebase, Squash, Cherry-Pick

**Knowledge-gap questions:**
1. What does rebase actually *do* differently from merge, at the commit-graph level?
2. Why is rebase considered "rewriting history" but merge isn't?
3. What is `cherry-pick` used for that a merge/rebase can't easily do?

### The concept

**Merge** preserves both histories and adds a new merge commit joining them:
```
main:     A---B---C-------M
                \         /
feature:         D---E---
```

**Rebase** takes your commits and **replays them one by one on top of** the new base; it doesn't combine histories, it rewrites your branch's commits as if you'd started from the latest point:
```
Before:  main: A---B---C     feature: A---D---E
After rebase:  A---B---C---D'---E'   (D' and E' are NEW commits, different hashes)
```

This is why rebase = history rewrite: `D` and `E` are literally destroyed and replaced by `D'`/`E'` with new hashes. **Never rebase commits that have already been pushed and pulled by others**; same rule as reset --hard.

**Interactive rebase** (`git rebase -i`) lets you edit, reorder, squash, or drop commits before they're shared; the standard way to clean up a messy local feature branch into a readable PR history.

**Cherry-pick** takes ONE specific commit from anywhere and replays it onto your current branch; useful for hotfix backports (e.g., pulling a security patch from `main` into a `release/1.2` branch without merging everything else).

### Hands-on lab

```bash
cd ~/git-mastery && mkdir level-6 && cd level-6
git init rebase-lab && cd rebase-lab
echo "base" > README.md && git add . && git commit -m "init"

git switch -c feature/cleanup
echo "step 1" >> README.md && git commit -am "wip: start feature"
echo "step 2" >> README.md && git commit -am "wip: debug logging"
echo "step 3" >> README.md && git commit -am "wip: fix typo"
echo "step 4" >> README.md && git commit -am "actual working feature"

git log --oneline                      # 4 messy WIP commits

# Interactive rebase to squash into ONE clean commit before opening a PR
git rebase -i HEAD~4
# In the editor: keep first as "pick", change other 3 to "squash" (or "s")
# Then write one clean final commit message like:
# "add structured logging to payment service"

git log --oneline                      # now 1 clean commit; history rewritten

# --- Cherry-pick drill ---
git switch main
git switch -c release/1.0
git log --oneline --all --graph

git switch main
echo "CVE FIX: sanitize input" >> README.md
git commit -am "security: fix input sanitization (CVE-2026-XXXX)"
HOTFIX_SHA=$(git rev-parse HEAD)

git switch release/1.0
git cherry-pick $HOTFIX_SHA             # pull ONLY the security fix into the release branch
git log --oneline
```

**Checkpoint questions:**
- After the interactive rebase, do the original 4 WIP commits still exist anywhere (reflog aside)?
- Why is cherry-pick better than merging `main` into `release/1.0` for a hotfix backport?

<details><summary>Answers</summary>

- No; they're replaced by the new squashed commit with a fresh hash. They're recoverable via `git reflog` for a while, but they no longer exist on any branch.
- Merging `main` into `release/1.0` would pull in *everything* that's happened on main since the branches diverged; unrelated features, WIP, etc. Cherry-pick grabs exactly one self-contained change, keeping the release branch minimal and predictable.
</details>

### DevOps angle
"Squash and merge" in GitHub/GitLab PR settings is literally this interactive-rebase-then-merge pattern automated. Cherry-picking security patches into release branches is a standard practice in any team running maintained release lines (LTS branches, hotfix branches) alongside active development.

---

## Level 7: Team Workflows: Gitflow vs. Trunk-Based vs. GitHub Flow

**Knowledge-gap questions:**
1. What problem is Gitflow solving that trunk-based development deliberately avoids?
2. Why do most high-velocity DevOps/cloud-native teams prefer trunk-based development over Gitflow?
3. What is a "feature flag" and why does it matter to this discussion?

### The concept

| Model | Structure | Best for |
|---|---|---|
| **Gitflow** | `main` (prod) + `develop` + `feature/*` + `release/*` + `hotfix/*` | Scheduled releases, versioned software (e.g., installed products), multiple versions in production simultaneously |
| **Trunk-based** | One long-lived branch (`main`/`trunk`), short-lived feature branches merged in fast (hours/days, not weeks) | Continuous deployment, cloud-native, SaaS, microservices; matches CI/CD philosophy |
| **GitHub Flow** | `main` + short PR branches, deploy from `main` continuously | Simpler middle ground; most common default for teams doing continuous delivery |

Gitflow's complexity (5 branch types, merge chains) made sense for infrequent, versioned releases (e.g., desktop software). For teams doing continuous deployment to cloud infra; most DevOps contexts; that overhead actively fights against fast, small, low-risk changes. Trunk-based teams instead rely on **feature flags** to hide incomplete work behind a toggle, so they can merge to `main` (and deploy) continuously without exposing unfinished features to users.

### Hands-on lab

Simulate a trunk-based PR workflow (as you'd do on GitHub):

```bash
cd ~/git-mastery && mkdir level-7 && cd level-7
git init --bare team-repo.git
git clone team-repo.git you && cd you
echo "app v1" > app.py && git add . && git commit -m "init"
git push origin main

git switch -c feature/add-healthcheck
cat >> app.py << 'EOF'
def healthcheck():
    return "ok"
EOF
git commit -am "add healthcheck endpoint"
git push origin feature/add-healthcheck    # push the BRANCH, not main; this is the PR branch

# Simulate what a "PR merge" button does on GitHub: fetch + merge --no-ff (keeps a merge commit for traceability)
git switch main
git merge --no-ff feature/add-healthcheck -m "Merge PR #1: add healthcheck endpoint"
git push origin main
git branch -d feature/add-healthcheck       # delete local branch after merge, like GitHub auto-deletes remote branch
git log --oneline --graph --all
```

**Checkpoint questions:**
- Why did we use `--no-ff` (no fast-forward) instead of letting Git fast-forward `main` silently?
- If your team deploys straight from `main` on every merge, what does that imply about how big/small each PR should be?

<details><summary>Answers</summary>

- `--no-ff` forces a merge commit even when a fast-forward is possible, preserving a visible "this was a distinct feature branch, merged at this point" marker in history; this is exactly what GitHub's "Merge pull request" button does, so PR boundaries stay visible in `git log`.
- PRs should be small and independently deployable/safe; since merging IS deploying (or triggers deploy), giant PRs become giant, risky, hard-to-rollback production changes. This is the cultural discipline trunk-based development requires.
</details>

### DevOps angle
This directly maps to your GitOps setup: ArgoCD/Flux watching `main` means every merge is a live sync to the cluster. Branch protection (required reviews, required CI passing, required up-to-date branch) on `main` is how teams keep trunk-based development safe.

---

## Level 8: Tags, Releases & Semantic Versioning (CI/CD Triggers)

**Knowledge-gap questions:**
1. What's the difference between a lightweight tag and an annotated tag?
2. Why would a CI/CD pipeline be configured to trigger specifically on tags matching `v*.*.*` rather than on every push to main?
3. Can a tag be moved/deleted? Should it be?

### The concept

- **Lightweight tag**: just a named pointer to a commit; no extra metadata. `git tag v1.0.0`
- **Annotated tag**: a full Git object with tagger name, date, message, and (optionally) a GPG signature; the recommended kind for releases. `git tag -a v1.0.0 -m "message"`

Semantic Versioning (`MAJOR.MINOR.PATCH`) gives tags meaning that automation can act on: a `v2.0.0` tag signals a breaking change, `v1.4.0` a new backward-compatible feature, `v1.4.1` a patch. CI/CD pipelines commonly trigger container image builds, Helm chart publishes, or Terraform module version bumps specifically on annotated version tags; decoupling "code merged" from "official release published."

### Hands-on lab

```bash
cd ~/git-mastery/level-7/you
echo "v1.1 feature" >> app.py && git commit -am "add feature X"

git tag -a v1.0.0 -m "First stable release"
git tag lightweight-marker                     # lightweight, for comparison

git show v1.0.0                                 # notice: shows tagger, date, message, THEN the commit
git show lightweight-marker                      # shows only the commit; no separate tag metadata

git push origin v1.0.0                           # tags are NOT pushed automatically with git push!
git push origin --tags                           # push all tags at once

git tag -l "v*"                                   # list matching tags; this is what CI trigger patterns match on
git log --oneline --decorate                      # tags show up inline in history
```

**Checkpoint questions:**
- Why does `git push` not push tags by default; what does that protect against?
- If you accidentally tag the wrong commit as `v1.0.0` and it's already public, what's the safe fix?

<details><summary>Answers</summary>

- Because tags are often meant to be deliberate release markers, not incidental side effects of a routine push; Git requires you to explicitly opt in (`--tags` or naming the tag) so releases are intentional, not accidental.
- Don't delete and re-push the same tag if anyone may have already pulled/built from it (that silently changes what `v1.0.0` means retroactively; dangerous for reproducibility). Instead, tag the correct commit as `v1.0.1` and communicate that `v1.0.0` was bad. If it's truly private/unpublished, `git tag -d v1.0.0` then re-tag is fine.
</details>

### DevOps angle
This is exactly how most container/Helm/Terraform module release pipelines work: `on: push: tags: ['v*.*.*']` in GitHub Actions, GitLab CI `rules: if: $CI_COMMIT_TAG`, triggering `docker build -t app:$CI_COMMIT_TAG`. Immutable, well-formed tags are what make artifact provenance and rollback ("redeploy exactly v2.3.1") possible.

---

## Level 9: Hooks, `.gitignore`, `.gitattributes` & Repo Hygiene

**Knowledge-gap questions:**
1. Where do Git hooks live, and do they get pushed/pulled with the repo by default?
2. What's the actual matching syntax difference between `*.tfstate` and `**/tfstate/*` in `.gitignore`?
3. What problem does `.gitattributes` solve that `.gitignore` can't?

### The concept

**Hooks** live in `.git/hooks/`; scripts Git runs automatically at specific points (`pre-commit`, `pre-push`, `commit-msg`, `post-merge`, etc.). Critically: **`.git/hooks/` is NOT tracked by Git and NOT shared via clone/push/pull**; this is why teams use a shared tool like `pre-commit` (the framework) or `husky` (Node) to install consistent hooks via a tracked config file (`.pre-commit-config.yaml`) that runs on every teammate's machine after they run a setup command.

**`.gitignore`** prevents files from being tracked (patterns match paths):
- `*.tfstate`; matches any file ending in `.tfstate`, anywhere
- `secrets/`; ignores the whole directory
- `!important.tfstate`; negation, un-ignores a specific exception

**`.gitattributes`** controls *how* Git treats files it already tracks; line-ending normalization (`* text=auto`), marking files as binary so diffs don't try to show garbage, or triggering Git LFS for large files (`*.psd filter=lfs`).

### Hands-on lab

```bash
cd ~/git-mastery && mkdir level-9 && cd level-9
git init hooks-lab && cd hooks-lab

cat > .gitignore << 'EOF'
*.tfstate
*.tfstate.backup
.terraform/
.env
*.log
EOF

cat > .gitattributes << 'EOF'
* text=auto eol=lf
*.png binary
*.bin filter=lfs diff=lfs merge=lfs -text
EOF

git add .gitignore .gitattributes
git commit -m "add gitignore and gitattributes"

# Prove the ignore works
mkdir .terraform && touch .terraform/plugin.bin
echo "AWS_SECRET=xxxx" > .env
git status                             # neither shows up; good

# Build a real pre-commit hook that blocks committing secrets/state files
cat > .git/hooks/pre-commit << 'EOF'
#!/bin/bash
if git diff --cached --name-only | grep -E '\.env$|\.tfstate$'; then
  echo "BLOCKED: attempting to commit a secrets/state file."
  exit 1
fi
EOF
chmod +x .git/hooks/pre-commit

echo "leaked" > oops.env
git add oops.env --force            # force past .gitignore to simulate a mistake
git commit -m "oops"                # hook should REJECT this
```

**Checkpoint questions:**
- Why did the hook still need `git add --force` to even test it; what does that tell you about layered protection?
- Since `.git/hooks` isn't tracked, how would you make sure your ENTIRE team enforces this same pre-commit check?

<details><summary>Answers</summary>

- Because `.gitignore` already blocked normal staging of `.env` files; you had to deliberately override it, which mirrors real life: `.gitignore` stops accidents, hooks stop deliberate-but-mistaken actions, and code review is the final layer. Defense in depth.
- Use the `pre-commit` framework (a `.pre-commit-config.yaml` file that IS tracked in the repo) or a CI-side secret-scanning step (e.g., gitleaks/truffleHog in your pipeline) as a backstop; since local hooks are opt-in per developer, CI enforcement is the only guaranteed gate.
</details>

### DevOps angle
This is core DevSecOps: secret-scanning hooks + CI gates (gitleaks, git-secrets, truffleHog) are standard in any pipeline handling cloud credentials. `.gitattributes` + Git LFS matters the moment your repo starts tracking large binaries (Terraform provider caches, ML models, container layer artifacts) that would otherwise bloat clone times for the whole team.

---

## Level 10: DevOps-Native Git: GitOps, Bisect, Worktrees, Submodules, Signed Commits

**Knowledge-gap questions:**
1. In a GitOps model (ArgoCD/Flux), what role does the Git repo play that's different from a normal app repo?
2. What does `git bisect` automate, and when would you reach for it over just reading logs?
3. What's the actual difference between a submodule and a monorepo directory?

### The concept

**GitOps**: your Git repo *is* the declared desired-state of your infrastructure/cluster. A controller (ArgoCD/Flux) continuously diffs live cluster state against the repo's HEAD and reconciles. This means: `git revert` = instant, audited rollback of production. `git log` = your deployment history and audit trail, for free. Branch protections = your deployment approval gates.

**`git bisect`**: binary search across commit history to find the exact commit that introduced a bug/regression, by automatically checking out midpoints and asking you (or a script) "good or bad?"; turning an O(n) manual hunt into O(log n).

**Worktrees** (`git worktree add`): check out multiple branches simultaneously into separate directories from ONE `.git` repo; useful when you need to urgently patch `release/1.2` without stashing your in-progress work on `feature/x`.

**Submodules**: a repo-inside-a-repo, pinned to a specific commit; genuinely separate history, useful for shared Terraform modules across many infra repos. Contrast with a **monorepo**, where everything lives in one shared history/directory tree (simpler, but couples release cadence across teams).

**Signed commits** (`git commit -S`, GPG/SSH signing): cryptographically prove *this specific person* authored *this specific commit*; increasingly required in supply-chain-security-conscious orgs (SLSA, SBOM-adjacent practices) to prove provenance of infra changes.

### Hands-on lab

```bash
cd ~/git-mastery && mkdir level-10 && cd level-10
git init bisect-lab && cd bisect-lab

# Build 10 commits, one of which secretly breaks something
for i in $(seq 1 10); do
  echo "version $i" > VERSION
  if [ $i -eq 7 ]; then
    echo "BROKEN_FLAG=true" >> config.sh   # the "bug" is introduced here
  fi
  git add . && git commit -m "release step $i"
done

git log --oneline

git bisect start
git bisect bad HEAD                          # current state is broken
git bisect good $(git log --oneline | tail -1 | cut -d' ' -f1)   # first commit was fine

# Git now checks out a midpoint for you: inspect and tell it good/bad
cat config.sh 2>/dev/null || echo "no config.sh yet"
git bisect good     # or: git bisect bad   -- repeat based on what you see, following Git's prompts

# once done:
git bisect reset

# --- Worktree drill ---
git worktree add ../hotfix-1.2 main
ls ../hotfix-1.2                              # a second, independent working directory, same .git history
git worktree list
git worktree remove ../hotfix-1.2
```

**Checkpoint questions:**
- Why is `git bisect` dramatically faster than manually checking out commits one at a time in a 500-commit history?
- In GitOps, why does "audited rollback" matter more than it would for a normal app deploy button?

<details><summary>Answers</summary>

- Binary search: each `good`/`bad` answer halves the remaining search space, so a 500-commit history needs at most ~9 checks (log2 500 ≈ 9), versus up to 500 manual checks worst-case.
- Because the rollback IS a Git operation (revert/reset a commit) rather than an opaque button click in a deploy UI; every rollback is automatically tied to a commit hash, an author, a timestamp, and a diff, satisfying audit/compliance requirements without extra tooling.
</details>

### DevOps angle
This level is essentially "what separates someone who uses Git to someone who runs Git-driven infrastructure." ArgoCD App-of-Apps patterns, Flux Kustomizations, ephemeral PR-preview environments; all of it is built directly on the primitives from Levels 0–9, applied at the level of "the repo IS the system," which is the whole DevOps/platform-engineering thesis around GitOps.

---

## The Cheat Sheet

### Commands by daily frequency

```
# THE LOOP (use constantly)
git status                     # what's changed
git add <file> / git add -p    # stage (interactively, hunk by hunk, with -p)
git commit -m "msg"            # snapshot
git diff / git diff --staged   # review before you commit
git log --oneline --graph --all   # visualize

# BRANCHING (multiple times a day)
git switch -c <name>           # new branch
git switch <name>               # change branch
git branch -d <name>            # delete merged branch
git merge <branch>               # bring branch in (adds a merge commit)
git rebase <branch>              # replay your commits onto branch (rewrites history)

# REMOTES (start/end of work session)
git fetch                        # check for updates, don't touch my files
git pull                         # fetch + merge/rebase, touches my files
git push                         # send my commits
git push -u origin <branch>      # first push of a new branch, sets tracking

# UNDO (when things go wrong)
git restore <file>                # discard uncommitted changes to a file
git restore --staged <file>       # unstage (keep the edit)
git reset --soft HEAD~1           # undo last commit, keep changes staged
git revert <commit>                # SAFE undo for shared history
git reflog                         # your safety net; nothing is really gone

# INSPECTION (debugging, audits)
git log -p <file>                  # full history of one file
git blame <file>                   # who changed each line, and when
git bisect start/good/bad          # binary-search a regression
git show <commit>                   # inspect a specific commit fully
```

### Mnemonics / tricks to actually remember these

- **"add, commit, push" = "stage, save, share"**; three completely separate scopes (index / local repo / remote repo). If something "isn't showing up" for a teammate, work backward through these three in order.
- **fetch = look, pull = look + touch.** Fetch is always safe because it never touches your working directory. If you're nervous about `pull` surprising you, always `fetch` then `log origin/main` first, then decide.
- **Merge keeps, rebase replaces.** Merge preserves both timelines and stitches them (nothing destroyed, extra "joint" commit). Rebase literally creates brand-new commits with new hashes and throws away the old ones (destructive to old hashes); "Re-BASE" = give your commits a new BASE/foundation, at the cost of the old ones.
- **HEAD is "you are here."** It's just a pointer to a pointer (branch), 99% of the time. `HEAD~1` = "one commit before where I am." `HEAD^` = same thing, parent commit. `HEAD@{1}` (with braces) = reflog syntax, "where HEAD was one move ago"; totally different from `HEAD~1`.
- **Detached HEAD isn't scary.** It just means "you're looking at a commit directly, not through a branch name." Any new commits here need a `git switch -c <newbranch>` immediately or they become orphaned and eventually garbage collected.
- **`--soft` / `--mixed` / `--hard` = how far back you're peeling.** soft = just move the label (branch pointer). mixed (default) = move the label + unstage. hard = move the label + unstage + wipe working directory. Each one does strictly more than the last; like peeling one, two, or three layers off an onion.
- **Revert is "apologize forward," reset is "pretend it never happened."** On a shared branch, always apologize forward.
- **`git add -p`** is the single highest-leverage habit for clean commits; it lets you stage *part* of a file's changes, hunk by hunk, forcing you to actually review every line before it becomes permanent history.
- **Tags don't ride along with `push`.** Remember it as "code goes home automatically, releases need an invitation" (`git push --tags`).
- **Conflict markers read top-to-bottom as "mine, then theirs":** `<<<<<<< HEAD` (yours) always comes before `=======` before `>>>>>>> branch-name` (theirs); HEAD is always on top because it's "where you are."

---

## Suggested Order of Attack

1. Do **Levels 0–4** back to back in one sitting; they build the mental model everything else depends on.
2. Do **Levels 5–6** together; conflicts and rebase are two sides of the same "integrating divergent work" coin.
3. Do **Levels 7–8** with a real (throwaway) GitHub repo instead of local bare repos, so you feel the PR-button/branch-protection UI mapping to what you just did in the terminal.
4. Do **Level 9** against one of your real repos (ParoCyber curriculum repo, BreadTrack, or a Cloud Build With Peers team repo); retrofitting `.gitignore`/hooks onto an existing repo is a different skill than greenfield setup.
5. Do **Level 10** last, and specifically try `git bisect` on a real regression next time one of your CloudFormation/Terraform scripts breaks silently; that's the fastest way to make it permanent muscle memory.

**Final self-check (answer honestly, no peeking):**
- Can you explain to someone else, from memory, why a commit is a snapshot and not a diff; and why that matters for how fast `git checkout` is on huge histories?
- Can you explain why `reset --hard` + force-push is dangerous on a shared branch but `revert` isn't?
- Can you explain, in one sentence, what ArgoCD/Flux is actually doing when it "syncs"; in terms of Git primitives?

If any of those are shaky, go back to that level's lab and redo it without looking at the answers first.

---

## Contributing

This track is meant to evolve. If you find a lab that breaks on a newer Git version, want to add a Level 11 (Git LFS deep dive, monorepo tooling, or signed-commit enforcement in CI), or have a sharper mnemonic than the ones here, open a PR or an issue. Suggested contribution flow:

1. Fork the repo and create a branch: `git switch -c fix/level-6-typo`
2. Make your change and commit with a clear message
3. Push and open a pull request describing what you fixed or added

## License

Released under the [MIT License](https://opensource.org/licenses/MIT). Use it, adapt it, teach it to your team, no attribution required (though a star or a shoutout is always appreciated).
