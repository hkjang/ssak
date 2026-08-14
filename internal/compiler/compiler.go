package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/hkjang/ssak/internal/workflow"
	"github.com/hkjang/ssak/pkg/nodesdk"
)

type Catalog interface {
	Manifest(nodeType, version string) (nodesdk.Manifest, bool)
}
type Compiler struct{ catalog Catalog }

func New(c Catalog) *Compiler { return &Compiler{catalog: c} }

func (c *Compiler) Compile(def workflow.Definition) workflow.ValidationResult {
	issues := make([]workflow.ValidationIssue, 0)
	if def.SchemaVersion != "1.0" {
		issues = append(issues, issue("UNSUPPORTED_SCHEMA", "schemaVersion은 1.0이어야 합니다.", "", ""))
	}
	if len(def.Nodes) == 0 {
		issues = append(issues, issue("EMPTY_WORKFLOW", "하나 이상의 노드가 필요합니다.", "", ""))
	}
	nodes := map[string]workflow.Node{}
	manifests := map[string]nodesdk.Manifest{}
	for _, node := range def.Nodes {
		if strings.TrimSpace(node.ID) == "" {
			issues = append(issues, issue("NODE_ID_REQUIRED", "노드 ID가 필요합니다.", node.ID, ""))
			continue
		}
		if _, exists := nodes[node.ID]; exists {
			issues = append(issues, issue("DUPLICATE_NODE", "중복된 노드 ID입니다.", node.ID, ""))
			continue
		}
		nodes[node.ID] = node
		manifest, ok := c.catalog.Manifest(node.Type, node.TypeVersion)
		if !ok {
			issues = append(issues, issue("UNKNOWN_NODE_TYPE", fmt.Sprintf("등록되지 않은 노드 유형 또는 버전입니다: %s@%s", node.Type, node.TypeVersion), node.ID, ""))
			continue
		}
		manifests[node.ID] = manifest
		if len(node.Config) == 0 || !json.Valid(node.Config) {
			issues = append(issues, issue("INVALID_NODE_CONFIG", "노드 설정이 올바른 JSON이 아닙니다.", node.ID, ""))
		} else {
			var config map[string]any
			var schema struct{ Required []string `json:"required"` }
			_ = json.Unmarshal(node.Config, &config)
			_ = json.Unmarshal(manifest.ConfigSchema, &schema)
			for _, field := range schema.Required { if _,ok:=config[field];!ok { issues=append(issues,issue("CONFIG_FIELD_REQUIRED",fmt.Sprintf("필수 설정이 없습니다: %s",field),node.ID,"")) } }
		}
	}
	incoming := map[string][]string{}
	outgoing := map[string][]string{}
	indegree := map[string]int{}
	for id := range nodes {
		indegree[id] = 0
		incoming[id] = []string{}
		outgoing[id] = []string{}
	}
	edgeIDs := map[string]bool{}
	for _, edge := range def.Edges {
		if edge.ID == "" || edgeIDs[edge.ID] {
			issues = append(issues, issue("DUPLICATE_EDGE", "엣지 ID가 없거나 중복되었습니다.", "", edge.ID))
			continue
		}
		edgeIDs[edge.ID] = true
		if _, ok := nodes[edge.SourceNode]; !ok {
			issues = append(issues, issue("SOURCE_NOT_FOUND", "출발 노드를 찾을 수 없습니다.", "", edge.ID))
			continue
		}
		if _, ok := nodes[edge.TargetNode]; !ok {
			issues = append(issues, issue("TARGET_NOT_FOUND", "도착 노드를 찾을 수 없습니다.", "", edge.ID))
			continue
		}
		if edge.SourceNode == edge.TargetNode {
			issues = append(issues, issue("SELF_CYCLE", "자기 자신으로 연결할 수 없습니다.", edge.SourceNode, edge.ID))
			continue
		}
		if m, ok := manifests[edge.SourceNode]; ok && !hasPort(m.OutputPorts, edge.SourcePort) {
			issues = append(issues, issue("INVALID_SOURCE_PORT", "출력 포트가 존재하지 않습니다.", edge.SourceNode, edge.ID))
			continue
		}
		if m, ok := manifests[edge.TargetNode]; ok && !hasPort(m.InputPorts, edge.TargetPort) {
			issues = append(issues, issue("INVALID_TARGET_PORT", "입력 포트가 존재하지 않습니다.", edge.TargetNode, edge.ID))
			continue
		}
		outgoing[edge.SourceNode] = append(outgoing[edge.SourceNode], edge.ID)
		incoming[edge.TargetNode] = append(incoming[edge.TargetNode], edge.ID)
		indegree[edge.TargetNode]++
	}
	for nodeID,manifest:=range manifests {
		for _,port:=range manifest.InputPorts { if !port.Required{continue};found:=false;for _,edge:=range def.Edges{if edge.TargetNode==nodeID&&edge.TargetPort==port.ID{found=true;break}};if !found{issues=append(issues,issue("REQUIRED_INPUT_MISSING",fmt.Sprintf("필수 입력 포트가 연결되지 않았습니다: %s",port.ID),nodeID,""))} }
	}
	starts := []string{}
	queue := []string{}
	for id, degree := range indegree {
		if degree == 0 {
			if manifest,ok:=manifests[id];ok&&manifest.Category!="trigger"{issues=append(issues,issue("START_NOT_TRIGGER","시작 노드는 트리거 유형이어야 합니다.",id,""))}
			starts = append(starts, id)
			queue = append(queue, id)
		}
	}
	sort.Strings(starts)
	sort.Strings(queue)
	order := make([]string, 0, len(nodes))
	edgeByID := map[string]workflow.Edge{}
	for _, e := range def.Edges {
		edgeByID[e.ID] = e
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		order = append(order, id)
		for _, edgeID := range outgoing[id] {
			target := edgeByID[edgeID].TargetNode
			indegree[target]--
			if indegree[target] == 0 {
				queue = append(queue, target)
				sort.Strings(queue)
			}
		}
	}
	if len(order) != len(nodes) {
		issues = append(issues, issue("CYCLE_DETECTED", "일반 엣지 순환은 허용되지 않습니다. 반복 노드를 사용하세요.", "", ""))
	}
	if len(starts) > 1 {
		issues = append(issues, workflow.ValidationIssue{Code: "MULTIPLE_STARTS", Message: "시작 노드가 여러 개이며 병렬로 실행됩니다.", Level: "warning"})
	}
	valid := true
	for _, i := range issues {
		if i.Level == "error" {
			valid = false
		}
	}
	var plan *workflow.Plan
	if valid {
		plan = &workflow.Plan{SchemaVersion: "1.0", StartNodes: starts, Topological: order, Incoming: incoming, Outgoing: outgoing}
	}
	return workflow.ValidationResult{Valid: valid, Issues: issues, Plan: plan}
}

func Hash(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
func hasPort(ports []nodesdk.Port, id string) bool {
	for _, p := range ports {
		if p.ID == id {
			return true
		}
	}
	return false
}
func issue(code, message, nodeID, edgeID string) workflow.ValidationIssue {
	return workflow.ValidationIssue{Code: code, Message: message, NodeID: nodeID, EdgeID: edgeID, Level: "error"}
}
