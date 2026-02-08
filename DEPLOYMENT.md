# Deployment Instructions

## Creating and Uploading to GitHub

Since I don't have direct access to create GitHub repositories, here's how you can upload this project:

### Option 1: Using GitHub CLI (gh)

If you have GitHub CLI installed:

```bash
cd /home/genoeg/go/src/github.com/ryanbastic/openbisque/cmd/sapliy-automation

# Generate a random repository name
REPO_NAME="sapliy-workflow-$(openssl rand -hex 4)"

# Create repository
gh repo create "$REPO_NAME" --public --source=. --remote=origin

# Initialize git if not already done
git init
git add .
git commit -m "Initial commit: Sapliy Automation Workflow Engine"

# Push to GitHub
git branch -M main
git push -u origin main

# Get the repository URL
echo "Repository created at: https://github.com/$(gh api user -q .login)/$REPO_NAME"
```

### Option 2: Using GitHub Web Interface

1. **Go to GitHub**: Visit https://github.com/new
2. **Create repository** with a random name like: `sapliy-workflow-a3f9c8d2`
3. **Initialize locally**:

```bash
cd /home/genoeg/go/src/github.com/ryanbastic/openbisque/cmd/sapliy-automation

git init
git add .
git commit -m "Initial commit: Sapliy Automation Workflow Engine

Built from workflow diagram showing:
- Event-driven workflow execution
- Approval system with timeout
- Conditional branching
- Webhook integration
- Data filtering

Implements a complete workflow automation engine in Go."

git branch -M main
git remote add origin https://github.com/YOUR_USERNAME/REPO_NAME.git
git push -u origin main
```

### Option 3: Using GitHub API with curl

If you have a GitHub personal access token:

```bash
cd /home/genoeg/go/src/github.com/ryanbastic/openbisque/cmd/sapliy-automation

# Set your GitHub token
export GITHUB_TOKEN="your_github_token_here"

# Generate random repo name
REPO_NAME="sapliy-workflow-$(openssl rand -hex 4)"

# Create repository via API
curl -L \
  -X POST \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GITHUB_TOKEN" \
  -H "X-GitHub-Api-Version: 2022-11-28" \
  https://api.github.com/user/repos \
  -d "{\"name\":\"$REPO_NAME\",\"description\":\"Workflow automation engine in Go - converted from visual diagram\",\"homepage\":\"https://github.com\",\"private\":false,\"has_issues\":true,\"has_projects\":true,\"has_wiki\":true}"

# Initialize and push
git init
git add .
git commit -m "Initial commit: Sapliy Automation Workflow Engine"
git branch -M main
git remote add origin "https://github.com/$(curl -s -H "Authorization: Bearer $GITHUB_TOKEN" https://api.github.com/user | jq -r .login)/$REPO_NAME.git"
git push -u origin main

# Print the repository URL
echo "Repository URL: https://github.com/$(curl -s -H "Authorization: Bearer $GITHUB_TOKEN" https://api.github.com/user | jq -r .login)/$REPO_NAME"
```

## Quick Deploy Script

I've created a helper script for you:

```bash
chmod +x deploy.sh
./deploy.sh
```

This will guide you through the deployment process.
