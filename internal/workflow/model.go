package workflow

import "encoding/json"

type Definition struct {
	SchemaVersion string   `json:"schemaVersion"`
	WorkflowID    string   `json:"workflowId,omitempty"`
	Name          string   `json:"name,omitempty"`
	Settings      Settings `json:"settings"`
	Nodes         []Node   `json:"nodes"`
	Edges         []Edge   `json:"edges"`
}

type Settings struct {
	TimeoutSeconds int    `json:"timeoutSeconds,omitempty"`
	Concurrency    int    `json:"concurrency,omitempty"`
	ErrorPolicy    string `json:"errorPolicy,omitempty"`
	RetentionDays  int    `json:"retentionDays,omitempty"`
}

type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Node struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	TypeVersion string          `json:"typeVersion"`
	Name        string          `json:"name"`
	Config      json.RawMessage `json:"config"`
	Position    Position        `json:"position"`
}

type Edge struct {
	ID         string          `json:"id"`
	SourceNode string          `json:"sourceNode"`
	SourcePort string          `json:"sourcePort"`
	TargetNode string          `json:"targetNode"`
	TargetPort string          `json:"targetPort"`
	Mapping    json.RawMessage `json:"mapping,omitempty"`
}

type Plan struct {
	SchemaVersion string              `json:"schemaVersion"`
	StartNodes    []string            `json:"startNodes"`
	Topological   []string            `json:"topologicalOrder"`
	Incoming      map[string][]string `json:"incoming"`
	Outgoing      map[string][]string `json:"outgoing"`
}

type ValidationIssue struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	NodeID  string `json:"nodeId,omitempty"`
	EdgeID  string `json:"edgeId,omitempty"`
	Level   string `json:"level"`
}

type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Issues []ValidationIssue `json:"issues"`
	Plan   *Plan             `json:"plan,omitempty"`
}
