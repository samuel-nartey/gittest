# PulsePay Platform

![CI Pipeline](https://img.shields.io/github/actions/workflow/status/pulsepay-engineering/platform/ci.yml?branch=develop&label=CI&logo=github-actions&logoColor=white)
![Docker Hub](https://img.shields.io/docker/pulls/pulsepay/pulsepay-auth-service?label=Docker%20Pulls&logo=docker)
![License](https://img.shields.io/badge/license-Internal-lightgrey)
![Version](https://img.shields.io/badge/version-1.0.0-blue)
![Platform](https://img.shields.io/badge/platform-Ubuntu%2022.04-orange?logo=ubuntu)
![Status](https://img.shields.io/badge/status-DevOps%20Phase%20Active-yellow)

> **Project Type:** Enterprise DevSecOps Training — Real-World Simulation
> **Squad:** Atlas (DevOps Team)
> **Version:** 1.0.0

---

## How to Read This README

This document is written for **beginner DevOps engineers** who have studied:
Git, GitHub, GitHub Actions, Linux, Docker, Docker Compose, Docker Volumes, Docker Networking.

Every section includes:
- What you are doing and why
- Comments inside every code block explaining each line
- Full source code ready to copy and use

> **Tip for beginners:** Read this top to bottom on your first pass. Do not skip sections — each one builds on the previous.

---

## Table of Contents

1. [Project Scenario — PulsePay Inc.](#1-project-scenario--pulsepay-inc)
2. [Repository Structure](#2-repository-structure)
3. [Your Role as DevOps Engineer](#3-your-role-as-devops-engineer)
4. [Prerequisites — Linux Server Setup](#4-prerequisites--linux-server-setup)
5. [Git & GitHub Organization Setup](#5-git--github-organization-setup)
6. [Branching Strategy & Workflow](#6-branching-strategy--workflow)
7. [Application Architecture](#7-application-architecture)
8. [Dockerfiles — Full Source Code](#8-dockerfiles--full-source-code)
9. [Docker Compose — Full Source Code](#9-docker-compose--full-source-code)
10. [Docker Hub — Image Publishing](#10-docker-hub--image-publishing)

---

## 1. Project Scenario — PulsePay Inc.

### 1.1 Who is PulsePay?

**PulsePay Inc.** is a Series B fintech startup headquartered in Accra, Ghana, with engineering hubs in Lagos and London.

The company provides a **digital wallet and cross-border payment platform** for individuals and SMEs across West Africa and the African diaspora. PulsePay processes over **80,000 transactions daily** and is contractually bound to a **99.9% uptime SLA** with its banking partners.

| Business Detail | Value |
|---|---|
| Industry | Fintech / Payments |
| Users | 80,000+ daily active users |
| Compliance | PCI-DSS, GDPR, Bank of Ghana licensing |
| Uptime SLA | 99.9% contractual obligation |
| Consequence of breach | Regulatory fines + direct revenue loss |

---

### 1.2 Why DevSecOps at PulsePay?

PulsePay handles **real money**. This means:

- A misconfigured container that leaks data = regulatory fine + reputational damage
- A broken deployment that causes downtime = SLA breach + financial penalty
- A committed secret (API key, DB password) = immediate security incident
- A change with no review = potential fraud or system corruption

This is why PulsePay enforces strict DevSecOps practices. **Security and automation are not optional — they are contractual obligations.**

---

### 1.3 Why Every Technology in This Stack Exists

> **Beginner note:** People sometimes ask "why do we use all these tools?" Here is the honest answer for each one.

| Technology | Why PulsePay Uses It |
|---|---|
| **Git** | Every change to code, config, or infrastructure is versioned, reversible, and auditable. Mandatory for any financial system. |
| **GitHub & Organizations** | Central platform for team collaboration. Organizations give scoped permissions — not everyone should have access to everything. |
| **GitHub Actions** | Automates testing, security scanning, Docker builds, and deployment. Removes human error from the release process. |
| **Linux (Ubuntu 22.04)** | The operating system running on PulsePay's servers. DevOps engineers must know how to configure, harden, and operate these servers. |
| **Docker** | Each service runs in its own isolated container — same behaviour in dev, staging, and production. No more "works on my machine." |
| **Docker Compose** | Starts all five services together as one coordinated stack. Handles startup order, networking, volumes, and health checks. |
| **Docker Volumes** | Persistent storage for the database. Data survives container restarts and upgrades. Without volumes, every restart wipes the database. |
| **Docker Networking** | An internal bridge network isolates services from the internet. Only the gateway talks to the outside world. |
| **Docker Hub** | The image registry where built container images are stored and versioned. The deployment server pulls from Docker Hub — it never builds locally. |

---

### 1.4 The Engineering Context

The backend development team (**Squad Orion**) has completed the application code for PulsePay Platform v1.0. They wrote the application source code, unit tests, and basic (un-hardened) Dockerfiles.

> **HANDOFF NOTICE:** The development phase is complete. You are **Squad Atlas — the DevOps team**. Your responsibility begins now. You do not write application business logic. You **containerize, automate, secure, and ship** what the developers built.

---

## 2. Repository Structure

### 2.1 Application Source Code

> **Where is the application code?**
>
> The application source files were written by Squad Orion (backend developers) and are already present in the repository. **You do not write or modify these files.** Your job as DevOps is to containerize, secure, and ship them.
>
> The key source files are:
>
> | File | Language | Written by | DevOps Action |
> |---|---|---|---|
> | `auth-service/app.py` | Python / Flask | Squad Orion | Containerize — do NOT modify |
> | `auth-service/requirements.txt` | Python deps | Squad Orion | Used by Dockerfile `pip install` |
> | `auth-service/tests/test_auth.py` | pytest | Squad Orion | Run in CI pipeline |
> | `payment-api/src/index.js` | Node.js / Express | Squad Orion | Containerize — do NOT modify |
> | `payment-api/package.json` | Node deps | Squad Orion | Used by Dockerfile `npm ci` |
> | `payment-api/tests/payment.test.js` | Jest | Squad Orion | Run in CI pipeline |
> | `db/init.sql` | SQL schema | Squad Orion | Mount into postgres container via Compose |
>
> These files are committed to the repository. When you clone the repo, they are already there. Do not overwrite them unless the dev team explicitly requests a change.

### 2.2 What the Final Repository Looks Like

> **Beginner note:** Before writing a single line of code, understand the folder structure. This is the blueprint of the entire project.

```
pulsepay-engineering/                     # GitHub Organization (not a folder on your PC)
|
+-- platform/                             # The main repository. Everything lives here.
    |
    +-- auth-service/                     # Authentication microservice (Python)
    |   +-- app.py                        # Main Flask application (Squad Orion — do not modify)
    |   +-- requirements.txt              # Python dependencies list
    |   +-- tests/
    |   |   +-- test_auth.py             # Unit tests (Squad Orion)
    |   +-- Dockerfile                    # YOU harden this (see Section 8)
    |   +-- .dockerignore                 # YOU create this
    |
    +-- payment-api/                      # Payment processing microservice (Node.js)
    |   +-- src/
    |   |   +-- index.js                  # Main Express application (Squad Orion — do not modify)
    |   +-- package.json                  # Node.js dependencies
    |   +-- tests/
    |   |   +-- payment.test.js
    |   +-- Dockerfile                    # YOU harden this
    |   +-- .dockerignore                 # YOU create this
    |
    +-- web-gateway/
    |   +-- nginx.conf                    # YOU write this (see Section 13)
    |
    +-- db/
    |   +-- init.sql                      # Database schema (Squad Orion — do not modify)
    |
    +-- fluent-bit/
    |   +-- fluent-bit.conf               # Log aggregator config (YOU write this)
    |
    +-- scripts/
    |   +-- healthcheck.sh                # Server health monitoring script (YOU write this)
    |
    +-- .github/
    |   +-- workflows/
    |   |   +-- ci.yml                    # CI pipeline (YOU create — runs on every pull request)
    |   |   +-- deploy.yml                # CD pipeline (YOU create — runs on merge to develop/main)
    |   +-- PULL_REQUEST_TEMPLATE.md      # Template shown when anyone opens a PR (YOU create)
    |   +-- CODEOWNERS                    # Enforces who must review what (YOU create)
    |
    +-- docker-compose.yml                # YOU write this — the heart of the stack
    +-- .env.example                      # Template for environment variables (safe to commit)
    +-- .gitignore                        # YOU create this — prevents secrets from being committed
    +-- README.md                         # This file
```

---

### 2.3 The .gitignore File

> **Beginner note:** `.gitignore` tells Git which files to NEVER track. The most important files to ignore are `.env` files — these contain passwords and secrets. If you commit a `.env` file to GitHub, that secret is now public and must be treated as compromised.

**Create this file at the root of the repository before your first commit:**

```gitignore
# =============================================================
# .gitignore — PulsePay Platform
# This file tells Git which files to never track or commit.
# =============================================================

# CRITICAL: Environment files contain secrets
# .env files hold database passwords, API keys, JWT secrets.
# NEVER commit these. Ever. Even "just for testing."
.env
.env.*
# Exception: .env.example is a template with fake values — safe to commit
!.env.example

# Python artifacts
# These are generated automatically when Python runs.
__pycache__/
*.pyc
*.pyo
*.pyd
.venv/
venv/
*.egg-info/

# Node.js
# node_modules is hundreds of megabytes.
# It is recreated from package.json, so never commit it.
node_modules/
npm-debug.log*
yarn-error.log

# Log files
*.log

# OS-generated files
.DS_Store
Thumbs.db

# IDE/Editor files
.vscode/
.idea/
*.swp
```

---

## 3. Your Role as DevOps Engineer

### 3.1 What the Developers Delivered

The backend team (Squad Orion) has handed off the following. **You must not modify the application logic** unless the dev team requests it.

| File/Folder | State | Your Action |
|---|---|---|
| `auth-service/app.py` | Complete | Containerize and test in Compose stack |
| `payment-api/src/index.js` | Complete | Containerize and test in Compose stack |
| `db/init.sql` | Complete | Mount into postgres container via Compose |
| `auth-service/Dockerfile` | Draft — needs hardening | Apply security best practices (Section 8) |
| `payment-api/Dockerfile` | Draft — needs hardening | Apply security best practices (Section 8) |
| `tests/` (both services) | Complete | Ensure CI pipeline runs these automatically |

---

### 3.2 What DevOps Must Build

- [ ] Hardened, production-grade Dockerfiles for all custom services
- [ ] `.dockerignore` files for each service
- [ ] `docker-compose.yml` — the full stack orchestration file
- [ ] Docker Hub repositories and automated image publishing
- [ ] GitHub Actions CI pipeline (lint, test, scan, build, push)
- [ ] GitHub Actions CD pipeline (push to Docker Hub, SSH deploy, smoke test, rollback)
- [ ] GitHub organization, teams, permissions, and branch protection
- [ ] Linux server provisioned, hardened, and ready for deployment
- [ ] Nginx reverse proxy configuration
- [ ] This README and all supporting documentation

---

## 4. Prerequisites — Linux Server Setup

> **Beginner note:** Before any deployment can happen, you need a server to deploy to. This section walks you through provisioning an Ubuntu 22.04 server from scratch. This is real Linux administration work — not theory. You will run every command below on an actual server.
>
> **Where to get a server:** Use any cloud provider (AWS EC2, DigitalOcean Droplet, Google Cloud VM, Azure VM, Hetzner, etc.). A basic 2GB RAM / 2 vCPU instance is sufficient for this project.

---

### 4.1 Initial Server Provisioning

```bash
# STEP 1: Connect to your server as root for initial setup
# Replace YOUR_SERVER_IP with the actual IP address of your server
ssh root@YOUR_SERVER_IP

# STEP 2: Update the package list and upgrade existing packages
# 'apt update' refreshes the list of available packages
# 'apt upgrade -y' installs the latest versions of all installed packages
# The -y flag means "yes to all prompts"
apt update && apt upgrade -y

# STEP 3: Install essential tools
# curl      — tool for making HTTP requests (used to download installers)
# git       — version control (used to clone the repo on the server)
# ufw       — Uncomplicated Firewall (manages which ports are open)
# fail2ban  — blocks IPs that make too many failed SSH login attempts
apt install -y curl git ufw fail2ban

# STEP 4: Install Docker Engine
# This is the official Docker install script — it detects your OS
# and installs the correct version automatically
curl -fsSL https://get.docker.com | bash

# STEP 5: Install Docker Compose plugin
# The 'plugin' version means you use: docker compose (with a space)
# NOT the old: docker-compose (with a dash)
apt install -y docker-compose-plugin

# STEP 6: Verify both tools are installed correctly
docker --version         # Should show: Docker version 25.x.x
docker compose version   # Should show: Docker Compose version v2.x.x
```

---

### 4.2 Create the Deployment User

> **Why not deploy as root?** Running everything as the `root` user is dangerous. If something goes wrong — a bug in a script, a compromised package — it has full access to destroy everything on the server. We create a limited user (`pulsepay-deploy`) that can only do what it needs to: run Docker and write to the deployment directory.

```bash
# Create a dedicated service user for deployments
# -r = system account (no home directory, no login shell by default)
# -m = create a home directory (needed for SSH keys)
# -s /bin/bash = give it bash so it can run scripts
useradd -r -m -s /bin/bash pulsepay-deploy

# Add the deploy user to the 'docker' group
# By default, only root can run docker commands.
# Adding the user to the docker group lets it run docker without sudo.
usermod -aG docker pulsepay-deploy

# Create the deployment directory
# /opt is the standard Linux location for optional/third-party software
mkdir -p /opt/pulsepay

# Give the deploy user ownership of that directory
chown pulsepay-deploy:pulsepay-deploy /opt/pulsepay

# Set restrictive permissions on the directory
# chmod 750 means:
#   7 = owner (pulsepay-deploy) can read, write, execute
#   5 = group members can read and execute (but not write)
#   0 = everyone else has NO access
chmod 750 /opt/pulsepay

# Create a directory for application log files
mkdir -p /var/log/pulsepay
chown pulsepay-deploy:pulsepay-deploy /var/log/pulsepay
```

---

### 4.3 SSH Key Setup for CI/CD

> **Why SSH keys instead of passwords?** GitHub Actions needs to connect to your server automatically — there is no human sitting there to type a password. SSH key pairs solve this: the private key stays in GitHub Secrets, the public key goes on the server.

```bash
# Run this on YOUR LOCAL MACHINE (laptop/desktop) — not the server

# Generate a new SSH key pair specifically for CI/CD
# -t ed25519 = use the modern Ed25519 algorithm (more secure than RSA)
# -C = a comment/label so you know what this key is for
# -f = filename — saves as two files:
#      ~/.ssh/pulsepay_deploy       <- PRIVATE KEY (keep this secret)
#      ~/.ssh/pulsepay_deploy.pub   <- PUBLIC KEY  (safe to share)
ssh-keygen -t ed25519 -C "pulsepay-ci-deploy" -f ~/.ssh/pulsepay_deploy

# When prompted for a passphrase, press ENTER for no passphrase
# (CI/CD cannot type a passphrase interactively)

# Display the PUBLIC key so you can copy it
cat ~/.ssh/pulsepay_deploy.pub
# Copy the entire output — it looks like:
# ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA... pulsepay-ci-deploy
```

```bash
# Now run these commands ON THE SERVER

# Switch to the deploy user
su - pulsepay-deploy

# Create the .ssh directory for this user
mkdir -p ~/.ssh

# Set correct permissions on .ssh directory
# chmod 700 = only the owner can read/write/enter this directory
chmod 700 ~/.ssh

# Add the public key to the authorized_keys file
echo "PASTE_YOUR_PUBLIC_KEY_HERE" >> ~/.ssh/authorized_keys

# Set correct permissions on authorized_keys
# chmod 600 = only the owner can read and write this file
chmod 600 ~/.ssh/authorized_keys

exit
```

```
Add secrets to GitHub:
Repository -> Settings -> Secrets and variables -> Actions -> New repository secret

STAGING_SSH_KEY  = entire content of ~/.ssh/pulsepay_deploy (the private key)
STAGING_HOST     = your server IP address
STAGING_USER     = pulsepay-deploy
```

---

### 4.4 Harden SSH Configuration

> **Why harden SSH?** By default, Ubuntu allows password-based SSH login. Bots on the internet constantly scan for servers and try common passwords. We disable password login entirely — only the correct private key can get in.

```bash
# Edit the SSH server configuration file
nano /etc/ssh/sshd_config
```

```ini
# /etc/ssh/sshd_config — SSH Server Configuration

# Disable root login via SSH
PermitRootLogin no

# Disable password authentication entirely
PasswordAuthentication no

# Enable public key authentication
PubkeyAuthentication yes

# Only allow the deploy user to SSH in
AllowUsers pulsepay-deploy

# Limit failed login attempts before disconnecting
MaxAuthTries 3

# Disconnect idle sessions after 10 minutes
ClientAliveInterval 600
ClientAliveCountMax 0
```

```bash
# Apply the new SSH configuration
systemctl restart sshd

# IMPORTANT: Test your key login BEFORE closing your current session
# Open a NEW terminal window and test:
ssh -i ~/.ssh/pulsepay_deploy pulsepay-deploy@YOUR_SERVER_IP
```

---

### 4.5 Configure UFW Firewall

> **What is a firewall?** A firewall controls which network connections are allowed to reach your server. Without a firewall, every port on your server is potentially accessible from the internet. We only open what we need: SSH (port 22), HTTP (port 80), and HTTPS (port 443).

```bash
# Set default rules
ufw default deny incoming
ufw default allow outgoing

# Open only the ports we need
ufw allow 22/tcp    # SSH
ufw allow 80/tcp    # HTTP
ufw allow 443/tcp   # HTTPS

# Enable the firewall
ufw --force enable

# Verify the rules are correct
ufw status verbose
```

---

### 4.6 Log Rotation Configuration

> **Why log rotation?** Applications generate log files constantly. Without rotation, these files grow until they fill the disk and crash the server. Log rotation automatically archives and deletes old logs on a schedule.

```bash
nano /etc/logrotate.d/pulsepay
```

```
/var/log/pulsepay/*.log {
    daily
    rotate 14
    compress
    missingok
    notifempty
    create 0640 pulsepay-deploy pulsepay-deploy
    postrotate
        docker compose -f /opt/pulsepay/docker-compose.yml kill -s USR1 log-aggregator 2>/dev/null || true
    endscript
}
```

---

### 4.7 Server Health Check Script & Cron Job

> **What is a cron job?** Cron is Linux's task scheduler. It runs commands automatically on a schedule (every minute, every hour, every day). We use it to check every 5 minutes whether all our Docker containers are still running.

```bash
mkdir -p /opt/pulsepay/scripts
nano /opt/pulsepay/scripts/healthcheck.sh
```

```bash
#!/bin/bash
# =============================================================
# healthcheck.sh — PulsePay Container Health Monitor
# Runs every 5 minutes via cron job.
# =============================================================

SERVICES=("auth-service" "payment-api" "web-gateway" "postgres-db" "log-aggregator")

for svc in "${SERVICES[@]}"; do
    STATUS=$(docker inspect --format='{{.State.Status}}' "$svc" 2>/dev/null || echo 'missing')

    if [ "$STATUS" != "running" ]; then
        echo "$(date -u '+%Y-%m-%d %H:%M:%S UTC'): ALERT -- $svc is '$STATUS'" \
            >> /var/log/pulsepay/health.log
    fi
done
```

```bash
chmod +x /opt/pulsepay/scripts/healthcheck.sh

su - pulsepay-deploy
crontab -e
```

```cron
# Run the health check every 5 minutes
*/5 * * * * /opt/pulsepay/scripts/healthcheck.sh >> /var/log/pulsepay/health.log 2>&1
```

---

## 5. Git & GitHub Organization Setup

### 5.1 Create the GitHub Organization

> **What is a GitHub Organization?** A personal GitHub account holds YOUR repositories. An Organization holds repositories that belong to a company or team. It lets you create teams, assign permissions, and manage access centrally.

```
Steps to create the organization:
1. Go to github.com
2. Click your profile picture (top right) -> Your organizations
3. Click "New organization"
4. Name it: pulsepay-engineering
5. Choose the Free plan
6. Invite all squad members
```

---

### 5.2 Create Teams and Set Permissions

> **Why different permission levels?** This is the **principle of least privilege** — give people only the access they need, nothing more. Scoped permissions limit what a mistake (or a hacker who compromises an account) can damage.

| Team Name | Role | Repository Permission | Reason |
|---|---|---|---|
| `devops-team` | DevOps engineers | **Maintain** | Can manage branches and settings, but cannot delete repos |
| `backend-team` | Application developers | **Write** | Can push branches and open PRs — cannot change repo settings |
| `security-team` | Security engineers | **Read** (all repos) | Audit access — can review code without being able to change it |
| `qa-team` | QA engineers | **Write** | Can push test branches and open PRs |
| `release-managers` | Senior DevOps lead | **Admin** (scoped) | Can approve merges to main, tag releases, manage branch protection |

---

### 5.3 CODEOWNERS File

> **What is CODEOWNERS?** It is a file that says "whenever someone changes THIS file or folder, THESE people MUST review the pull request." It enforces accountability — you cannot change the CI/CD pipeline without a DevOps engineer reviewing it.

```
# .github/CODEOWNERS
# =============================================================
# CODEOWNERS — Automatic Reviewer Assignment
# =============================================================

# DevOps team must review ALL pipeline and Docker changes
/.github/workflows/      @pulsepay-engineering/devops-team
docker-compose.yml       @pulsepay-engineering/devops-team
*/Dockerfile             @pulsepay-engineering/devops-team
.dockerignore            @pulsepay-engineering/devops-team

# Security team must review authentication and gateway changes
web-gateway/             @pulsepay-engineering/security-team
auth-service/            @pulsepay-engineering/security-team @pulsepay-engineering/backend-team
```

---

## 6. Branching Strategy & Workflow

### 6.1 Git Flow — The Branch Model

> **Why do we need a branching strategy?** Without rules about branches, engineers push code wherever they like. A junior developer might accidentally push untested code directly to the branch that runs in production. Git Flow is a structured set of rules that prevents this.

```
main     ────────────────────────────────────────────── (PRODUCTION)
  |                                        |
  |                              release/v1.0.0
  |                                   |
develop  ────────────────────────────────────────────── (STAGING)
     |          |           |
  feature/   feature/    feature/
  auth-jwt   payment-    ci-trivy
  -refresh   idempotency -scan

hotfix/* branches from main, merges to main AND develop
```

| Branch | Purpose | Who can push? | Requires PR? | Min. Reviews |
|---|---|---|---|---|
| `main` | Production code only | `release-managers` only | Yes | 2 |
| `develop` | Integration — all features merge here | `devops-team`, `backend-team` | Yes | 1 |
| `feature/*` | Active feature development | Any team member | No (local work) | — |
| `release/*` | Stabilisation before production | `release-managers` | Yes | 2 |
| `hotfix/*` | Emergency production fixes | `devops-team`, `release-managers` | Yes | 1 |

---

### 6.2 Branch Naming Conventions

```bash
# Features — new functionality
git checkout -b feature/payment-idempotency
git checkout -b feature/auth-jwt-refresh

# Bug fixes — fixing broken functionality
git checkout -b bugfix/PP-204-payment-timeout
#                         ^^ PP-204 is the GitHub Issue number

# Hotfixes — urgent production fixes (branch from main)
git checkout -b hotfix/cve-openssl-patch

# Releases — stabilisation before merging to main
git checkout -b release/v1.0.0

# Chores — maintenance tasks
git checkout -b chore/update-base-images
```

---

### 6.3 Branch Protection Rules

> **What are branch protection rules?** Rules set in GitHub that physically prevent certain actions — like pushing directly to `main` without a pull request. Even if someone knows the password to an account, these rules stop them from bypassing the review process.

```
Configure in GitHub:
Repository -> Settings -> Branches -> Add branch protection rule

For the 'main' branch, enable:

Require a pull request before merging: YES
  Required approving reviews: 2
  Dismiss stale reviews when new commits are pushed: YES
  Require review from Code Owners: YES

Require status checks to pass before merging: YES
  Required checks:
    - ci-lint-and-format
    - ci-unit-tests
    - ci-secret-scan
    - ci-docker-build-and-scan

Do not allow bypassing the above settings: YES
Restrict who can push to matching branches: YES
  Allow: @pulsepay-engineering/release-managers

Block force pushes: YES
Allow deletions: NO
```

---

### 6.4 Commit Message Standard

> **Why do commit messages matter?** A good commit message tells a future engineer WHY a change was made, not just what changed.

```bash
# Format: <type>(<scope>): <short description in imperative mood>
#
# Types:
#   feat     = new feature
#   fix      = bug fix
#   chore    = maintenance
#   ci       = changes to CI/CD pipeline
#   docs     = documentation changes
#   security = security-related changes
#   test     = adding or updating tests
#   refactor = code restructuring

# Good examples
feat(auth): add JWT refresh token endpoint
fix(payment): handle duplicate transaction ID edge case
ci(github-actions): add Trivy vulnerability scanning to build job
chore(docker): upgrade postgres base image from 16.1 to 16.3
security(nginx): enforce TLS 1.2 minimum in gateway configuration
```

---

### 6.5 Pull Request Template

**Create the file `.github/PULL_REQUEST_TEMPLATE.md`:**

```markdown
## Summary
<!-- What does this PR do? Link the related issue. -->


## Type of Change
- [ ] Feature (new functionality)
- [ ] Bug fix (fixes a broken behaviour)
- [ ] Security fix
- [ ] CI/CD / DevOps change
- [ ] Documentation update

## Changes Made
-
-

## How to Test
<!-- Explain how a reviewer can verify this works -->


## Pre-Submission Checklist
- [ ] I have tested this locally with `docker compose up --build`
- [ ] All unit tests pass (`pytest tests/` or `npm test`)
- [ ] No secrets or credentials are in any committed file
- [ ] If I changed a Dockerfile, the container still runs as a non-root user
- [ ] `.dockerignore` is updated if I added new file types
- [ ] README is updated if my change affects setup or behaviour

## Reviewer Checklist
- [ ] Code logic is correct and handles edge cases
- [ ] Security implications have been considered
- [ ] No hardcoded credentials, IPs, or environment-specific values
- [ ] Docker best practices followed (if applicable)
- [ ] Documentation is accurate
```

---

## 7. Application Architecture

### 7.1 Service Overview

| Service | Technology | Internal Port | Responsibility |
|---|---|---|---|
| `web-gateway` | Nginx 1.25-alpine | 80 (only one exposed to host) | Reverse proxy, rate limiting, routes `/auth/*` and `/api/*` |
| `auth-service` | Python 3.12 / Flask | 5000 (internal only) | JWT authentication, session management |
| `payment-api` | Node.js 20 / Express | 3000 (internal only) | Transaction validation, routing, recording |
| `postgres-db` | PostgreSQL 16.2-alpine | 5432 (internal only) | Persistent database for users and transactions |
| `log-aggregator` | Fluent Bit 2.2 | None | Collects and forwards structured logs |

---

### 7.2 Network Topology

```
                         INTERNET
                            |
                     [---- :80 ----]
                            |
              +-------------+-----------+
              |   web-gateway (nginx)   |  <- ONLY this service has a host port
              +-------------+-----------+     All other services are invisible
                            |                  from outside Docker
                            |
                  pulsepay-network (internal Docker bridge)
                  Services reach each other by SERVICE NAME
                  e.g. auth-service connects to postgres-db:5432
                            |
              +-------------+--------------------+
              |                                  |
    +---------+---------+           +------------+--------+
    |   auth-service    |           |   payment-api       |
    |   Flask :5000     |           |   Express :3000     |
    +---------+---------+           +------------+--------+
              |                                  |
              +--------------+-------------------+
                             |
                   +---------+---------+
                   |    postgres-db    |
                   |  PostgreSQL :5432 |
                   +-------------------+

    +----------------------+
    |    log-aggregator    |   <- Reads from app-logs volume (sidecar pattern)
    |      Fluent Bit      |
    +----------------------+

Named Docker Volumes:
  postgres-data  ->  /var/lib/postgresql/data  (database files)
  app-logs       ->  /var/log/pulsepay         (log files from all services)
```

---

### 7.3 Why This Architecture?

> **Security through isolation:** Only `web-gateway` talks to the internet. If an attacker hits your server, they reach nginx first. nginx only forwards requests to the right internal service — it cannot access the database directly. If `payment-api` were compromised, the attacker still cannot reach the database without going through the network.

---

## 8. Dockerfiles — Full Source Code

> **Beginner note:** A Dockerfile is a recipe for building a container image. It is a series of instructions that Docker reads top to bottom. Each instruction creates a new "layer" in the image. The developers wrote a basic version — your job is to harden it for production.

---

### 8.1 auth-service Dockerfile (Hardened)

```dockerfile
# =============================================================
# auth-service/Dockerfile
# Hardened by DevOps team — Squad Atlas
# =============================================================

# STAGE 1: Builder
# This stage installs Python dependencies.
# It will NOT appear in the final image — only its output will.
# Why? Because build tools (pip, compilers, cache) bloat the image
# and increase the attack surface.

# FROM defines the base image for this stage.
# python:3.12-slim = Python 3.12 on a minimal Debian image
# AS builder = name this stage so Stage 2 can reference it
FROM python:3.12-slim AS builder

WORKDIR /build

# Copy only the requirements file first.
# Docker caches each instruction. If requirements.txt has not changed,
# Docker skips the pip install step and uses the cached result.
COPY requirements.txt .

# Install Python dependencies
# --no-cache-dir: do not store pip's download cache (saves space)
# --prefix=/install: install packages to /install instead of the system path
RUN pip install --no-cache-dir --prefix=/install -r requirements.txt


# STAGE 2: Runtime
# This is the FINAL image that gets pushed to Docker Hub.
# It contains only what is needed to RUN the app — not build it.

FROM python:3.12-slim AS runtime

# SECURITY: Create a non-root user
# By default, Docker containers run as root (UID 0).
# If the container is compromised, the attacker has root access.
# Creating a dedicated user limits the damage if something goes wrong.
RUN groupadd -r appgroup && useradd -r -g appgroup appuser

WORKDIR /app

# Copy installed packages from the builder stage
# --from=builder = get files from the 'builder' stage, not from the host
COPY --from=builder /install /usr/local

# Copy application source code with correct ownership
# --chown=appuser:appgroup = set the file owner at copy time
COPY --chown=appuser:appgroup . .

# Switch to the non-root user
# All subsequent RUN, CMD, and ENTRYPOINT instructions use this user
USER appuser

# EXPOSE is documentation only — it does not actually open the port
# Docker Compose handles the actual port binding
EXPOSE 5000

# Health check
# Docker uses this command to test if the container is working correctly
HEALTHCHECK --interval=30s --timeout=5s --retries=3 --start-period=15s \
  CMD curl -f http://localhost:5000/health || exit 1

# Start the application
# Array form (exec form) is used so OS signals reach the app directly
# gunicorn = production WSGI server for Python Flask apps
CMD ["python", "-m", "gunicorn", "app:app", "--bind", "0.0.0.0:5000", "--workers", "2"]
```

---

### 8.2 payment-api Dockerfile (Hardened)

```dockerfile
# =============================================================
# payment-api/Dockerfile
# Hardened by DevOps team — Squad Atlas
# =============================================================

# STAGE 1: Dependency installer
# Install node_modules in isolation so they do not bloat the final image

# node:20-alpine = Node.js 20 on Alpine Linux (extremely small base image)
FROM node:20-alpine AS builder

WORKDIR /build

# Copy package files before source code
COPY package.json package-lock.json ./

# Install only production dependencies
# --omit=dev skips devDependencies (test frameworks, linters, etc.)
# ci = "clean install" — faster and more reliable than 'npm install' in CI
RUN npm ci --omit=dev


# STAGE 2: Runtime image

FROM node:20-alpine AS runtime

# Create non-root user (Alpine Linux syntax)
# -S = create a system account (no password, no home dir)
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

# Copy installed node_modules from the builder stage
COPY --from=builder /build/node_modules ./node_modules

# Copy application source code with correct ownership
COPY --chown=appuser:appgroup . .

USER appuser

EXPOSE 3000

# Health check
# Uses wget instead of curl (lighter weight on Alpine)
HEALTHCHECK --interval=30s --timeout=5s --retries=3 --start-period=15s \
  CMD wget -qO- http://localhost:3000/health || exit 1

CMD ["node", "src/index.js"]
```

---

### 8.3 .dockerignore Files

> **Why .dockerignore?** When you run `docker build`, Docker copies everything in the folder into a build context and sends it to the Docker daemon. Without `.dockerignore`, this includes your `.env` files (with real passwords), `.git` folder, `node_modules` (hundreds of MB), and test files.

**`auth-service/.dockerignore`:**

```dockerignore
# =============================================================
# auth-service/.dockerignore
# Files listed here are EXCLUDED from the Docker build context.
# =============================================================

# CRITICAL: never put secrets in the image
.env
.env.*

.git
.gitignore

__pycache__
*.pyc
*.pyo
*.pyd
.venv
venv/

tests/
pytest.ini
.pytest_cache/

README.md
docs/
.github/
*.log
```

**`payment-api/.dockerignore`:**

```dockerignore
# =============================================================
# payment-api/.dockerignore
# =============================================================

.env
.env.*

.git
.gitignore

# node_modules is installed fresh inside the container via npm ci
node_modules/

tests/
*.test.js
*.spec.js
coverage/
.nyc_output/

.eslintrc*
.prettierrc*
jest.config.js

README.md
docs/
.github/
*.log
npm-debug.log*
```

---

## 9. Docker Compose — Full Source Code

> **What is Docker Compose?** Imagine having to start 5 containers manually with long `docker run` commands — remembering every network, volume, port, and environment variable. Compose lets you define the entire stack in one file and start everything with one command: `docker compose up`.

---

### 9.1 docker-compose.yml

```yaml
# =============================================================
# docker-compose.yml — PulsePay Platform v1.0
# Managed by Squad Atlas (DevOps Team)
# =============================================================

version: '3.9'

# NETWORKS
# Networks control how containers talk to each other.
networks:
  pulsepay-network:
    # driver: bridge = create a private virtual network on the Docker host
    # Containers on this network can reach each other by SERVICE NAME
    driver: bridge
    name: pulsepay-internal

# VOLUMES
# Named volumes are managed by Docker and persist between container restarts.
# NEVER run 'docker compose down -v' on staging or production —
# the -v flag DELETES all volumes and ALL DATA permanently.
volumes:
  postgres-data:
  app-logs:

services:

  # web-gateway (Nginx Reverse Proxy)
  # This is the ONLY service exposed to the internet.
  web-gateway:
    image: nginx:1.25-alpine

    # ports: map host port -> container port
    # This is the ONLY port mapping in the entire file
    ports:
      - "80:80"

    volumes:
      # :ro = read-only — the container can READ the config but cannot MODIFY it
      - ./web-gateway/nginx.conf:/etc/nginx/nginx.conf:ro

    networks:
      - pulsepay-network

    # depends_on: controls startup ORDER
    # 'condition: service_healthy' means nginx will NOT start until
    # auth-service and payment-api both pass their health checks
    depends_on:
      auth-service:
        condition: service_healthy
      payment-api:
        condition: service_healthy

    restart: unless-stopped


  # auth-service (Python Flask Authentication API)
  auth-service:
    build:
      context: ./auth-service
      dockerfile: Dockerfile

    # ${IMAGE_TAG:-latest} = use IMAGE_TAG if set, otherwise default to 'latest'
    image: ${DOCKERHUB_USERNAME}/pulsepay-auth-service:${IMAGE_TAG:-latest}

    # env_file: load environment variables from a file
    # The file itself is NEVER committed to Git
    env_file:
      - .env.auth

    networks:
      - pulsepay-network

    depends_on:
      postgres-db:
        condition: service_healthy

    restart: unless-stopped

    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:5000/health"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 15s


  # payment-api (Node.js Payment Processing API)
  payment-api:
    build:
      context: ./payment-api
      dockerfile: Dockerfile

    image: ${DOCKERHUB_USERNAME}/pulsepay-payment-api:${IMAGE_TAG:-latest}

    env_file:
      - .env.payment

    networks:
      - pulsepay-network

    depends_on:
      postgres-db:
        condition: service_healthy

    restart: unless-stopped

    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://localhost:3000/health"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 15s


  # postgres-db (PostgreSQL Database)
  postgres-db:
    # Pinned to 16.2 — do not use 'latest' in production
    image: postgres:16.2-alpine

    env_file:
      - .env.db
      # .env.db must contain:
      # POSTGRES_DB=pulsepay
      # POSTGRES_USER=pulsepay_user
      # POSTGRES_PASSWORD=<secure-password>

    volumes:
      # Named volume: database files persist here across restarts
      - postgres-data:/var/lib/postgresql/data
      # Init script: runs automatically the FIRST TIME the database starts
      - ./db/init.sql:/docker-entrypoint-initdb.d/init.sql:ro

    networks:
      - pulsepay-network

    restart: unless-stopped

    healthcheck:
      # pg_isready: built-in postgres tool that checks if the database is accepting connections
      test: ["CMD-SHELL", "pg_isready -U $$POSTGRES_USER -d $$POSTGRES_DB"]
      interval: 10s
      timeout: 5s
      retries: 5
      start_period: 20s


  # log-aggregator (Fluent Bit Log Collector)
  log-aggregator:
    image: fluent/fluent-bit:2.2

    volumes:
      - app-logs:/logs:ro
      - ./fluent-bit/fluent-bit.conf:/fluent-bit/etc/fluent-bit.conf:ro

    networks:
      - pulsepay-network

    restart: unless-stopped

    depends_on:
      - auth-service
      - payment-api
```

---

### 9.2 Useful Docker Compose Commands

```bash
# Starting the stack

# Build images AND start all services
docker compose up --build

# Start in detached mode (background)
docker compose up --build -d

# Start only specific services (useful for debugging)
docker compose up postgres-db auth-service

# Monitoring

# See the status and health of all containers
docker compose ps

# Follow live logs from ALL services (Ctrl+C to stop)
docker compose logs -f

# Follow logs from ONE service, showing last 100 lines
docker compose logs -f auth-service --tail=100

# Check resource usage (CPU, memory) of all running containers
docker stats

# Stopping

# Stop all containers (data in named volumes is PRESERVED)
docker compose down

# Stop and remove containers + networks (still preserves volumes)
docker compose down --remove-orphans

# DANGER: Stop everything AND delete all volumes (ALL DATA LOST)
# Only use this for a complete local reset
# NEVER run on staging or production
docker compose down -v

# Debugging

# Run a command inside a running container
docker compose exec auth-service sh

# Check which environment variables a container sees
docker compose exec auth-service env

# Inspect a container's full configuration
docker inspect auth-service
```

---

## 10. Docker Hub — Image Publishing

> **Why Docker Hub?** When the CD pipeline runs on GitHub Actions, it needs to deploy to a remote server. It cannot just copy files there — it needs to send the container IMAGE. Docker Hub is a registry where images are stored. The server then pulls the image from Docker Hub and runs it.

---

### 10.1 Docker Hub Setup

```bash
# Step 1: Create Docker Hub repositories
# Go to hub.docker.com and create an account.
# Create two repositories:
#   YOUR_USERNAME/pulsepay-auth-service
#   YOUR_USERNAME/pulsepay-payment-api

# Step 2: Generate an Access Token
# Docker Hub -> Account Settings -> Security -> New Access Token
# Name: "pulsepay-github-actions"
# Permissions: Read & Write
# Copy the token — you will not see it again

# Step 3: Add secrets to GitHub
# Repository -> Settings -> Secrets and variables -> Actions
# Add:
#   DOCKERHUB_USERNAME = your Docker Hub username
#   DOCKERHUB_TOKEN    = the access token you just generated
```

---

### 10.2 Image Tagging Strategy

```bash
# Every image gets multiple tags for different purposes:

# 1. Git SHA tag — unique identifier tied to exact code version
#    Used for: traceability, rollback
YOUR_USERNAME/pulsepay-auth-service:a3f9c2d

# 2. Branch tag — quick reference for which environment uses this image
YOUR_USERNAME/pulsepay-auth-service:develop

# 3. Semantic version tag — human-readable release version
YOUR_USERNAME/pulsepay-auth-service:v1.0.0

# 4. latest tag — always points to the newest production build
#    WARNING: never use 'latest' in production docker-compose.yml —
#    always use a specific tag so you know exactly what is deployed
YOUR_USERNAME/pulsepay-auth-service:latest
```

---

### 10.3 Manual Build and Push (for learning)

```bash
# Step 1: Log in to Docker Hub from your terminal
docker login

# Step 2: Build the auth-service image
docker build -t YOUR_USERNAME/pulsepay-auth-service:test ./auth-service

# Step 3: Check the image was created
docker images | grep pulsepay

# Step 4: Inspect the image — check size, layers, user
docker image inspect YOUR_USERNAME/pulsepay-auth-service:test

# Step 5: Push the image to Docker Hub
docker push YOUR_USERNAME/pulsepay-auth-service:test

# Step 6: Verify — pull it back down (simulates what the server does)
docker pull YOUR_USERNAME/pulsepay-auth-service:test

# Step 7: Run it and verify it starts correctly
docker run --rm -e DATABASE_URL=fake YOUR_USERNAME/pulsepay-auth-service:test python --version
```

---

### 10.4 Automated Build and Push via GitHub Actions

The CD pipeline handles image publishing automatically on every merge to `develop` or `main`. The relevant job in `.github/workflows/deploy.yml` does the following:

```yaml
# Excerpt from deploy.yml — build-and-push job

- name: Log in to Docker Hub
  uses: docker/login-action@v3
  with:
    username: ${{ secrets.DOCKERHUB_USERNAME }}
    password: ${{ secrets.DOCKERHUB_TOKEN }}

- name: Build and push auth-service
  uses: docker/build-push-action@v5
  with:
    context: ./auth-service
    push: true
    tags: |
      ${{ secrets.DOCKERHUB_USERNAME }}/pulsepay-auth-service:${{ github.sha }}
      ${{ secrets.DOCKERHUB_USERNAME }}/pulsepay-auth-service:${{ github.ref_name }}

- name: Build and push payment-api
  uses: docker/build-push-action@v5
  with:
    context: ./payment-api
    push: true
    tags: |
      ${{ secrets.DOCKERHUB_USERNAME }}/pulsepay-payment-api:${{ github.sha }}
      ${{ secrets.DOCKERHUB_USERNAME }}/pulsepay-payment-api:${{ github.ref_name }}
```

After this job completes, both images are available on Docker Hub under:

```
hub.docker.com/r/YOUR_USERNAME/pulsepay-auth-service
hub.docker.com/r/YOUR_USERNAME/pulsepay-payment-api
```

Each image is tagged with the commit SHA and the branch name. To verify a push succeeded, go to your Docker Hub repository page and confirm the new tags appear under the Tags tab.

---

*PulsePay Inc. — Platform Engineering — Squad Atlas*
*DevSecOps Training Project — Cohort Programme*
