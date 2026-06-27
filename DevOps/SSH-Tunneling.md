If you have SSH access to a server, you already have the foundation of a secure tunnel. You just may not have explored what SSH can really do yet.

Most engineers use SSH for one thing: logging into a remote server. Type a command, get a shell, do some work, disconnect. That is the workflow most people know.

But SSH has a quieter and more powerful capability: port forwarding.

SSH can create encrypted tunnels that allow you to securely access services that were never meant to be exposed directly to the internet. A private database, an internal dashboard, or a development environment can become accessible through a secure SSH connection without opening additional public ports.

There are three main types of SSH tunneling:

* Local port forwarding
* Remote port forwarding
* Dynamic port forwarding
Local forwarding (-L): Creates a client-side tunnel endpoint that forwards traffic to a remote destination through SSH.
Remote forwarding (-R): Creates a server-side tunnel endpoint that forwards traffic back to a local destination through SSH.
Dynamic forwarding (-D): Creates a SOCKS proxy that dynamically forwards application traffic through SSH to multiple destinations.

Each solves a different networking problem.

In this guide, we will go beyond theory. You will build a practical AWS lab using EC2 instances and see exactly how each tunnel works, when to use it, and why it matters in real-world DevOps environments.

By the end, you will know how to:

* Securely access a private database or RDP into a Windows server without exposing it directly to the internet.
* Share a locally running application with external services such as webhook providers without relying on tools like ngrok.
* Access internal dashboards and services inside a private VPC without deploying a traditional VPN solution.

# SSH Tunneling Explained: Local, Remote, and Dynamic Port Forwarding with Real-World DevOps Use Cases

A practical lab where you build two tiny EC2 instances and use them to *feel* the difference between local, remote, and dynamic SSH forwarding - not just read about it.

SSH tunneling is a networking technique that uses the Secure Shell (SSH) protocol to create an encrypted connection between two endpoints, allowing network traffic from one system to be securely transported through an SSH server to another destination.

Key components of SSH tunneling:
SSH Client
The device that starts the SSH connection.
Creates the tunnel.
Example: Your laptop.

SSH Server
The machine that receives the SSH connection. Handles encryption and forwards traffic. Example: AWS EC2 bastion host.
Destination Service The resource you want to access through the tunnel.Example: Database, web app, or private API.


**Time needed:** ~60–90 minutes  
**Cost:** Free tier eligible (2x t2.micro / t3.micro). Terminate instances at the end (Part 5) so you're not billed.  
**You'll need:** An AWS account, a terminal on your laptop (Mac/Linux Terminal, or Windows PowerShell / WSL / Git Bash - all ship with an SSH client).

---

## The Scenario

We're recreating the "gated building" idea - but for real, on AWS:

```
                         YOUR LAPTOP
                              |
                              |  ssh, port 22 (the only door you're allowed through)
                              v
                  +-------------------------+
                  |  BASTION (public EC2)    |
                  |  has a public IP         |
                  |  security group: bastion-sg
                  +-------------------------+
                              |
                              |  only traffic FROM bastion-sg is allowed in
                              v
                  +-------------------------+
                  |  APP SERVER (private EC2)|
                  |  NO public IP            |
                  |  runs a tiny web page on :8080
                  |  security group: appserver-sg
                  +-------------------------+
```

**Bastion** = the guard at the front desk. You can reach it directly from the internet.  
**App Server** = the private apartment. You can only reach it *through* the guard.

By the end you'll have:
- Proven App Server is genuinely unreachable from your laptop directly
- Used `-L` (Local) to access a private web app and RDP into a private Windows server
- Used `-R` (Remote) to expose something running on your laptop through Bastion
- Used `-D` (Dynamic) to turn Bastion into a general-purpose SOCKS proxy

---

## Part 0 - Build the Playground

### Step 1: Create a Key Pair

Two ways to do this. **Option B is the more realistic one** - it's also what actually produces the `id_ed25519` / `id_ed25519.pub` files you'd see in any "important SSH files" reference table.

**Option A - let AWS generate it for you**  
EC2 console → **Key Pairs** → **Create key pair** → name it `ssh-lab-key`, type `.pem` → download it.
```bash
chmod 400 ~/Downloads/ssh-lab-key.pem
```
AWS generates the key pair on its servers and hands you the private half through your browser - convenient, but notice that's slightly backwards from how SSH keys are supposed to work: the private key is meant to be born on, and never leave, the machine that needs it.

**Option B - generate it yourself with `ssh-keygen` (recommended)**
```bash
ssh-keygen -t ed25519 -f ~/.ssh/ssh-lab-key -C "ssh-lab"
```
This creates exactly two files:
- `~/.ssh/ssh-lab-key` - your **private** key. Never leaves your laptop, never gets uploaded anywhere.
- `~/.ssh/ssh-lab-key.pub` - your **public** key. Safe to copy anywhere - this is the only half AWS ever sees.

Now hand AWS only the public half:  
EC2 console → **Key Pairs** → **Import key pair** → name it `ssh-lab-key` → paste the output of:
```bash
cat ~/.ssh/ssh-lab-key.pub
```

Either option works for the rest of this lab - **the rest of this guide assumes Option B's path, `~/.ssh/ssh-lab-key`.** If you went with Option A, swap in `~/Downloads/ssh-lab-key.pem` everywhere you see it.

Whichever option you picked, the moment you launch an instance with this key pair selected, AWS quietly copies your **public** key into `~/.ssh/authorized_keys` on that instance.

---

### Step 2: Create Two Security Groups

EC2 console → **Security Groups** → **Create security group**, twice:

**`bastion-sg`**
| Type | Port | Source |
|---|---|---|
| SSH | 22 | My IP |

**`appserver-sg`**
| Type | Port | Source |
|---|---|---|
| Custom TCP | 8080 | `bastion-sg` *(start typing the name - AWS autocompletes it as a security group reference, not a fixed IP)* |

> **Why a security group as the source instead of an IP?** Because it means "only things that are members of bastion-sg," no matter what IP that instance ends up with. This is the real-world version of what we're about to do manually with tunnels.

---

### Step 3: Launch Bastion

EC2 console → **Launch instance**
- Name: `Bastion`
- AMI: Amazon Linux 2023
- Instance type: t2.micro (or t3.micro)
- Key pair: `ssh-lab-key`
- Network settings → **Auto-assign public IP: Enable**
- Security group: `bastion-sg`
- Launch

---

### Step 4: Launch App Server (with a Built-in Web Page)

EC2 console → **Launch instance**
- Name: `AppServer`
- Same AMI / type / key pair
- Network settings → **Auto-assign public IP: Disable** ← this is the one setting that makes it "private"
- Security group: `appserver-sg`
- **Advanced details → User data**, paste this:

```bash
#!/bin/bash
mkdir -p /home/ec2-user/webapp
cat <<'EOF' > /home/ec2-user/webapp/index.html
<html><body><h1>Hello from the private App Server</h1>
<p>If you can see this, you reached me through a tunnel.</p></body></html>
EOF
cd /home/ec2-user/webapp
nohup python3 -m http.server 8080 > /tmp/web.log 2>&1 &
```
- Launch

This script runs automatically on boot, so the web page is already live by the time the instance finishes starting - no manual SSH-in-and-set-up step required.

---

### Step 5: Collect Your IPs

From the EC2 console, note down:
- **Bastion's Public IPv4 address**
- **AppServer's Private IPv4 address** (it has no public one - that's the point)

**→ What to expect:** Give instances about a minute after launch to finish booting and run the script.

---

### Step 6: Prove the Problem Exists First

Before fixing anything, *feel* the problem. From your laptop:
```bash
curl http://APP_SERVER_PRIVATE_IP:8080
```

**🤔 Try it before reading on - what do you think happens?**

It will hang and eventually time out. Your laptop has no network path to a private IP address inside someone else's VPC - there's no routing in the world that gets you there directly. This isn't a permissions error, it's a "this address literally doesn't exist from where you're standing" problem. Keep that timeout in mind - it's the exact thing each tunnel type is about to solve, in three different ways.

---

## Part 1 - Local Port Forwarding: Peek Through the Guard's Desk

### 🌍 What is Local Port Forwarding?

Local Port Forwarding lets you open a port on **your own laptop** (`localhost`) that secretly connects to a service running somewhere else - through an SSH server in the middle. Your laptop listens, your laptop receives the traffic, but the actual connection to the destination is made by the SSH server on your behalf.

Think of it like this: you tell the guard at the front desk - *"whenever someone knocks on my door at number 8080, forward it to apartment 8080 at the back"* - and the guard does the walking for you.

```
YOUR LAPTOP :8080  →  SSH tunnel (port 22)  →  BASTION  →  APP SERVER :8080
```

---

### 📌 Real-World Use Cases

#### Scenario A - Access a Private Web Application or Database

**The situation:** You are a DevOps engineer. Your company's PostgreSQL database or internal web app lives in a **private subnet** - no public IP, not reachable from the internet by design. But you need to connect to it from your laptop to run a query, debug an issue, or check application logs.

**Why it's done this way:**
- Opening port 5432 (PostgreSQL) or 8080 to the internet is a serious security risk
- AWS best practice is to keep databases in private subnets with no public exposure
- The Bastion Host is the only publicly accessible entry point - everything else stays locked

**How it solves the problem:**
Instead of exposing the database, you forward it to your local machine through the SSH tunnel. Your database client (DBeaver, psql, TablePlus) connects to `localhost:5432` - and it works, as if the database were running on your own machine. Nobody on the internet can see or reach it.

**Advantages:**
- ✅ Database/app never exposed to the internet
- ✅ All traffic is encrypted inside the SSH tunnel
- ✅ Works with any TCP-based service - databases, web apps, internal dashboards
- ✅ No VPN or special infrastructure needed - just SSH

**Disadvantages:**
- ❌ Tunnel only works while your SSH session is open - close the terminal, lose the connection
- ❌ Only you can use the tunnel - it's bound to your localhost, not shared
- ❌ Requires manual setup each time (unless you add it to `~/.ssh/config`)

---

#### Scenario B - RDP into a Private Windows EC2 Instance

**The situation:** Your team runs Windows-based build servers, legacy enterprise apps, or SQL Server instances on Windows EC2 - all sitting in a **private subnet**. You need to Remote Desktop (RDP) into one of them to troubleshoot or deploy a fix. Port 3389 (RDP) is not open to the internet and must never be.

**Why it's done this way:**
- Exposing RDP port 3389 publicly is one of the most exploited attack vectors in cloud environments
- Brute-force attacks on open RDP ports are automated and relentless
- AWS Security Hub and CIS Benchmark both flag open RDP as a critical finding

**How it solves the problem:**
You forward the Windows server's port 3389 to a local port on your laptop (e.g. `13389`) through the Bastion. Then you open your RDP client and connect to `localhost:13389` - and your full Windows desktop appears. The Windows server's port 3389 is never open to the internet.

**Advantages:**
- ✅ Zero exposure of port 3389 to the public internet
- ✅ All RDP traffic encrypted inside SSH tunnel
- ✅ Works with any RDP client - Windows built-in (`mstsc`), Mac Microsoft Remote Desktop, Linux Remmina
- ✅ No need to create a VPN connection just to access one server

**Disadvantages:**
- ❌ Requires a Linux Bastion Host even to reach a Windows target (the SSH tunnel runs through Linux)
- ❌ Two-step setup - open tunnel first, then open RDP client
- ❌ If the tunnel drops, your RDP session freezes mid-use

---

### 🛠️ Step-by-Step: Scenario A - Private Web App Access

**Open the tunnel:**
```bash
ssh -i ~/.ssh/ssh-lab-key -L 8080:APP_SERVER_PRIVATE_IP:8080 ec2-user@BASTION_PUBLIC_IP

ssh -i ~/.ssh/new-key -L 8080:172.31.22.41:8080 ec2-user@54.91.194.126
```

Leave this terminal open and running - the tunnel only exists while the SSH session is alive.

**→ What to expect:** You'll land in a normal shell prompt on Bastion, exactly like a regular SSH login. Nothing visibly different happens - the tunnel is working silently in the background.

Open a **second terminal** and run:
```bash
curl http://localhost:8080
```

**→ What to expect:** You should see `Hello from the private App Server`. Your laptop never talked to App Server's IP at all - it talked to `localhost:8080`, and Bastion did the real talking on your behalf.

**🤔 Curiosity check:** Open `http://localhost:8080` in your browser too. Then ask yourself - if someone captured network traffic leaving your laptop right now, whose IP would they see? (Answer: Bastion's, port 22 - never App Server's IP. Everything to App Server is wrapped inside the encrypted SSH stream.)

**Common errors:**
| Symptom | Likely cause |
|---|---|
| `Permission denied (publickey)` | Wrong key file path, or `chmod 400` wasn't applied |
| `Connection timed out` connecting to Bastion | Your IP changed - check the security group's "My IP" rule |
| `curl: (7) Failed to connect to localhost port 8080` | SSH tunnel session was closed, or wrong AppServer IP in `-L` flag |

When you're done, type `exit` in the SSH terminal to close the tunnel, then try `curl http://localhost:8080` again - it should fail immediately. That confirms the tunnel was doing the work, not some open port.

---

### 🛠️ Step-by-Step: Scenario B - RDP into a Private Windows EC2

> **Note:** For this scenario, you need a Windows EC2 instance in a private subnet. Launch one using the same `appserver-sg` security group, but add an inbound rule for **TCP port 3389** sourced from `bastion-sg`. You do NOT need a public IP on it.

**Open the tunnel - forwarding RDP port 3389 to your local port 13389:**
```bash
ssh -i ~/.ssh/ssh-lab-key -L 13389:WINDOWS_EC2_PRIVATE_IP:3389 ec2-user@BASTION_PUBLIC_IP
```

Leave the tunnel open. Now open your RDP client:

**On Windows:**
```
Win + R  →  type: mstsc  →  Computer: localhost:13389  →  Connect
```

**On Mac:**
```
Open Microsoft Remote Desktop  →  Add PC  →  PC name: localhost:13389  →  Connect
```

**On Linux:**
```bash
remmina   # Open Remmina → New connection → Protocol: RDP → Server: localhost:13389
```

**→ What to expect:** Your RDP client opens a full Windows desktop session inside your laptop. The Windows EC2 instance's port 3389 is never open to the internet - all traffic rode silently through SSH on port 22.

**🤔 Curiosity check:** Go to your Windows EC2 security group in the AWS console. Notice port 3389 is not open to `0.0.0.0/0` at all - yet you just connected to it. That's local port forwarding doing what a VPN would normally do, with zero extra infrastructure.

**Common errors:**
| Symptom | Likely cause |
|---|---|
| RDP client times out | Tunnel session closed, or wrong Windows private IP in `-L` flag |
| `CredSSP encryption oracle remediation` error | Windows NLA issue - check Windows RDP settings or use correct domain credentials |
| Tunnel opens but RDP refuses connection | Port 3389 not open *between* Bastion and Windows EC2 in the security group |
| RDP session freezes | SSH tunnel dropped - reconnect the tunnel and re-open RDP |

---

## Part 2 - Remote Port Forwarding: Show Bastion Something on *Your* Laptop

### 🌍 What is Remote Port Forwarding?

Remote Port Forwarding flips the direction. Instead of pulling something remote to your laptop, you **push something local on your laptop out to a remote server**. The remote SSH server opens a port on itself, and any traffic hitting that port gets tunneled back to your machine.

Think of it like calling the guard and saying - *"open a door at the front desk, and whenever anyone knocks on it, send them to my office."*

```
EXTERNAL REQUEST  →  BASTION :9000  →  SSH tunnel (port 22)  →  YOUR LAPTOP :5000
```

---

### 📌 Real-World Use Case - Share a Local App for Webhook Testing

**The situation:** You are building a new feature locally on port `5000`. You need to test an **inbound webhook** - from GitHub Actions, Stripe, Paystack, or any external service - that requires a publicly reachable URL to send payloads to. Your laptop is behind a home router/NAT. It has no public IP.

**Why it's done this way:**
- Your laptop sits behind NAT - the internet cannot reach you directly
- You need a public endpoint *temporarily*, not a permanent deployment
- Tools like ngrok solve this, but in corporate environments, ngrok is often blocked or requires a paid plan
- The Bastion already has a public IP - why not use it?

**How it solves the problem:**
You open a reverse tunnel from your laptop to Bastion. Bastion opens port 9000 on itself. When GitHub sends a webhook to `http://BASTION_PUBLIC_IP:9000`, Bastion forwards it through your SSH session back to your local app at `localhost:5000`. You receive and debug the real webhook payload - without deploying anything.

**Advantages:**
- ✅ No router port-forwarding or NAT configuration needed
- ✅ Your laptop never needs an open inbound port
- ✅ Free - uses your existing Bastion, no ngrok subscription required
- ✅ Works for any external service that fires webhooks

**Disadvantages:**
- ❌ Requires `GatewayPorts yes` in Bastion's `sshd_config` to expose it publicly (not on by default)
- ❌ The Bastion security group needs a temporary inbound rule for the exposed port
- ❌ Not suitable for permanent production use - the tunnel dies when your laptop sleeps or disconnects
- ❌ Anyone who knows the Bastion IP and port can reach it during testing (keep the window short)

---

### 🛠️ Step-by-Step

**Terminal 1 - start a local server to expose:**
```bash
mkdir ~/remote-fwd-test && cd ~/remote-fwd-test
echo "<h1>Hello from my laptop</h1>" > index.html
python3 -m http.server 5000
```
Leave this running.

**Terminal 2 - open the reverse tunnel:**
```bash
ssh -i ~/.ssh/ssh-lab-key -R 9000:localhost:5000 ec2-user@BASTION_PUBLIC_IP
```

**→ What to expect:** Again, just a normal shell prompt on Bastion - the tunnel is invisible until you use it.

From *inside that Bastion shell*, run:
```bash
curl http://localhost:9000
```

**→ What to expect:** `Hello from my laptop`. Bastion just reached something running on your machine, sitting behind your home router/NAT, with zero port-forwarding configured on your router. Your laptop made the only outbound connection (to Bastion, port 22) - nothing ever had to "knock" on your laptop from the outside.

**🤔 Curiosity check:** Why did we curl from *inside* Bastion, and not from another laptop on the internet? By default, `sshd` only opens the forwarded port for Bastion's own loopback (`localhost`) - not the wide internet. That's a safety default. Want to push further? *(Optional stretch task):*

1. Edit `/etc/ssh/sshd_config` on Bastion, set `GatewayPorts yes`, then `sudo systemctl restart sshd`
2. Add an inbound rule to `bastion-sg` for TCP port 9000 from "My IP"
3. Now `curl http://BASTION_PUBLIC_IP:9000` from your laptop directly - same result, but from totally outside Bastion

NB:sudo sshd -T | grep gatewayports,

This stretch task is exactly what you'd use to test a real inbound webhook against code still running on your laptop.

**Common errors:**
| Symptom | Likely cause |
|---|---|
| `bind: Address already in use` | Something already using port 9000 on Bastion - pick a different port number |
| `curl: (7) Connection refused` on Bastion | Your local `python3 -m http.server 5000` isn't running, or you closed that terminal |
| Works from inside Bastion but not externally | Expected - see the `GatewayPorts` note above |

---

## Part 3 - Dynamic Port Forwarding: One Door, Anything Behind It

### 🌍 What is Dynamic Port Forwarding?

Dynamic Port Forwarding turns your Bastion into a **SOCKS5 proxy**. Unlike Local or Remote forwarding where you pre-define a single destination, Dynamic forwarding lets you decide the destination *on the fly*, per request - through one open tunnel.

Think of it like hiring the guard as a personal runner: *"I'm not going to tell you where to go in advance - I'll just hand you letters one at a time, and you deliver each one wherever it's addressed."*

```
YOUR LAPTOP  →  SOCKS5 proxy (localhost:1080)  →  SSH tunnel (port 22)  →  BASTION  →  ANYWHERE BASTION CAN REACH
```

---

### 📌 Real-World Use Case - Browse Internal Services Without a VPN

**The situation:** Your company has multiple internal services in a private VPC - a Grafana dashboard on port `3000`, a Jenkins CI server on port `8080`, an internal API on port `8443`. You are working remotely and need to access all of them. Setting up a full VPN is overkill for a quick debugging session, and requires IT involvement.

**Why it's done this way:**
- A VPN gives you full network-level access, which may violate least-privilege principles
- Dynamic forwarding gives you targeted access - only through the Bastion, only while the tunnel is alive
- You can access *any* internal service without reopening the SSH tunnel or typing a new command each time
- No VPN client to install, no IT ticket to raise - just SSH

**How it solves the problem:**
You open one tunnel with `-D 1080`. This creates a SOCKS5 proxy on your laptop at port 1080. Then you either configure your browser to route through it, or use `curl --socks5` per request. Every request flows through Bastion - so from the perspective of every internal service, the request is coming from inside the VPC.

**Advantages:**
- ✅ One tunnel, unlimited destinations - reach any service Bastion can reach
- ✅ No need to predict destinations in advance (unlike Local forwarding)
- ✅ Works at the browser level - set SOCKS5 proxy once and browse any internal URL
- ✅ Lightweight alternative to a full VPN for targeted access

**Disadvantages:**
- ❌ Requires configuring each application to use the SOCKS5 proxy - not all apps support it
- ❌ DNS may still resolve locally - use `--socks5-hostname` in curl or a browser extension like FoxyProxy for proper DNS routing through the tunnel
- ❌ No access control on which internal services can be reached - if Bastion can reach it, so can you
- ❌ All internet traffic from the browser goes through Bastion if the proxy is left enabled globally (can be slow)

---

### 🛠️ Step-by-Step

**Open the dynamic tunnel:**
```bash
ssh -i ~/.ssh/ssh-lab-key -D 1080 ec2-user@BASTION_PUBLIC_IP
```

Leave it running. In a second terminal:

```bash
curl --socks5 localhost:1080 http://APP_SERVER_PRIVATE_IP:8080
```

**→ What to expect:** The same `Hello from the private App Server` page - but notice you never typed App Server's IP into the `ssh` command this time. You decided the destination *after* the tunnel was already open, per request.

Now try a second, completely different destination through the exact same tunnel - no new SSH session needed:
```bash
curl --socks5 localhost:1080 https://ifconfig.me
```

**🤔 Curiosity check:** What IP does that print - yours, or Bastion's? It prints **Bastion's public IP**, because that request physically left from Bastion's network interface. This is the exact mechanism VPNs and corporate proxies rely on.

**For the full browser experience** - go to your browser's network/proxy settings:
- SOCKS5 host: `localhost`
- Port: `1080`

Now browse to `http://APP_SERVER_PRIVATE_IP:8080` - your browser, no special flags, reaching a private VPC address. This is how DevOps engineers access internal Grafana, Jenkins, or Kibana dashboards on a remote VPN-free session.



Host i-* m-*
 ProxyCommand ssh -c "aws ssm --target %h -aws-document AWS-StartSSHSession --parameter portnumber=%p"
User ec2-user
IdentityFile /.ssh/key


**Common errors:**
| Symptom | Likely cause |
|---|---|
| `curl: (97) no auth method found` | Use `--socks5-hostname` instead of `--socks5` so DNS also resolves through the tunnel |
| Browser pages time out | Confirm proxy type is specifically **SOCKS5**, not HTTP proxy - they are not interchangeable |
| Can reach App Server but not other internal IPs | Check Bastion's security group - it may only allow outbound to `appserver-sg` |

---

## Part 4 - Meet the SSH Files

You'll already recognize a table like this one:

| File | Location | Purpose |
|---|---|---|
| `known_hosts` | `~/.ssh/known_hosts` (client) | Fingerprints of servers you've connected to before |
| `authorized_keys` | `~/.ssh/authorized_keys` (server) | Public keys allowed to log in as this user |
| `id_ed25519` | `~/.ssh/id_ed25519` (client) | Your private key - never share |
| `id_ed25519.pub` | `~/.ssh/id_ed25519.pub` (client) | Your public key - copy to servers |
| `config` | `~/.ssh/config` (client) | Shortcuts for frequent connections |
| `sshd_config` | `/etc/ssh/sshd_config` (server) | Server-side rules: who can connect, and how |

Every one of those is a plain text file. We're not going to *read about* them - Bastion is still running, so let's go look at the real ones.

> If you already terminated your instances from a previous pass, just relaunch **Bastion only** (Part 0, Steps 1 and 3) - App Server isn't needed for this part.

### 4.1 - `authorized_keys`: Why Your Key Actually Works

```bash
ssh -i ~/.ssh/ssh-lab-key ec2-user@BASTION_PUBLIC_IP "cat ~/.ssh/authorized_keys"
```

Now compare it to your own public key:
```bash
cat ~/.ssh/ssh-lab-key.pub
```

**→ What to expect:** The two should be character-for-character identical. AWS didn't do anything clever - it just pasted your public key into a text file on the server. That single line is the *entire* reason you're allowed in.

**🤔 Try this (carefully):** Open a *second* terminal first and confirm you're still connected to Bastion in it as a safety net. Then in the first terminal:
```bash
ssh -i ~/.ssh/ssh-lab-key ec2-user@BASTION_PUBLIC_IP
sudo sed -i '1s/^/#/' ~/.ssh/authorized_keys   # comments out your key
exit
ssh -i ~/.ssh/ssh-lab-key ec2-user@BASTION_PUBLIC_IP   # try reconnecting
```
**→ What to expect:** `Permission denied (publickey)`. This is, character for character, what "revoking someone's SSH access" actually means - there's no special button, just deleting a line. Use your safety-net terminal to undo the `sed` (remove the leading `#`) before moving on.

### 4.2 - `known_hosts`: The File That Protects *You*

```bash
grep BASTION_PUBLIC_IP ~/.ssh/known_hosts
```

**→ What to expect:** One long line - Bastion's IP, key type, and a base64 fingerprint. This got written the very first time you connected, when SSH asked *"are you sure you want to continue connecting (yes/no)?"* and you typed yes.

**🤔 Try this:** Open `~/.ssh/known_hosts` in a text editor, find that line, and change one random character in the fingerprint. Save it, then try to SSH into Bastion again.

**→ What to expect:** `WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!` - and SSH will refuse to connect. This is the exact mechanism that protects you from a man-in-the-middle attack. It would also legitimately trigger if you terminated Bastion and relaunched a new one at the same IP - a brand-new instance has a brand-new host key.

Fix your sabotage:
```bash
ssh-keygen -R BASTION_PUBLIC_IP
ssh -i ~/.ssh/ssh-lab-key ec2-user@BASTION_PUBLIC_IP   # re-accept the real fingerprint
```

### 4.3 - `config`: Collapsing Every Command You've Typed So Far

Create or open `~/.ssh/config` and add:
```
Host bastion
    HostName BASTION_PUBLIC_IP
    User ec2-user
    IdentityFile ~/.ssh/ssh-lab-key

Host bastion-tunnel
    HostName BASTION_PUBLIC_IP
    User ec2-user
    IdentityFile ~/.ssh/ssh-lab-key
    LocalForward 8080 APP_SERVER_PRIVATE_IP:8080

Host bastion-rdp
    HostName BASTION_PUBLIC_IP
    User ec2-user
    IdentityFile ~/.ssh/ssh-lab-key
    LocalForward 13389 WINDOWS_EC2_PRIVATE_IP:3389

Host bastion-proxy
    HostName BASTION_PUBLIC_IP
    User ec2-user
    IdentityFile ~/.ssh/ssh-lab-key
    DynamicForward 1080
```

**→ What to expect:**
- `ssh bastion` - plain SSH login, no tunnel
- `ssh bastion-tunnel` - local forward to App Server web app baked in automatically
- `ssh bastion-rdp` - local forward to Windows RDP baked in automatically
- `ssh bastion-proxy` - SOCKS5 dynamic proxy baked in automatically

Try each one. This is how senior engineers set up their `~/.ssh/config` so they never type the full command again.

### 4.4 - `sshd_config`: The Server's Rulebook

```bash
ssh bastion "grep -E 'PubkeyAuthentication|PasswordAuthentication|GatewayPorts' /etc/ssh/sshd_config"
```

**→ What to expect:** `PubkeyAuthentication yes` and `PasswordAuthentication no`. That second line is *why* Step 1 (a key pair) was ever necessary - this server has password login switched off entirely, by default, on every fresh EC2 instance.

**🤔 Curiosity check:** If you did the optional stretch task in Part 2 (setting `GatewayPorts yes`), run this command again - you'll see your own edit sitting there. That single line in this one file was the entire difference between "only Bastion sees the forwarded port" and "anyone on the internet can."

---

## Quick Reference - All Three Tunnels at a Glance

| | Local (`-L`) | Remote (`-R`) | Dynamic (`-D`) |
|---|---|---|---|
| **Direction** | Remote → Your laptop | Your laptop → Remote | Any direction, per request |
| **You access** | A service on the remote/private network | Your laptop's service from a remote machine | Any service the SSH server can reach |
| **Real-world use** | Private DB, internal app, RDP to Windows EC2 | Webhook testing, sharing local dev server | Browse internal dashboards, multi-service access |
| **Destination fixed?** | ✅ Yes, defined upfront | ✅ Yes, defined upfront | ❌ No, decided per request |
| **Protocol** | Any TCP | Any TCP | SOCKS5 (TCP) |
| **Needs proxy config?** | ❌ No | ❌ No | ✅ Yes (browser or curl flag) |
| **Best for** | Secure DB access, RDP without VPN | Inbound webhook testing | VPN-lite for internal services |

---

## Part 5 - Cleanup (Don't Skip This)

EC2 console → select both `Bastion` and `AppServer` (and Windows EC2 if launched) → **Instance state → Terminate instance**.

Optionally delete the two security groups afterward (the console will block you from deleting them while instances reference them).

---

## Recap - Quiz Yourself

Before you close this out, see if you can answer these without scrolling back up:

1. In Part 1 Scenario A, which machine made the actual outbound connection to App Server - your laptop, or Bastion?
2. In Part 1 Scenario B, why is it safer to RDP through a tunnel than to open port 3389 on the security group?
3. In Part 2, why did your laptop never need an open inbound port on your home router?
4. In Part 3, what's the one thing that's *different* about how the destination gets decided, compared to Parts 1 and 2?
5. If App Server's security group only allows traffic from `bastion-sg`, why does the curl in Part 1 succeed, but the direct curl from your laptop in Part 0/Step 6 fails?
6. Which file would you edit to revoke someone's SSH access to a server, and which file would you check if SSH suddenly warns you a server's identity "has changed"?
7. You have three internal services to access - Grafana, Jenkins, and an internal API. Would you use Local or Dynamic forwarding? Why?

If you can answer all seven in your own words, the mental model has actually landed - not just the commands.

How it works
SSM Session Manager creates a secure channel to the instance over the SSM agent (which talks outbound to AWS, no inbound ports needed at all — not even 22). You can then tunnel SSH through that channel using a small CLI plugin. So you still use your normal ssh command and key, but instead of routing over TCP/22 directly, it routes through AWS's API.
Setup steps
1. Install the Session Manager plugin (one-time, on your WSL/Linux machine)
bashcurl "https://s3.amazonaws.com/session-manager-downloads/plugin/latest/ubuntu_64bit/session-manager-plugin.deb" -o session-manager-plugin.deb
sudo dpkg -i session-manager-plugin.deb
Verify:
bashsession-manager-plugin
2. Make sure the target instance has the right setup

The SSM Agent must be running on the instance (pre-installed on Amazon Linux 2/2023 AMIs).
The instance needs an IAM role attached with the AmazonSSMManagedInstanceCore policy.
The instance needs outbound internet access (NAT Gateway or VPC endpoints for SSM) — it does NOT need a public IP or open inbound SSH.

3. Add this to your ~/.ssh/config on your WSL machine
# ~/.ssh/config
host i-* mi-*
    ProxyCommand sh -c "aws ssm start-session --target %h --document-name AWS-StartSSHSession --parameters 'portNumber=%p'"
    User ec2-user
    IdentityFile ~/.ssh/new-key
This tells SSH: whenever you connect to something matching an instance ID (i-xxxxxxxx), route the connection through SSM instead of a direct TCP connection.
4. Connect using the instance ID instead of an IP
bashssh -i ~/.ssh/new-key ec2-user@i-0123456789abcdef0
You'll need the actual instance ID of your private App Server — get it from:
bashaws ec2 describe-instances --filters "Name=private-ip-address,Values=172.31.22.41" --query "Reservations[].Instances[].InstanceId" --output text
5. For port forwarding (no SSH key needed at all, if you'd rather skip key management)
You can also tunnel a port directly through SSM without SSH:
bashaws ssm start-session \
  --target i-0123456789abcdef0 \
  --document-name AWS-StartPortForwardingSession \
  --parameters '{"portNumber":["8080"],"localPortNumber":["8080"]}'
Then curl localhost:8080 like before — no key, no bastion, just IAM permissions controlling who can open the session.
Quick checklist if it doesn't connect:

aws ssm describe-instance-information — confirms the instance is actually registered with SSM (if it's missing, the agent isn't running or the IAM role is wrong).
Your AWS CLI credentials need ssm:StartSession permission.
aws configure should be set up in your WSL terminal with valid credentials.
