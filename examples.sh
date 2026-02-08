#!/bin/bash
# Example usage scripts for Sapliy Automation

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${BLUE}=== Sapliy Automation - Example Usage ===${NC}\n"

# Example 1: Trigger a workflow with condition met (true path)
echo -e "${GREEN}Example 1: Trigger workflow with condition met${NC}"
echo "This will take the TRUE path and send a webhook"
curl -X POST http://localhost:9090/trigger \
  -H "Content-Type: application/json" \
  -d '{
    "type": "payment.approval",
    "payload": {
      "value": "approved",
      "expected_value": "approved",
      "amount": "1000.00",
      "customer": "Acme Corp"
    }
  }'
echo -e "\n"

sleep 2

# Example 2: Trigger a workflow with condition not met (false path)
echo -e "${GREEN}Example 2: Trigger workflow with condition not met${NC}"
echo "This will take the FALSE path and go through the filter"
curl -X POST http://localhost:9090/trigger \
  -H "Content-Type: application/json" \
  -d '{
    "type": "refund.request",
    "payload": {
      "value": "pending",
      "expected_value": "approved",
      "amount": "250.00"
    }
  }'
echo -e "\n"

sleep 2

# Example 3: List pending approvals
echo -e "${GREEN}Example 3: List all pending approvals${NC}"
APPROVALS=$(curl -s http://localhost:9090/approvals)
echo "$APPROVALS" | jq '.'
echo -e "\n"

# Example 4: Approve the first pending request
echo -e "${GREEN}Example 4: Approve the first pending request${NC}"
REQUEST_ID=$(echo "$APPROVALS" | jq -r '.pending_approvals[0].ID')

if [ "$REQUEST_ID" != "null" ] && [ -n "$REQUEST_ID" ]; then
    echo "Approving request: $REQUEST_ID"
    curl -X POST http://localhost:9090/approve \
      -H "Content-Type: application/json" \
      -d "{\"request_id\":\"$REQUEST_ID\"}"
    echo -e "\n"
else
    echo -e "${YELLOW}No pending approvals to approve${NC}\n"
fi

sleep 2

# Example 5: Reject a request
echo -e "${GREEN}Example 5: Trigger and immediately reject${NC}"
curl -X POST http://localhost:9090/trigger \
  -H "Content-Type: application/json" \
  -d '{
    "type": "suspicious.transaction",
    "payload": {
      "value": "flagged",
      "expected_value": "clean"
    }
  }'
echo -e "\n"

sleep 1

APPROVALS=$(curl -s http://localhost:9090/approvals)
REQUEST_ID=$(echo "$APPROVALS" | jq -r '.pending_approvals[-1].ID')

if [ "$REQUEST_ID" != "null" ] && [ -n "$REQUEST_ID" ]; then
    echo "Rejecting request: $REQUEST_ID"
    curl -X POST http://localhost:9090/reject \
      -H "Content-Type: application/json" \
      -d "{\"request_id\":\"$REQUEST_ID\"}"
    echo -e "\n"
fi

echo -e "${BLUE}=== Examples Complete ===${NC}"
echo -e "Check the server logs to see the workflow execution details!"
