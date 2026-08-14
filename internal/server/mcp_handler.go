package server

import (
	"encoding/json"
	"net/http"

	"github.com/hkjang/ssak/internal/auth"
	"github.com/hkjang/ssak/internal/httpx"
	"github.com/hkjang/ssak/internal/version"
)

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}
type mcpResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *mcpError `json:"error,omitempty"`
}
type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (s *Server) mcp(w http.ResponseWriter, r *http.Request) {
	var req mcpRequest
	if !httpx.Decode(w, r, &req, 4<<20) {
		return
	}
	response := mcpResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		response.Result = map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{"tools": map[string]any{"listChanged": false}}, "serverInfo": map[string]string{"name": "ssak", "version": version.Value}}
	case "notifications/initialized":
		w.WriteHeader(202)
		return
	case "ping":
		response.Result = map[string]any{}
	case "tools/list":
		response.Result = map[string]any{"tools": []map[string]any{{"name": "list_workflows", "description": "접근 가능한 ssak 워크플로 목록을 조회합니다.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}}}, {"name": "run_workflow", "description": "게시되어 활성화된 워크플로를 수동 실행합니다.", "inputSchema": map[string]any{"type": "object", "required": []string{"workflowId"}, "properties": map[string]any{"workflowId": map[string]string{"type": "string"}, "input": map[string]string{"type": "object"}}}}, {"name": "get_execution", "description": "실행 상태와 노드 실행 내역을 조회합니다.", "inputSchema": map[string]any{"type": "object", "required": []string{"executionId"}, "properties": map[string]any{"executionId": map[string]string{"type": "string"}}}}}}
	case "tools/call":
		result, err := s.mcpToolCall(r, &req)
		if err != nil {
			response.Error = &mcpError{Code: -32000, Message: err.Error()}
		} else {
			response.Result = result
		}
	default:
		response.Error = &mcpError{Code: -32601, Message: "method not found"}
	}
	httpx.JSON(w, 200, response)
}
func (s *Server) mcpToolCall(r *http.Request, req *mcpRequest) (any, error) {
	u, _ := auth.UserFrom(r.Context())
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return nil, err
	}
	content := func(value any) any {
		data, _ := json.Marshal(value)
		return map[string]any{"content": []map[string]string{{"type": "text", "text": string(data)}}, "structuredContent": value}
	}
	switch params.Name {
	case "list_workflows":
		if !auth.HasPermission(r.Context(), "workflow:read") {
			return nil, &toolForbidden{}
		}
		items, err := s.workflow.List(r.Context(), u.TenantID)
		if err != nil {
			return nil, err
		}
		return content(map[string]any{"items": items}), nil
	case "run_workflow":
		if !auth.HasPermission(r.Context(), "execution:run") {
			return nil, &toolForbidden{}
		}
		var args struct {
			WorkflowID string          `json:"workflowId"`
			Input      json.RawMessage `json:"input"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return nil, err
		}
		item, err := s.executions.Create(r.Context(), u.TenantID, u.ID, args.WorkflowID, "mcp", "", args.Input)
		if err != nil {
			return nil, err
		}
		return content(item), nil
	case "get_execution":
		if !auth.HasPermission(r.Context(), "execution:read") {
			return nil, &toolForbidden{}
		}
		var args struct {
			ExecutionID string `json:"executionId"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return nil, err
		}
		item, err := s.executions.Get(r.Context(), u.TenantID, args.ExecutionID)
		if err != nil {
			return nil, err
		}
		runs, err := s.executions.NodeRuns(r.Context(), u.TenantID, args.ExecutionID)
		if err != nil {
			return nil, err
		}
		return content(map[string]any{"execution": item, "nodeRuns": runs}), nil
	default:
		return nil, &toolNotFound{name: params.Name}
	}
}

type toolNotFound struct{ name string }

func (e *toolNotFound) Error() string { return "MCP tool not found: " + e.name }

type toolForbidden struct{}

func (e *toolForbidden) Error() string { return "MCP tool permission denied" }
