#!/bin/bash
# Deployment script for Sapliy Automation

set -e

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${BLUE}╔════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║  Sapliy Automation - Deployment Helper    ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════╝${NC}\n"

# Generate random repository name
REPO_NAME="sapliy-workflow-$(openssl rand -hex 4)"
echo -e "${GREEN}Generated repository name: ${YELLOW}$REPO_NAME${NC}\n"

# Check if gh CLI is available
if command -v gh &> /dev/null; then
    echo -e "${GREEN}✓ GitHub CLI (gh) detected${NC}"
    echo -e "${YELLOW}Using GitHub CLI to create repository...${NC}\n"
    
    # Check if authenticated
    if gh auth status &> /dev/null; then
        echo -e "${GREEN}✓ Already authenticated with GitHub${NC}\n"
        
        # Get current directory
        CURRENT_DIR=$(pwd)
        
        # Create the repository
        echo -e "${YELLOW}Creating repository: $REPO_NAME${NC}"
        
        # Initialize git if not already done
        if [ ! -d ".git" ]; then
            git init
            git add .
            git commit -m "Initial commit: Sapliy Automation Workflow Engine

Built from workflow diagram showing:
- Event-driven workflow execution with manual triggers
- Approval system with configurable timeout (24 hours)
- Conditional branching based on data values
- Webhook integration for external notifications
- Data filtering capabilities

Tech stack:
- Pure Go (no external dependencies)
- Concurrent workflow execution
- RESTful API for workflow management
- Thread-safe approval handling

Features:
- POST /trigger - Start a new workflow
- GET /approvals - List pending approvals
- POST /approve - Approve a request
- POST /reject - Reject a request

Converted from Sapliy-automation.png visual workflow diagram."
        fi
        
        # Create on GitHub
        gh repo create "$REPO_NAME" --public --description "Workflow automation engine in Go - converted from visual diagram" --source=. --remote=origin --push
        
        # Get the username
        USERNAME=$(gh api user -q .login)
        REPO_URL="https://github.com/$USERNAME/$REPO_NAME"
        
        echo -e "\n${GREEN}═══════════════════════════════════════════${NC}"
        echo -e "${GREEN}✓ Repository successfully created!${NC}"
        echo -e "${GREEN}═══════════════════════════════════════════${NC}\n"
        echo -e "${BLUE}Repository URL:${NC}"
        echo -e "${YELLOW}$REPO_URL${NC}\n"
        echo -e "${BLUE}Clone with:${NC}"
        echo -e "${YELLOW}git clone $REPO_URL${NC}\n"
        
    else
        echo -e "${RED}✗ Not authenticated with GitHub${NC}"
        echo -e "${YELLOW}Please run: gh auth login${NC}\n"
        exit 1
    fi
    
elif [ ! -z "$GITHUB_TOKEN" ]; then
    echo -e "${GREEN}✓ GitHub token detected in environment${NC}"
    echo -e "${YELLOW}Using GitHub API to create repository...${NC}\n"
    
    # Create repository via API
    RESPONSE=$(curl -s -L \
      -X POST \
      -H "Accept: application/vnd.github+json" \
      -H "Authorization: Bearer $GITHUB_TOKEN" \
      -H "X-GitHub-Api-Version: 2022-11-28" \
      https://api.github.com/user/repos \
      -d "{\"name\":\"$REPO_NAME\",\"description\":\"Workflow automation engine in Go - converted from visual diagram\",\"private\":false,\"has_issues\":true,\"has_projects\":true,\"has_wiki\":true}")
    
    # Get username
    USERNAME=$(curl -s -H "Authorization: Bearer $GITHUB_TOKEN" https://api.github.com/user | jq -r .login)
    REPO_URL="https://github.com/$USERNAME/$REPO_NAME"
    
    # Initialize and push
    if [ ! -d ".git" ]; then
        git init
        git add .
        git commit -m "Initial commit: Sapliy Automation Workflow Engine"
    fi
    
    git branch -M main
    git remote add origin "$REPO_URL.git"
    git push -u origin main
    
    echo -e "\n${GREEN}═══════════════════════════════════════════${NC}"
    echo -e "${GREEN}✓ Repository successfully created!${NC}"
    echo -e "${GREEN}═══════════════════════════════════════════${NC}\n"
    echo -e "${BLUE}Repository URL:${NC}"
    echo -e "${YELLOW}$REPO_URL${NC}\n"
    
else
    echo -e "${YELLOW}⚠ Manual deployment required${NC}\n"
    echo -e "Neither GitHub CLI nor GITHUB_TOKEN environment variable found.\n"
    echo -e "${BLUE}Please choose one of these options:${NC}\n"
    
    echo -e "${GREEN}Option 1: Install GitHub CLI${NC}"
    echo -e "  ${YELLOW}brew install gh${NC}  (macOS)"
    echo -e "  ${YELLOW}sudo apt install gh${NC}  (Ubuntu/Debian)"
    echo -e "  Then run: ${YELLOW}gh auth login${NC}\n"
    
    echo -e "${GREEN}Option 2: Set GitHub Token${NC}"
    echo -e "  ${YELLOW}export GITHUB_TOKEN='your_token_here'${NC}"
    echo -e "  Get token from: https://github.com/settings/tokens\n"
    
    echo -e "${GREEN}Option 3: Manual Upload${NC}"
    echo -e "  1. Go to: ${YELLOW}https://github.com/new${NC}"
    echo -e "  2. Create repository with name: ${YELLOW}$REPO_NAME${NC}"
    echo -e "  3. Run these commands:\n"
    echo -e "     ${YELLOW}cd $(pwd)${NC}"
    echo -e "     ${YELLOW}git init${NC}"
    echo -e "     ${YELLOW}git add .${NC}"
    echo -e "     ${YELLOW}git commit -m 'Initial commit: Sapliy Automation Workflow Engine'${NC}"
    echo -e "     ${YELLOW}git branch -M main${NC}"
    echo -e "     ${YELLOW}git remote add origin https://github.com/YOUR_USERNAME/$REPO_NAME.git${NC}"
    echo -e "     ${YELLOW}git push -u origin main${NC}\n"
    
    exit 1
fi

echo -e "${GREEN}Deployment complete!${NC}\n"
echo -e "${BLUE}Next steps:${NC}"
echo -e "  1. View your repository: ${YELLOW}$REPO_URL${NC}"
echo -e "  2. Build the project: ${YELLOW}go build${NC}"
echo -e "  3. Run the server: ${YELLOW}./sapliy-automation${NC}"
echo -e "  4. Try examples: ${YELLOW}./examples.sh${NC}\n"
