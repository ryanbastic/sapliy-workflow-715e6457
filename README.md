# Sapliy Automation - Workflow Engine

A Go-based workflow automation engine inspired by visual workflow builders. This implementation provides:

- **Event-driven workflow execution** with manual triggers
- **Approval workflows** with timeout support
- **Conditional branching** based on data values
- **Webhook integration** for external notifications
- **Data filtering** capabilities

## Architecture

The workflow follows this pattern:

```
Event Trigger (Manual)
    ↓
Approval Required (Admin, 24h timeout)
    ↓ (Approved)
Condition Check (if value ==)
    ├─ True Path → Webhook (POST to localhost:8080)
    └─ False Path → Filter (if null == 0)
```

## Features

### 1. Event Trigger
- Manually triggered workflows via HTTP API
- Supports custom event types and payloads

### 2. Approval System
- Configurable approver roles
- Timeout mechanism (default 24 hours)
- Three possible outcomes: Approved, Rejected, or Timeout

### 3. Conditional Logic
- Evaluate data conditions
- Branch execution based on results
- Support for true/false paths

### 4. Webhook Actions
- HTTP POST requests to configured endpoints
- Custom payload with event data
- Status tracking

### 5. Data Filtering
- Apply filters to workflow data
- Control data flow based on conditions

## API Endpoints

### Trigger Workflow
```bash
POST /trigger
Content-Type: application/json

{
  "type": "manual.triggered",
  "payload": {
    "value": "test",
    "expected_value": "test",
    "amount": "100.00",
    "customer": "Acme Corp"
  }
}
```

### List Pending Approvals
```bash
GET /approvals
```

Response:
```json
{
  "pending_approvals": [
    {
      "ID": "approval-1234567890",
      "ApproverRole": "Admin",
      "TimeoutHours": 24,
      "Message": "Please approve payment of {{amount}} for {{customer}}...",
      "CreatedAt": "2026-02-08T12:00:00Z"
    }
  ],
  "count": 1
}
```

### Approve Request
```bash
POST /approve
Content-Type: application/json

{
  "request_id": "approval-1234567890"
}
```

### Reject Request
```bash
POST /reject
Content-Type: application/json

{
  "request_id": "approval-1234567890"
}
```

## Usage

### Building
```bash
go build -o sapliy-automation main.go
```

### Running
```bash
./sapliy-automation
```

The server starts on port 9090 by default.

### Example Workflow

1. **Start the workflow server:**
```bash
./sapliy-automation
```

2. **Start a test webhook receiver (in another terminal):**
```bash
# Simple webhook receiver
nc -l 8080
```

3. **Trigger a workflow:**
```bash
curl -X POST http://localhost:9090/trigger \
  -H "Content-Type: application/json" \
  -d '{
    "type": "payment.request",
    "payload": {
      "value": "approved",
      "expected_value": "approved",
      "amount": "500.00",
      "customer": "ABC Company"
    }
  }'
```

4. **Check pending approvals:**
```bash
curl http://localhost:9090/approvals
```

5. **Approve the request:**
```bash
curl -X POST http://localhost:9090/approve \
  -H "Content-Type: application/json" \
  -d '{"request_id": "approval-XXXXXXXXXX"}'
```

## Workflow Behavior

### When Condition is Met (True Path)
If the `value` field in the payload equals `expected_value`:
- Workflow takes the **true path**
- Sends webhook to `http://localhost:8080`
- Includes event type and data in webhook payload

### When Condition is Not Met (False Path)
If the condition fails:
- Workflow takes the **false path**
- Executes the filter step
- Checks for null values in the payload

### Approval Outcomes

**Approved:**
- Workflow continues to condition check
- Normal execution flow

**Rejected:**
- Workflow terminates immediately
- No further steps executed

**Timeout:**
- After 24 hours (configurable)
- Workflow terminates automatically

## Implementation Details

### Concurrency
- Each workflow runs in its own goroutine
- Thread-safe approval request management
- Mutex-protected shared state

### Timeout Mechanism
- Uses Go's `time.After` for timeout handling
- Automatic cleanup of expired approvals
- No polling required

### Error Handling
- Graceful handling of webhook failures
- Validation of input data
- Comprehensive logging

## Configuration

To modify workflow behavior, edit these constants in `main.go`:

```go
// Default approver role
approverRole := "Admin"

// Timeout in hours
timeoutHours := 24

// Webhook URL
webhookURL := "http://localhost:8080"

// Server port
port := ":9090"
```

## Testing

### Unit Test Example
```bash
# Test event trigger
curl -X POST http://localhost:9090/trigger \
  -H "Content-Type: application/json" \
  -d '{"type":"test","payload":{"value":"test","expected_value":"test"}}'

# Verify workflow started
# Check logs for execution steps
```

### Integration Test
```bash
# 1. Start the server
go run main.go &

# 2. Trigger workflow
WORKFLOW_RESPONSE=$(curl -s -X POST http://localhost:9090/trigger \
  -H "Content-Type: application/json" \
  -d '{"type":"test","payload":{}}')

# 3. Get approval ID
APPROVAL_ID=$(curl -s http://localhost:9090/approvals | jq -r '.pending_approvals[0].ID')

# 4. Approve
curl -X POST http://localhost:9090/approve \
  -H "Content-Type: application/json" \
  -d "{\"request_id\":\"$APPROVAL_ID\"}"
```

## License

MIT License

## Author

Generated from workflow diagram: Sapliy-automation.png
