package nodes

import (
	"encoding/json"
	"sort"

	"github.com/hkjang/ssak/pkg/nodesdk"
)

type Catalog struct{ manifests map[string]nodesdk.Manifest }

func NewCatalog() *Catalog {
	c := &Catalog{manifests: map[string]nodesdk.Manifest{}}
	anySchema := json.RawMessage(`{}`)
	entries := []nodesdk.Manifest{
		manifest("trigger.manual", "수동 트리거", "trigger", nil, []nodesdk.Port{port("out", "출력", false, anySchema)}, `{"type":"object","properties":{}}`),
		manifest("trigger.webhook", "웹훅 트리거", "trigger", nil, []nodesdk.Port{port("out", "출력", false, anySchema)}, `{"type":"object","properties":{"method":{"type":"string"}}}`),
		manifest("trigger.schedule", "스케줄 트리거", "trigger", nil, []nodesdk.Port{port("out", "출력", false, anySchema)}, `{"type":"object","required":["intervalSeconds"],"properties":{"intervalSeconds":{"type":"integer","minimum":10}}}`),
		manifest("action.http", "HTTP 요청", "action", []nodesdk.Port{port("in", "입력", false, anySchema)}, []nodesdk.Port{port("out", "성공", false, anySchema), port("error", "오류", false, anySchema)}, `{"type":"object","required":["url"],"properties":{"method":{"type":"string"},"url":{"type":"string"},"headers":{"type":"object"},"body":{"type":"string"},"timeoutSeconds":{"type":"integer"}}}`),
		manifest("transform.map", "필드 매핑", "transform", []nodesdk.Port{port("in", "입력", true, anySchema)}, []nodesdk.Port{port("out", "출력", false, anySchema)}, `{"type":"object","properties":{"value":{}}}`),
		manifest("control.condition", "조건", "control", []nodesdk.Port{port("in", "입력", true, anySchema)}, []nodesdk.Port{port("true", "참", false, anySchema), port("false", "거짓", false, anySchema)}, `{"type":"object","required":["path","operator"],"properties":{"path":{"type":"string"},"operator":{"type":"string"},"value":{}}}`),
		manifest("control.join", "병렬 결합", "control", []nodesdk.Port{port("in", "입력", true, anySchema)}, []nodesdk.Port{port("out", "출력", false, anySchema)}, `{"type":"object","properties":{}}`),
		manifest("control.delay", "대기", "control", []nodesdk.Port{port("in", "입력", true, anySchema)}, []nodesdk.Port{port("out", "출력", false, anySchema)}, `{"type":"object","required":["seconds"],"properties":{"seconds":{"type":"integer","minimum":1}}}`),
		manifest("control.approval", "승인 대기", "control", []nodesdk.Port{port("in", "입력", true, anySchema)}, []nodesdk.Port{port("approved", "승인", false, anySchema), port("rejected", "반려", false, anySchema)}, `{"type":"object","properties":{"title":{"type":"string"},"expiresInHours":{"type":"integer"}}}`),
		manifest("control.callback", "외부 콜백 대기", "control", []nodesdk.Port{port("in", "입력", true, anySchema)}, []nodesdk.Port{port("out", "재개", false, anySchema), port("timeout", "만료", false, anySchema)}, `{"type":"object","properties":{"expiresInHours":{"type":"integer","minimum":1}}}`),
		manifest("ai.chat", "AI 채팅", "ai", []nodesdk.Port{port("in", "입력", false, anySchema)}, []nodesdk.Port{port("out", "출력", false, anySchema), port("error", "오류", false, anySchema)}, `{"type":"object","required":["prompt"],"properties":{"prompt":{"type":"string"},"maxTokens":{"type":"integer","maximum":262144},"temperature":{"type":"number"}}}`),
	}
	for _, m := range entries {
		c.manifests[m.Type+"@"+m.Version] = m
	}
	return c
}

func manifest(nodeType, name, category string, inputs, outputs []nodesdk.Port, schema string) nodesdk.Manifest {
	return nodesdk.Manifest{Type: nodeType, Version: "1.0.0", DisplayName: name, Category: category, Description: name, ConfigSchema: json.RawMessage(schema), InputPorts: inputs, OutputPorts: outputs, ResourceLimits: nodesdk.ResourceLimits{TimeoutSeconds: 300, MaxOutputBytes: 10485760}, RetryPolicy: nodesdk.RetryPolicy{MaxAttempts: 3, InitialBackoffSec: 2, MaxBackoffSec: 60}, RunnerType: "builtin"}
}
func port(id, label string, required bool, schema json.RawMessage) nodesdk.Port {
	return nodesdk.Port{ID: id, Label: label, Required: required, DataSchema: schema}
}
func (c *Catalog) Manifest(t, v string) (nodesdk.Manifest, bool) {
	m, ok := c.manifests[t+"@"+v]
	return m, ok
}
func (c *Catalog) List() []nodesdk.Manifest {
	result := make([]nodesdk.Manifest, 0, len(c.manifests))
	for _, m := range c.manifests {
		result = append(result, m)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Category+result[i].DisplayName < result[j].Category+result[j].DisplayName
	})
	return result
}
