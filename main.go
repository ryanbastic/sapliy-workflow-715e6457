package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

// WorkflowEvent represents the event that triggers the workflow
type WorkflowEvent struct {
	Type    string                 `json:"type"`
	Payload map[string]interface{} `json:"payload"`
}

// ApprovalRequest represents a pending approval
type ApprovalRequest struct {
	ID              string
	ApproverRole    string
	TimeoutHours    int
	Message         string
	Event           WorkflowEvent
	CreatedAt       time.Time
	ResponseChannel chan ApprovalResponse
}

// ApprovalResponse represents the outcome of an approval request
type ApprovalResponse struct {
	Approved bool
	Reason   string // "approved", "rejected", or "timeout"
}

// WorkflowEngine manages the workflow execution
type WorkflowEngine struct {
	pendingApprovals map[string]*ApprovalRequest
	mu               sync.RWMutex
}

// NewWorkflowEngine creates a new workflow engine
func NewWorkflowEngine() *WorkflowEngine {
	return &WorkflowEngine{
		pendingApprovals: make(map[string]*ApprovalRequest),
	}
}

// EventTrigger represents the manual event trigger
func (we *WorkflowEngine) EventTrigger(event WorkflowEvent) {
	log.Printf("Event triggered: %s", event.Type)
	
	// Start the workflow
	go we.executeWorkflow(event)
}

// executeWorkflow runs the entire workflow pipeline
func (we *WorkflowEngine) executeWorkflow(event WorkflowEvent) {
	ctx := context.Background()
	
	// Step 1: Approval Required
	log.Println("Step 1: Requesting approval...")
	approved, reason := we.approvalRequired(ctx, event, "Admin", 24, 
		fmt.Sprintf("Please approve payment of {{amount}} for {{customer}}..."))
	
	if !approved {
		log.Printf("Workflow terminated: %s", reason)
		return
	}
	
	log.Println("Approval received, continuing workflow...")
	
	// Step 2: Condition Check
	log.Println("Step 2: Evaluating condition...")
	conditionMet := we.evaluateCondition(event.Payload)
	
	if !conditionMet {
		log.Println("Condition not met, taking false path...")
		// False path leads to Filter
		we.executeFilter(event.Payload)
	} else {
		log.Println("Condition met, taking true path...")
		// True path leads to Webhook
		we.executeWebhook(event)
	}
}

// approvalRequired implements the approval step with timeout
func (we *WorkflowEngine) approvalRequired(ctx context.Context, event WorkflowEvent, 
	approverRole string, timeoutHours int, message string) (bool, string) {
	
	request := &ApprovalRequest{
		ID:              fmt.Sprintf("approval-%d", time.Now().UnixNano()),
		ApproverRole:    approverRole,
		TimeoutHours:    timeoutHours,
		Message:         message,
		Event:           event,
		CreatedAt:       time.Now(),
		ResponseChannel: make(chan ApprovalResponse, 1),
	}
	
	we.mu.Lock()
	we.pendingApprovals[request.ID] = request
	we.mu.Unlock()
	
	// Set up timeout
	timeout := time.Duration(timeoutHours) * time.Hour
	
	log.Printf("Waiting for approval (timeout: %v)...", timeout)
	
	select {
	case response := <-request.ResponseChannel:
		we.mu.Lock()
		delete(we.pendingApprovals, request.ID)
		we.mu.Unlock()
		return response.Approved, response.Reason
		
	case <-time.After(timeout):
		we.mu.Lock()
		delete(we.pendingApprovals, request.ID)
		we.mu.Unlock()
		return false, "timeout"
	}
}

// evaluateCondition checks if value == (some value)
func (we *WorkflowEngine) evaluateCondition(payload map[string]interface{}) bool {
	// In the diagram, it shows: if value ==
	// For demonstration, let's check if "value" field exists and equals something
	if val, ok := payload["value"]; ok {
		// Check if value equals expected value
		if expectedVal, ok := payload["expected_value"]; ok {
			result := val == expectedVal
			log.Printf("Condition evaluation: value=%v, expected=%v, result=%v", val, expectedVal, result)
			return result
		}
	}
	log.Println("Condition evaluation: no 'value' or 'expected_value' in payload, defaulting to false")
	return false
}

// executeWebhook sends a POST request to the webhook URL
func (we *WorkflowEngine) executeWebhook(event WorkflowEvent) {
	webhookURL := "http://localhost:8080"
	
	// Prepare webhook payload
	webhookPayload := map[string]interface{}{
		"event": event.Type,
		"data":  event.Payload,
	}
	
	jsonData, err := json.Marshal(webhookPayload)
	if err != nil {
		log.Printf("Error marshaling webhook payload: %v", err)
		return
	}
	
	log.Printf("Sending webhook to %s with payload: %s", webhookURL, string(jsonData))
	
	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Webhook error: %v", err)
		return
	}
	defer resp.Body.Close()
	
	body, _ := io.ReadAll(resp.Body)
	log.Printf("Webhook response status: %s, body: %s", resp.Status, string(body))
}

// executeFilter applies a filter condition
func (we *WorkflowEngine) executeFilter(payload map[string]interface{}) {
	// Filter condition: if null == 0
	log.Println("Executing filter: if null == 0")
	
	// Check if any null values in the payload
	hasNull := false
	for key, val := range payload {
		if val == nil {
			log.Printf("Filter found null value for key: %s", key)
			hasNull = true
		}
	}
	
	// The condition "null == 0" would typically be false in most languages
	// but we can interpret this as checking if we have no data
	filterPassed := !hasNull || len(payload) == 0
	
	if filterPassed {
		log.Println("Filter passed: No data passed")
	} else {
		log.Println("Filter blocked: Data exists")
	}
}

// ApproveRequest approves a pending approval request
func (we *WorkflowEngine) ApproveRequest(requestID string) error {
	we.mu.RLock()
	request, exists := we.pendingApprovals[requestID]
	we.mu.RUnlock()
	
	if !exists {
		return fmt.Errorf("approval request not found: %s", requestID)
	}
	
	select {
	case request.ResponseChannel <- ApprovalResponse{Approved: true, Reason: "approved"}:
		log.Printf("Approval request %s approved", requestID)
		return nil
	default:
		return fmt.Errorf("approval request channel closed")
	}
}

// RejectRequest rejects a pending approval request
func (we *WorkflowEngine) RejectRequest(requestID string) error {
	we.mu.RLock()
	request, exists := we.pendingApprovals[requestID]
	we.mu.RUnlock()
	
	if !exists {
		return fmt.Errorf("approval request not found: %s", requestID)
	}
	
	select {
	case request.ResponseChannel <- ApprovalResponse{Approved: false, Reason: "rejected"}:
		log.Printf("Approval request %s rejected", requestID)
		return nil
	default:
		return fmt.Errorf("approval request channel closed")
	}
}

// GetPendingApprovals returns all pending approval requests
func (we *WorkflowEngine) GetPendingApprovals() []*ApprovalRequest {
	we.mu.RLock()
	defer we.mu.RUnlock()
	
	approvals := make([]*ApprovalRequest, 0, len(we.pendingApprovals))
	for _, approval := range we.pendingApprovals {
		approvals = append(approvals, approval)
	}
	return approvals
}

// HTTP handlers for managing the workflow
type WorkflowServer struct {
	engine *WorkflowEngine
}

func NewWorkflowServer() *WorkflowServer {
	return &WorkflowServer{
		engine: NewWorkflowEngine(),
	}
}

func (ws *WorkflowServer) handleTrigger(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var event WorkflowEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}
	
	ws.engine.EventTrigger(event)
	
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "workflow started",
		"event":  event.Type,
	})
}

func (ws *WorkflowServer) handleListApprovals(w http.ResponseWriter, r *http.Request) {
	approvals := ws.engine.GetPendingApprovals()
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pending_approvals": approvals,
		"count":            len(approvals),
	})
}

func (ws *WorkflowServer) handleApprove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var req struct {
		RequestID string `json:"request_id"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}
	
	if err := ws.engine.ApproveRequest(req.RequestID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	json.NewEncoder(w).Encode(map[string]string{
		"status": "approved",
		"id":     req.RequestID,
	})
}

func (ws *WorkflowServer) handleReject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var req struct {
		RequestID string `json:"request_id"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}
	
	if err := ws.engine.RejectRequest(req.RequestID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	json.NewEncoder(w).Encode(map[string]string{
		"status": "rejected",
		"id":     req.RequestID,
	})
}

func main() {
	server := NewWorkflowServer()
	
	http.HandleFunc("/trigger", server.handleTrigger)
	http.HandleFunc("/approvals", server.handleListApprovals)
	http.HandleFunc("/approve", server.handleApprove)
	http.HandleFunc("/reject", server.handleReject)
	
	port := ":9090"
	log.Printf("Starting Sapliy Automation Workflow Server on %s", port)
	log.Printf("Endpoints:")
	log.Printf("  POST /trigger     - Trigger a workflow")
	log.Printf("  GET  /approvals   - List pending approvals")
	log.Printf("  POST /approve     - Approve a request")
	log.Printf("  POST /reject      - Reject a request")
	
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
