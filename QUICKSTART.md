# Quick Start Guide

Get up and running with Sapliy Automation in 5 minutes!

## Prerequisites

- Go 1.22 or later
- curl (for testing)
- jq (optional, for pretty JSON output)

## Installation

### Option 1: Clone from GitHub (after deployment)
```bash
git clone https://github.com/YOUR_USERNAME/sapliy-workflow-XXXXXXXX.git
cd sapliy-workflow-XXXXXXXX
```

### Option 2: Build from source (current location)
```bash
cd /home/genoeg/go/src/github.com/ryanbastic/openbisque/cmd/sapliy-automation
```

## Build

```bash
# Using Make (recommended)
make build

# Or manually
go build -o sapliy-automation main.go
```

## Run

```bash
# Using Make
make run

# Or manually
./sapliy-automation
```

You should see:
```
Starting Sapliy Automation Workflow Server on :9090
Endpoints:
  POST /trigger     - Trigger a workflow
  GET  /approvals   - List pending approvals
  POST /approve     - Approve a request
  POST /reject      - Reject a request
```

## Basic Usage

### 1. Start a Workflow

In a new terminal:

```bash
curl -X POST http://localhost:9090/trigger \
  -H "Content-Type: application/json" \
  -d '{
    "type": "payment.request",
    "payload": {
      "value": "approved",
      "expected_value": "approved",
      "amount": "500.00",
      "customer": "Acme Corp"
    }
  }'
```

Response:
```json
{
  "status": "workflow started",
  "event": "payment.request"
}
```

### 2. Check Pending Approvals

```bash
curl http://localhost:9090/approvals | jq '.'
```

Response:
```json
{
  "pending_approvals": [
    {
      "ID": "approval-1707393600000000000",
      "ApproverRole": "Admin",
      "TimeoutHours": 24,
      "Message": "Please approve payment of {{amount}} for {{customer}}...",
      "Event": {
        "Type": "payment.request",
        "Payload": {
          "amount": "500.00",
          "customer": "Acme Corp",
          "value": "approved",
          "expected_value": "approved"
        }
      },
      "CreatedAt": "2026-02-08T12:34:56Z"
    }
  ],
  "count": 1
}
```

### 3. Approve the Request

Copy the approval ID from above and approve it:

```bash
curl -X POST http://localhost:9090/approve \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": "approval-1707393600000000000"
  }'
```

Response:
```json
{
  "status": "approved",
  "id": "approval-1707393600000000000"
}
```

### 4. Check the Server Logs

Back in the server terminal, you'll see the workflow execution:

```
Event triggered: payment.request
Step 1: Requesting approval...
Waiting for approval (timeout: 24h0m0s)...
Approval request approval-1707393600000000000 approved
Approval received, continuing workflow...
Step 2: Evaluating condition...
Condition evaluation: value=approved, expected=approved, result=true
Condition met, taking true path...
Sending webhook to http://localhost:8080 with payload: ...
```

## Test Different Scenarios

### Scenario 1: Workflow with True Path (Webhook)

This triggers the webhook because condition is met:

```bash
curl -X POST http://localhost:9090/trigger \
  -H "Content-Type: application/json" \
  -d '{
    "type": "test.webhook",
    "payload": {
      "value": "match",
      "expected_value": "match"
    }
  }'

# Wait a moment, then approve
APPROVAL_ID=$(curl -s http://localhost:9090/approvals | jq -r '.pending_approvals[0].ID')
curl -X POST http://localhost:9090/approve \
  -H "Content-Type: application/json" \
  -d "{\"request_id\":\"$APPROVAL_ID\"}"
```

### Scenario 2: Workflow with False Path (Filter)

This goes through the filter because condition is not met:

```bash
curl -X POST http://localhost:9090/trigger \
  -H "Content-Type: application/json" \
  -d '{
    "type": "test.filter",
    "payload": {
      "value": "A",
      "expected_value": "B"
    }
  }'

# Approve it
APPROVAL_ID=$(curl -s http://localhost:9090/approvals | jq -r '.pending_approvals[0].ID')
curl -X POST http://localhost:9090/approve \
  -H "Content-Type: application/json" \
  -d "{\"request_id\":\"$APPROVAL_ID\"}"
```

### Scenario 3: Rejecting a Request

```bash
curl -X POST http://localhost:9090/trigger \
  -H "Content-Type: application/json" \
  -d '{
    "type": "test.reject",
    "payload": {
      "value": "test"
    }
  }'

# Reject it
APPROVAL_ID=$(curl -s http://localhost:9090/approvals | jq -r '.pending_approvals[0].ID')
curl -X POST http://localhost:9090/reject \
  -H "Content-Type: application/json" \
  -d "{\"request_id\":\"$APPROVAL_ID\"}"
```

## Run All Examples

We've included a script that runs multiple examples:

```bash
make examples

# Or manually:
chmod +x examples.sh
./examples.sh
```

## Testing with a Webhook Receiver

To actually receive webhooks, start a simple HTTP server:

### Option 1: Using netcat
```bash
# In a separate terminal
while true; do nc -l 8080; done
```

### Option 2: Using Python
```bash
# In a separate terminal
python3 -m http.server 8080
```

### Option 3: Using a proper server
Create `webhook-receiver.go`:
```go
package main

import (
    "fmt"
    "io"
    "log"
    "net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)
    log.Printf("Received webhook: %s", string(body))
    fmt.Fprintf(w, "OK")
}

func main() {
    http.HandleFunc("/", handler)
    log.Println("Webhook receiver listening on :8080")
    http.ListenAndServe(":8080", nil)
}
```

Then run:
```bash
go run webhook-receiver.go
```

## Next Steps

### Explore the Code
- Read `main.go` to understand the implementation
- Check `main_test.go` for test examples
- Review `ARCHITECTURE.md` for detailed design

### Customize the Workflow
Edit `main.go` to change:
- Approval timeout (line 118: `timeoutHours`)
- Webhook URL (line 174: `webhookURL`)
- Condition logic (line 157-171: `evaluateCondition`)
- Filter logic (line 201-222: `executeFilter`)

### Run Tests
```bash
make test
make test-coverage
make bench
```

### Deploy to Production
```bash
# Build for production
go build -ldflags="-s -w" -o sapliy-automation main.go

# Or use Docker
make docker-build
make docker-run
```

## Troubleshooting

### Port Already in Use
If port 9090 is already in use, edit `main.go` line 298:
```go
port := ":9091"  // Change to available port
```

### Webhook Connection Refused
Make sure you have a server running on port 8080, or change the webhook URL in `main.go`.

### Can't Find Approval ID
List all approvals with:
```bash
curl -s http://localhost:9090/approvals | jq '.pending_approvals[].ID'
```

### Workflow Not Executing
Check the server logs for error messages. Enable verbose logging if needed.

## Quick Reference

### All Endpoints
```bash
# Trigger workflow
POST http://localhost:9090/trigger

# List approvals
GET http://localhost:9090/approvals

# Approve request
POST http://localhost:9090/approve

# Reject request
POST http://localhost:9090/reject
```

### Make Commands
```bash
make build          # Build the binary
make test           # Run tests
make test-coverage  # Generate coverage report
make run            # Build and run
make clean          # Clean build files
make examples       # Run example workflows
make help           # Show all commands
```

## Getting Help

- Read the full [README.md](README.md)
- Check [ARCHITECTURE.md](ARCHITECTURE.md) for design details
- Review [DEPLOYMENT.md](DEPLOYMENT.md) for deployment options
- Open an issue on GitHub

## What's Next?

Now that you have the basics working, you can:

1. **Customize workflows** - Modify the condition logic and actions
2. **Add persistence** - Store approvals in a database
3. **Implement authentication** - Add API keys or JWT tokens
4. **Scale horizontally** - Deploy multiple instances
5. **Add monitoring** - Integrate with Prometheus/Grafana
6. **Create a UI** - Build a web interface for workflow management

Happy automating! 🚀
