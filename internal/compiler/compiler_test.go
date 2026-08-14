package compiler

import (
	"encoding/json"
	"testing"

	"github.com/hkjang/ssak/internal/nodes"
	"github.com/hkjang/ssak/internal/workflow"
)

func TestCompileValidGraph(t *testing.T) {
	c := New(nodes.NewCatalog())
	def := workflow.Definition{SchemaVersion: "1.0", Nodes: []workflow.Node{{ID: "a", Type: "trigger.manual", TypeVersion: "1.0.0", Config: json.RawMessage(`{}`)}, {ID: "b", Type: "transform.map", TypeVersion: "1.0.0", Config: json.RawMessage(`{}`)}}, Edges: []workflow.Edge{{ID: "e", SourceNode: "a", SourcePort: "out", TargetNode: "b", TargetPort: "in"}}}
	result := c.Compile(def)
	if !result.Valid {
		t.Fatalf("expected valid graph: %+v", result.Issues)
	}
	if len(result.Plan.Topological) != 2 || result.Plan.Topological[0] != "a" {
		t.Fatalf("unexpected plan: %+v", result.Plan)
	}
}

func TestCompileRejectsCycle(t *testing.T) {
	c := New(nodes.NewCatalog())
	def := workflow.Definition{SchemaVersion: "1.0", Nodes: []workflow.Node{{ID: "a", Type: "transform.map", TypeVersion: "1.0.0", Config: json.RawMessage(`{}`)}, {ID: "b", Type: "transform.map", TypeVersion: "1.0.0", Config: json.RawMessage(`{}`)}}, Edges: []workflow.Edge{{ID: "e1", SourceNode: "a", SourcePort: "out", TargetNode: "b", TargetPort: "in"}, {ID: "e2", SourceNode: "b", SourcePort: "out", TargetNode: "a", TargetPort: "in"}}}
	if result := c.Compile(def); result.Valid {
		t.Fatal("cycle should be rejected")
	}
}
