package nodesdk

import (
	"context"
	"encoding/json"
	"time"
)

type Node interface {
	Manifest() Manifest
	Validate(ctx context.Context, config json.RawMessage) error
	Execute(ctx context.Context, req ExecuteRequest) (ExecuteResult, error)
}

type Manifest struct {
	Type            string          `json:"type"`
	Version         string          `json:"version"`
	DisplayName     string          `json:"displayName"`
	Description     string          `json:"description"`
	Category        string          `json:"category"`
	ConfigSchema    json.RawMessage `json:"configSchema"`
	InputPorts      []Port          `json:"inputPorts"`
	OutputPorts     []Port          `json:"outputPorts"`
	CredentialTypes []string        `json:"credentialTypes"`
	Capabilities    []string        `json:"capabilities"`
	ResourceLimits  ResourceLimits  `json:"resourceLimits"`
	RetryPolicy     RetryPolicy     `json:"retryPolicy"`
	RunnerType      string          `json:"runnerType"`
}

type Port struct {
	ID         string          `json:"id"`
	Label      string          `json:"label"`
	Required   bool            `json:"required"`
	DataSchema json.RawMessage `json:"dataSchema"`
}

type ExecuteRequest struct {
	TenantID    string
	WorkflowID  string
	ExecutionID string
	NodeRunID   string
	Attempt     int
	Config      json.RawMessage
	Inputs      map[string]Payload
	Variables   map[string]any
	Credentials CredentialProvider
}

type ExecuteResult struct {
	Outputs map[string]Payload
	Wait    *WaitRequest
	Metrics map[string]float64
}

type WaitRequest struct {
	ResumeAt   *time.Time
	ResumeType string
	TokenHash  string
}

type Payload struct {
	Inline      json.RawMessage `json:"inline,omitempty"`
	ObjectRef   string          `json:"objectRef,omitempty"`
	ContentType string          `json:"contentType,omitempty"`
	Size        int64           `json:"size"`
	Checksum    string          `json:"checksum,omitempty"`
}

type CredentialProvider interface {
	Get(ctx context.Context, credentialID string) ([]byte, error)
}

type ResourceLimits struct {
	TimeoutSeconds int   `json:"timeoutSeconds"`
	MaxMemoryBytes int64 `json:"maxMemoryBytes"`
	MaxOutputBytes int64 `json:"maxOutputBytes"`
}

type RetryPolicy struct {
	MaxAttempts       int `json:"maxAttempts"`
	InitialBackoffSec int `json:"initialBackoffSec"`
	MaxBackoffSec     int `json:"maxBackoffSec"`
}

type NodeError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
}

func (e *NodeError) Error() string { return e.Message }

const (
	ValidationError     = "VALIDATION_ERROR"
	AuthenticationError = "AUTHENTICATION_ERROR"
	AuthorizationError  = "AUTHORIZATION_ERROR"
	RateLimitError      = "RATE_LIMIT_ERROR"
	NetworkError        = "NETWORK_ERROR"
	RemoteServerError   = "REMOTE_SERVER_ERROR"
	BusinessError       = "BUSINESS_ERROR"
	TimeoutError        = "TIMEOUT_ERROR"
	ResourceError       = "RESOURCE_ERROR"
	CanceledError       = "CANCELED_ERROR"
)
