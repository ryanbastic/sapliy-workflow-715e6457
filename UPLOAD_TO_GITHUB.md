# 📤 Upload to GitHub - Complete Guide

This guide will help you upload the Sapliy Automation project to a randomly named GitHub repository.

## ✅ Prerequisites Check

Before starting, verify you have:

- [ ] GitHub account
- [ ] Git installed (`git --version`)
- [ ] One of:
  - GitHub CLI (`gh --version`)
  - Personal Access Token
  - Browser access to github.com

## 🎯 Method 1: Automated Deploy Script (Easiest)

This is the **recommended** method - it does everything automatically!

### Step 1: Navigate to Project
```bash
cd /home/genoeg/go/src/github.com/ryanbastic/openbisque/cmd/sapliy-automation
```

### Step 2: Make Script Executable
```bash
chmod +x deploy.sh
```

### Step 3: Run Deploy Script
```bash
./deploy.sh
```

The script will:
1. Generate a random repository name (e.g., `sapliy-workflow-a3f9c8d2`)
2. Detect your GitHub authentication method
3. Create the repository
4. Initialize git
5. Commit all files
6. Push to GitHub
7. Give you the repository URL

### Expected Output
```
╔════════════════════════════════════════════╗
║  Sapliy Automation - Deployment Helper    ║
╚════════════════════════════════════════════╝

Generated repository name: sapliy-workflow-a3f9c8d2

✓ GitHub CLI (gh) detected
Using GitHub CLI to create repository...
✓ Already authenticated with GitHub

Creating repository: sapliy-workflow-a3f9c8d2
[main (root-commit) 1a2b3c4] Initial commit: Sapliy Automation Workflow Engine
 13 files changed, 2000 insertions(+)
✓ Repository created at https://github.com/YOUR_USERNAME/sapliy-workflow-a3f9c8d2

═══════════════════════════════════════════
✓ Repository successfully created!
═══════════════════════════════════════════

Repository URL:
https://github.com/YOUR_USERNAME/sapliy-workflow-a3f9c8d2
```

---

## 🔑 Method 2: Using GitHub CLI (Manual)

If you prefer manual control:

### Step 1: Authenticate (if not already)
```bash
gh auth login
```

### Step 2: Navigate to Project
```bash
cd /home/genoeg/go/src/github.com/ryanbastic/openbisque/cmd/sapliy-automation
```

### Step 3: Generate Random Name
```bash
REPO_NAME="sapliy-workflow-$(openssl rand -hex 4)"
echo "Repository name: $REPO_NAME"
```

### Step 4: Initialize Git
```bash
git init
git add .
git commit -m "Initial commit: Sapliy Automation Workflow Engine

Built from workflow diagram showing:
- Event-driven workflow execution
- Approval system with timeout
- Conditional branching
- Webhook integration
- Data filtering"
```

### Step 5: Create and Push
```bash
gh repo create "$REPO_NAME" --public --description "Workflow automation engine in Go" --source=. --remote=origin --push
```

### Step 6: Get URL
```bash
gh repo view --web
```

---

## 🌐 Method 3: Using GitHub Web Interface

For those who prefer a GUI:

### Step 1: Create Local Git Repository
```bash
cd /home/genoeg/go/src/github.com/ryanbastic/openbisque/cmd/sapliy-automation

# Generate random name
REPO_NAME="sapliy-workflow-$(openssl rand -hex 4)"
echo "Your repository name: $REPO_NAME"

# Initialize git
git init
git add .
git commit -m "Initial commit: Sapliy Automation Workflow Engine"
```

### Step 2: Create GitHub Repository
1. Open browser: https://github.com/new
2. Repository name: Use the `$REPO_NAME` from above (e.g., `sapliy-workflow-a3f9c8d2`)
3. Description: `Workflow automation engine in Go - converted from visual diagram`
4. Visibility: **Public**
5. **DO NOT** initialize with README, .gitignore, or license
6. Click "Create repository"

### Step 3: Push to GitHub
GitHub will show you commands. Use these instead:

```bash
git branch -M main
git remote add origin https://github.com/YOUR_USERNAME/$REPO_NAME.git
git push -u origin main
```

### Step 4: Verify
Visit: `https://github.com/YOUR_USERNAME/$REPO_NAME`

---

## 🔐 Method 4: Using Personal Access Token

If you have a GitHub token:

### Step 1: Set Token
```bash
export GITHUB_TOKEN="ghp_yourtoken123456789"
```

### Step 2: Navigate to Project
```bash
cd /home/genoeg/go/src/github.com/ryanbastic/openbisque/cmd/sapliy-automation
```

### Step 3: Run Deploy Script
The deploy.sh script will automatically detect the token:
```bash
chmod +x deploy.sh
./deploy.sh
```

### OR Manual Method with Token:

```bash
# Generate repo name
REPO_NAME="sapliy-workflow-$(openssl rand -hex 4)"

# Create repository via API
curl -L \
  -X POST \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GITHUB_TOKEN" \
  -H "X-GitHub-Api-Version: 2022-11-28" \
  https://api.github.com/user/repos \
  -d "{
    \"name\":\"$REPO_NAME\",
    \"description\":\"Workflow automation engine in Go\",
    \"private\":false
  }"

# Get your username
USERNAME=$(curl -s -H "Authorization: Bearer $GITHUB_TOKEN" https://api.github.com/user | jq -r .login)

# Initialize and push
git init
git add .
git commit -m "Initial commit: Sapliy Automation Workflow Engine"
git branch -M main
git remote add origin "https://github.com/$USERNAME/$REPO_NAME.git"
git push -u origin main

# Print URL
echo "Repository URL: https://github.com/$USERNAME/$REPO_NAME"
```

---

## 🎲 Repository Name Examples

The deploy script generates random names like:

- `sapliy-workflow-a3f9c8d2`
- `sapliy-workflow-7b2e5f91`
- `sapliy-workflow-c4d8a6e3`
- `sapliy-workflow-1f4a7d9b`
- `sapliy-workflow-e8c6b2a5`

You can also choose your own name if you prefer!

---

## ✅ Verification Checklist

After upload, verify your repository has:

- [ ] README.md
- [ ] main.go
- [ ] main_test.go
- [ ] go.mod
- [ ] Makefile
- [ ] Dockerfile
- [ ] LICENSE
- [ ] QUICKSTART.md
- [ ] ARCHITECTURE.md
- [ ] DEPLOYMENT.md
- [ ] PROJECT_SUMMARY.md
- [ ] examples.sh
- [ ] deploy.sh
- [ ] .gitignore

Total: **13 files**

---

## 🔍 Troubleshooting

### "Permission denied" Error
```bash
chmod +x deploy.sh
```

### "gh: command not found"
Install GitHub CLI:
```bash
# macOS
brew install gh

# Ubuntu/Debian
sudo apt install gh

# Or use another method
```

### "Not authenticated"
```bash
gh auth login
```

### "Repository already exists"
The random name collided (very rare). Just run again:
```bash
./deploy.sh
```

### Git "not a git repository"
```bash
cd /home/genoeg/go/src/github.com/ryanbastic/openbisque/cmd/sapliy-automation
git init
```

### Can't push - authentication failed
Use GitHub CLI or create a personal access token:
https://github.com/settings/tokens

---

## 📋 Quick Command Reference

```bash
# Navigate
cd /home/genoeg/go/src/github.com/ryanbastic/openbisque/cmd/sapliy-automation

# Make executable
chmod +x deploy.sh

# Deploy (easiest)
./deploy.sh

# OR GitHub CLI
gh repo create "sapliy-workflow-$(openssl rand -hex 4)" --public --source=. --push

# Check status
git status
git remote -v
```

---

## 🎯 After Upload

Once uploaded, you can:

### 1. Clone Anywhere
```bash
git clone https://github.com/YOUR_USERNAME/sapliy-workflow-XXXXXXXX.git
cd sapliy-workflow-XXXXXXXX
make build
make run
```

### 2. Share with Others
Send them the repository URL!

### 3. Continue Development
```bash
# Make changes
git add .
git commit -m "Add new feature"
git push
```

### 4. Enable GitHub Actions
Add `.github/workflows/test.yml` for CI/CD

### 5. Add Topics
On GitHub, add topics:
- `golang`
- `workflow`
- `automation`
- `workflow-engine`
- `approval-system`

---

## 🎉 Success!

You should now have:
- ✅ Repository on GitHub
- ✅ All files committed
- ✅ Public repository URL
- ✅ Ready to share

**Example URL**:
```
https://github.com/YOUR_USERNAME/sapliy-workflow-a3f9c8d2
```

Share this URL with anyone who wants to use your workflow engine!

---

## 📞 Need Help?

If you encounter issues:

1. Check the error message
2. Review this guide for the specific error
3. Try the automated deploy.sh script
4. Check GitHub's status: https://www.githubstatus.com/

## 🚀 Ready to Deploy?

Choose your method and follow the steps above. The easiest is:

```bash
cd /home/genoeg/go/src/github.com/ryanbastic/openbisque/cmd/sapliy-automation
chmod +x deploy.sh
./deploy.sh
```

Good luck! 🍀
