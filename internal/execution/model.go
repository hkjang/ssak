package execution

import (
	"encoding/json"
	"time"
)

type Execution struct {
	ID                string          `json:"id"`
	ProjectID         string          `json:"projectId"`
	WorkflowID        string          `json:"workflowId"`
	WorkflowName      string          `json:"workflowName"`
	WorkflowVersion   int             `json:"workflowVersion"`
	ParentExecutionID *string         `json:"parentExecutionId,omitempty"`
	Status            string          `json:"status"`
	TriggerType       string          `json:"triggerType"`
	Input             json.RawMessage `json:"input"`
	Output            json.RawMessage `json:"output,omitempty"`
	Error             json.RawMessage `json:"error,omitempty"`
	StartedAt         *time.Time      `json:"startedAt,omitempty"`
	FinishedAt        *time.Time      `json:"finishedAt,omitempty"`
	CreatedAt         time.Time       `json:"createdAt"`
}
type NodeRun struct {
	ID          string          `json:"id"`
	ExecutionID string          `json:"executionId"`
	NodeID      string          `json:"nodeId"`
	NodeType    string          `json:"nodeType"`
	Status      string          `json:"status"`
	Attempt     int             `json:"attempt"`
	Input       json.RawMessage `json:"input,omitempty"`
	Output      json.RawMessage `json:"output,omitempty"`
	Error       json.RawMessage `json:"error,omitempty"`
	LeaseOwner  *string         `json:"leaseOwner,omitempty"`
	StartedAt   *time.Time      `json:"startedAt,omitempty"`
	FinishedAt  *time.Time      `json:"finishedAt,omitempty"`
	CreatedAt   time.Time       `json:"createdAt"`
}
type Event struct {
	ID             int64           `json:"id"`
	ExecutionID    string          `json:"executionId"`
	EventType      string          `json:"eventType"`
	TargetType     string          `json:"targetType"`
	TargetID       string          `json:"targetId"`
	PreviousStatus *string         `json:"previousStatus,omitempty"`
	NextStatus     *string         `json:"nextStatus,omitempty"`
	Payload        json.RawMessage `json:"payload"`
	CreatedAt      time.Time       `json:"createdAt"`
}
type Attempt struct {
	ID           string     `json:"id"`
	NodeRunID    string     `json:"nodeRunId"`
	Attempt      int        `json:"attempt"`
	WorkerID     string     `json:"workerId"`
	Status       string     `json:"status"`
	ErrorCode    *string    `json:"errorCode,omitempty"`
	ErrorMessage *string    `json:"errorMessage,omitempty"`
	StartedAt    time.Time  `json:"startedAt"`
	FinishedAt   *time.Time `json:"finishedAt,omitempty"`
}
