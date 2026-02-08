# Architecture Documentation

## Overview

This project is a Go implementation of the workflow automation system depicted in the Sapliy-automation.png diagram. It converts a visual workflow builder concept into a production-ready Go service.

## Visual Workflow Diagram

The original workflow diagram shows:

```
┌─────────────────────────────────────────────────────────────────┐
│                         WORKFLOW PIPELINE                        │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────────┐                     ┌──────────────────────┐  │
│  │ Event Trigger│                     │ Approval Required    │  │
│  │  (Manual)    │────────────────────>│ - Role: Admin        │  │
│  │              │                     │ - Timeout: 24h       │  │
│  └──────────────┘                     │ - Message: "Please..." │
│                                       └──────────┬───────────┘  │
│                                                  │              │
│                                  Approved ───────┤              │
│                                                  │              │
│                                                  ↓              │
│                                       ┌──────────────────┐      │
│                                       │   Condition      │      │
│                                       │  if value ==     │      │
│                                       └────┬────────┬────┘      │
│                                            │        │           │
│                                      True  │        │  False    │
│                                            │        │           │
│                              ┌─────────────┘        └────────┐  │
│                              ↓                               ↓  │
│                    ┌─────────────────┐            ┌─────────────┐
│                    │    Webhook      │            │   Filter    │
│                    │ POST localhost  │            │ if null==0  │
│                    │ :8080           │            └─────────────┘
│                    └─────────────────┘                          │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

## Component Details

### 1. Event Trigger
**Type**: Manual Trigger  
**Implementation**: `EventTrigger()` method

- Accepts manual events via HTTP POST to `/trigger`
- Event structure includes:
  - `type`: Event type identifier (e.g., "manual.triggered")
  - `payload`: Map of event data
- Spawns a new goroutine for each workflow execution
- Non-blocking design for concurrent workflows

**Code Location**: `main.go:93-98`

### 2. Approval Required
**Configuration**:
- **Approver Role**: Admin
- **Timeout**: 24 hours
- **Message**: Customizable approval message

**Implementation**: `approvalRequired()` method

Features:
- Channel-based approval mechanism
- Timeout enforcement using `time.After()`
- Three possible outcomes:
  1. Approved (manually approved via API)
  2. Rejected (manually rejected via API)
  3. Timeout (24 hours elapsed)
- Thread-safe approval tracking with mutex

**Code Location**: `main.go:115-155`

### 3. Condition Node
**Logic**: `if value ==`

**Implementation**: `evaluateCondition()` method

Behavior:
- Compares `payload["value"]` with `payload["expected_value"]`
- Returns boolean result
- Drives workflow branching

**True Path**: Executes webhook  
**False Path**: Executes filter

**Code Location**: `main.go:157-171`

### 4. Webhook Action
**Configuration**:
- **Method**: POST
- **URL**: http://localhost:8080
- **Payload**: Event data with type and payload

**Implementation**: `executeWebhook()` method

Features:
- JSON payload construction
- HTTP POST request
- Response logging
- Error handling

**Code Location**: `main.go:173-199`

### 5. Filter Node
**Condition**: `if null == 0`

**Implementation**: `executeFilter()` method

Behavior:
- Checks for null values in payload
- Evaluates "no data" condition
- Logs filter results

**Code Location**: `main.go:201-222`

## Data Structures

### WorkflowEvent
```go
type WorkflowEvent struct {
    Type    string                 // Event identifier
    Payload map[string]interface{} // Event data
}
```

### ApprovalRequest
```go
type ApprovalRequest struct {
    ID              string              // Unique approval ID
    ApproverRole    string              // Required approver role
    TimeoutHours    int                 // Timeout duration
    Message         string              // Approval message
    Event           WorkflowEvent       // Associated event
    CreatedAt       time.Time           // Creation timestamp
    ResponseChannel chan ApprovalResponse // Response channel
}
```

### ApprovalResponse
```go
type ApprovalResponse struct {
    Approved bool   // Approval status
    Reason   string // "approved", "rejected", or "timeout"
}
```

### WorkflowEngine
```go
type WorkflowEngine struct {
    pendingApprovals map[string]*ApprovalRequest // Pending approvals
    mu               sync.RWMutex                 // Concurrency control
}
```

## Execution Flow

### Successful Workflow (Condition Met)
```
1. POST /trigger → Event received
2. EventTrigger() spawns goroutine
3. approvalRequired() creates approval request
4. User calls POST /approve
5. evaluateCondition() returns true
6. executeWebhook() sends POST to localhost:8080
7. Workflow completes
```

### Alternative Path (Condition Not Met)
```
1. POST /trigger → Event received
2. EventTrigger() spawns goroutine
3. approvalRequired() creates approval request
4. User calls POST /approve
5. evaluateCondition() returns false
6. executeFilter() processes data
7. Workflow completes
```

### Timeout Scenario
```
1. POST /trigger → Event received
2. EventTrigger() spawns goroutine
3. approvalRequired() creates approval request
4. 24 hours pass with no response
5. time.After() triggers
6. Approval request cleaned up
7. Workflow terminates with "timeout" reason
```

### Rejection Scenario
```
1. POST /trigger → Event received
2. EventTrigger() spawns goroutine
3. approvalRequired() creates approval request
4. User calls POST /reject
5. Workflow terminates with "rejected" reason
6. No further steps executed
```

## Concurrency Model

### Goroutine Usage
- Each workflow runs in its own goroutine
- Non-blocking event triggers
- Concurrent workflow execution

### Synchronization
- `sync.RWMutex` protects approval map
- Read locks for listing/reading
- Write locks for modifications
- Channel-based approval responses

### Channel Communication
```go
ResponseChannel chan ApprovalResponse
```
- Buffered channel (capacity: 1)
- Prevents blocking on response
- Enables select-based timeout

## API Design

### REST Endpoints

#### POST /trigger
Starts a new workflow execution

**Request**:
```json
{
  "type": "payment.approval",
  "payload": {
    "value": "test",
    "expected_value": "test",
    "amount": "100.00"
  }
}
```

**Response**:
```json
{
  "status": "workflow started",
  "event": "payment.approval"
}
```

#### GET /approvals
Lists all pending approval requests

**Response**:
```json
{
  "pending_approvals": [...],
  "count": 3
}
```

#### POST /approve
Approves a pending request

**Request**:
```json
{
  "request_id": "approval-1707393600000000000"
}
```

**Response**:
```json
{
  "status": "approved",
  "id": "approval-1707393600000000000"
}
```

#### POST /reject
Rejects a pending request

**Request**:
```json
{
  "request_id": "approval-1707393600000000000"
}
```

**Response**:
```json
{
  "status": "rejected",
  "id": "approval-1707393600000000000"
}
```

## Error Handling

### HTTP Errors
- 400 Bad Request: Invalid JSON or missing fields
- 404 Not Found: Approval request not found
- 405 Method Not Allowed: Wrong HTTP method
- 500 Internal Server Error: Server errors

### Workflow Errors
- Webhook failures are logged but don't crash workflow
- Invalid condition data defaults to false
- Timeout automatically cleans up resources

## Scalability Considerations

### Current Limitations
- In-memory approval storage (lost on restart)
- Single server instance
- No distributed locking

### Recommended Improvements
1. **Persistent Storage**: Store approvals in database
2. **Message Queue**: Use queue for workflow events
3. **Distributed State**: Redis for shared approval state
4. **Horizontal Scaling**: Load balancer with sticky sessions
5. **Webhook Retries**: Retry logic for failed webhooks

## Performance

### Benchmarks
Run with `make bench`:

```
BenchmarkEventTrigger         - Measures event trigger throughput
BenchmarkConditionEvaluation  - Measures condition check speed
```

### Resource Usage
- Memory: ~10MB base + ~1KB per pending approval
- CPU: Minimal (event-driven, mostly idle)
- Goroutines: 1 per active workflow + 1 per HTTP request

## Security Considerations

### Current Implementation
- No authentication/authorization
- No HTTPS enforcement
- No rate limiting
- No input validation beyond JSON parsing

### Production Recommendations
1. Add API authentication (JWT, API keys)
2. Implement role-based access control
3. Enable HTTPS/TLS
4. Add rate limiting
5. Validate and sanitize input data
6. Audit logging for approval actions

## Testing

### Unit Tests
- Event trigger tests
- Approval flow tests
- Condition evaluation tests
- HTTP handler tests

Run with `make test`

### Coverage
Generate coverage report:
```bash
make test-coverage
```

Opens `coverage.html` with detailed coverage information.

## Monitoring

### Recommended Metrics
- Active workflows count
- Pending approvals count
- Approval response times
- Workflow completion rate
- Webhook success rate
- Timeout frequency

### Logging
All workflow steps are logged to stdout:
- Event triggers
- Approval requests/responses
- Condition evaluations
- Webhook calls
- Filter executions

## Deployment

### Standalone Binary
```bash
make build
./sapliy-automation
```

### Docker
```bash
make docker-build
make docker-run
```

### Kubernetes (Example)
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: sapliy-automation
spec:
  replicas: 1
  template:
    spec:
      containers:
      - name: sapliy-automation
        image: sapliy-automation:latest
        ports:
        - containerPort: 9090
```

## Configuration

### Environment Variables (Future)
Recommended additions:
- `PORT`: Server port (default: 9090)
- `WEBHOOK_URL`: Webhook endpoint
- `APPROVAL_TIMEOUT`: Timeout in hours
- `LOG_LEVEL`: Logging verbosity

### Config File (Future)
YAML/JSON configuration for:
- Multiple webhook endpoints
- Custom approval workflows
- Role definitions
- Timeout policies

## Future Enhancements

### Priority 1
- [ ] Persistent storage for approvals
- [ ] Webhook retry mechanism
- [ ] Authentication/authorization
- [ ] Configuration file support

### Priority 2
- [ ] Multiple approval steps
- [ ] Parallel workflow branches
- [ ] Custom condition expressions
- [ ] Workflow templates

### Priority 3
- [ ] Web UI for workflow management
- [ ] GraphQL API
- [ ] Workflow versioning
- [ ] Analytics dashboard

## License

MIT License - See LICENSE file for details
