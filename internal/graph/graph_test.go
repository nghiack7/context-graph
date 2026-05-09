package graph

import (
	"reflect"
	"testing"

	"github.com/personal/context-graph/pkg/schema"
)

func nodes(ids ...string) []*schema.Node {
	out := make([]*schema.Node, 0, len(ids))
	for _, id := range ids {
		out = append(out, &schema.Node{ID: id, Name: id, Kind: schema.NodeFunction})
	}
	return out
}

func TestAddEdgeDeduplicates(t *testing.T) {
	g := New()
	g.AddNode(&schema.Node{ID: "a"})
	g.AddNode(&schema.Node{ID: "b"})

	e := &schema.Edge{From: "a", To: "b", Kind: schema.EdgeImports}
	g.AddEdge(e)
	g.AddEdge(e)
	g.AddEdge(&schema.Edge{From: "a", To: "b", Kind: schema.EdgeImports})

	if got := len(g.Edges()); got != 1 {
		t.Fatalf("expected 1 edge after dedup, got %d", got)
	}
	if got := len(g.OutboundEdges("a")); got != 1 {
		t.Fatalf("expected 1 outbound edge, got %d", got)
	}
	if got := len(g.InboundEdges("b")); got != 1 {
		t.Fatalf("expected 1 inbound edge, got %d", got)
	}

	// Different kind on same pair is NOT a duplicate.
	g.AddEdge(&schema.Edge{From: "a", To: "b", Kind: schema.EdgeCalls})
	if got := len(g.Edges()); got != 2 {
		t.Fatalf("different edge kinds should both be kept: got %d", got)
	}
}

func TestShortestPath(t *testing.T) {
	g := New()
	for _, n := range nodes("a", "b", "c", "d", "e") {
		g.AddNode(n)
	}
	// a → b → c → d, and a → e → d (both length 2 to d via e and length 3 via b/c).
	for _, e := range []*schema.Edge{
		{From: "a", To: "b", Kind: schema.EdgeCalls},
		{From: "b", To: "c", Kind: schema.EdgeCalls},
		{From: "c", To: "d", Kind: schema.EdgeCalls},
		{From: "a", To: "e", Kind: schema.EdgeCalls},
		{From: "e", To: "d", Kind: schema.EdgeCalls},
	} {
		g.AddEdge(e)
	}

	got := g.ShortestPath("a", "d")
	want := []string{"a", "e", "d"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ShortestPath(a, d) = %v, want %v", got, want)
	}

	if got := g.ShortestPath("a", "a"); !reflect.DeepEqual(got, []string{"a"}) {
		t.Fatalf("self path should be [a], got %v", got)
	}

	if got := g.ShortestPath("d", "a"); got != nil {
		t.Fatalf("no reverse path expected, got %v", got)
	}

	if got := g.ShortestPath("a", "missing"); got != nil {
		t.Fatalf("missing target should return nil, got %v", got)
	}
}

func TestDeadNodes(t *testing.T) {
	g := New()
	g.AddNode(&schema.Node{ID: "live", Kind: schema.NodeFunction})
	g.AddNode(&schema.Node{ID: "dead", Kind: schema.NodeFunction})
	g.AddNode(&schema.Node{ID: "f", Kind: schema.NodeFile})       // skipped
	g.AddNode(&schema.Node{ID: "p", Kind: schema.NodePackage})    // skipped
	g.AddNode(&schema.Node{ID: "deadtype", Kind: schema.NodeType})
	g.AddEdge(&schema.Edge{From: "f", To: "live", Kind: schema.EdgeExports})

	got := g.DeadNodes()
	if len(got) != 2 {
		t.Fatalf("expected 2 dead nodes, got %d (%v)", len(got), got)
	}
	ids := map[string]bool{}
	for _, n := range got {
		ids[n.ID] = true
	}
	if !ids["dead"] || !ids["deadtype"] {
		t.Fatalf("expected dead and deadtype to be dead, got %v", ids)
	}
}

func TestNodesAreSorted(t *testing.T) {
	g := New()
	for _, id := range []string{"z", "a", "m"} {
		g.AddNode(&schema.Node{ID: id, Kind: schema.NodeFunction})
	}
	got := g.Nodes()
	if len(got) != 3 || got[0].ID != "a" || got[1].ID != "m" || got[2].ID != "z" {
		t.Fatalf("Nodes() should be sorted by ID, got %v", got)
	}
}

func TestToSchemaLanguagesAreSorted(t *testing.T) {
	g := New()
	g.AddNode(&schema.Node{ID: "a", Kind: schema.NodeFile, Language: "rust"})
	g.AddNode(&schema.Node{ID: "b", Kind: schema.NodeFile, Language: "go"})
	g.AddNode(&schema.Node{ID: "c", Kind: schema.NodeFile, Language: "python"})

	sg := g.ToSchema("/")
	want := []string{"go", "python", "rust"}
	if !reflect.DeepEqual(sg.Language, want) {
		t.Fatalf("Languages should be sorted: got %v want %v", sg.Language, want)
	}
}
