// Package graph implements the core graph data structure and algorithms.
package graph

import (
	"sort"

	"github.com/personal/context-graph/pkg/schema"
)

// edgeKey deduplicates parallel edges of the same kind between two nodes.
type edgeKey struct {
	from string
	to   string
	kind schema.EdgeKind
}

// Graph is the in-memory representation of the code knowledge graph.
type Graph struct {
	nodes    map[string]*schema.Node
	edges    []*schema.Edge
	edgeSet  map[edgeKey]struct{}
	inbound  map[string][]*schema.Edge // nodeID → edges pointing to it
	outbound map[string][]*schema.Edge // nodeID → edges going out from it
}

// New creates an empty graph.
func New() *Graph {
	return &Graph{
		nodes:    make(map[string]*schema.Node),
		edgeSet:  make(map[edgeKey]struct{}),
		inbound:  make(map[string][]*schema.Edge),
		outbound: make(map[string][]*schema.Edge),
	}
}

// AddNode adds a node to the graph. Overwrites if ID already exists.
func (g *Graph) AddNode(n *schema.Node) {
	g.nodes[n.ID] = n
}

// AddEdge adds a directed edge. Duplicate (from, to, kind) triples are dropped
// silently, so callers can re-add edges idempotently when scanning files.
func (g *Graph) AddEdge(e *schema.Edge) {
	k := edgeKey{from: e.From, to: e.To, kind: e.Kind}
	if _, exists := g.edgeSet[k]; exists {
		return
	}
	g.edgeSet[k] = struct{}{}
	g.edges = append(g.edges, e)
	g.outbound[e.From] = append(g.outbound[e.From], e)
	g.inbound[e.To] = append(g.inbound[e.To], e)
}

// Node returns a node by ID or nil.
func (g *Graph) Node(id string) *schema.Node {
	return g.nodes[id]
}

// Nodes returns all nodes, sorted by ID for stable iteration order.
func (g *Graph) Nodes() []*schema.Node {
	out := make([]*schema.Node, 0, len(g.nodes))
	for _, n := range g.nodes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Edges returns all edges.
func (g *Graph) Edges() []*schema.Edge {
	return g.edges
}

// InboundEdges returns all edges pointing to nodeID.
func (g *Graph) InboundEdges(nodeID string) []*schema.Edge {
	return g.inbound[nodeID]
}

// OutboundEdges returns all edges going out from nodeID.
func (g *Graph) OutboundEdges(nodeID string) []*schema.Edge {
	return g.outbound[nodeID]
}

// DeadNodes returns nodes with zero inbound edges (except file/package nodes).
func (g *Graph) DeadNodes() []*schema.Node {
	var dead []*schema.Node
	for id, n := range g.nodes {
		if n.Kind == schema.NodeFile || n.Kind == schema.NodePackage {
			continue
		}
		if len(g.inbound[id]) == 0 {
			dead = append(dead, n)
		}
	}
	return dead
}

// IsolatedPackages returns package nodes with no edges connecting to the rest of the graph.
func (g *Graph) IsolatedPackages() []*schema.Node {
	var isolated []*schema.Node
	for id, n := range g.nodes {
		if n.Kind != schema.NodePackage {
			continue
		}
		if len(g.inbound[id]) == 0 && len(g.outbound[id]) == 0 {
			isolated = append(isolated, n)
		}
	}
	return isolated
}

// ShortestPath finds the shortest directed path from src to dst using BFS.
// Returns nil if no path exists.
func (g *Graph) ShortestPath(srcID, dstID string) []string {
	if srcID == dstID {
		return []string{srcID}
	}

	visited := map[string]bool{srcID: true}
	parent := map[string]string{}
	queue := []string{srcID}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, e := range g.outbound[current] {
			if visited[e.To] {
				continue
			}
			parent[e.To] = current
			if e.To == dstID {
				return reconstructPath(parent, srcID, dstID)
			}
			visited[e.To] = true
			queue = append(queue, e.To)
		}
	}
	return nil
}

func reconstructPath(parent map[string]string, src, dst string) []string {
	var path []string
	for cur := dst; cur != src; cur = parent[cur] {
		path = append([]string{cur}, path...)
	}
	return append([]string{src}, path...)
}

// ToSchema converts the in-memory graph to the serializable schema.
func (g *Graph) ToSchema(root string) *schema.Graph {
	nodes := g.Nodes()
	langSet := map[string]bool{}
	kindCount := map[string]int{}
	edgeKindCount := map[string]int{}
	langCount := map[string]int{}
	fileCount := 0

	for _, n := range nodes {
		kindCount[string(n.Kind)]++
		if n.Language != "" {
			langSet[n.Language] = true
			langCount[n.Language]++
		}
		if n.Kind == schema.NodeFile {
			fileCount++
		}
	}

	for _, e := range g.edges {
		edgeKindCount[string(e.Kind)]++
	}

	langs := make([]string, 0, len(langSet))
	for l := range langSet {
		langs = append(langs, l)
	}
	sort.Strings(langs)

	dead := g.DeadNodes()

	return &schema.Graph{
		Version:  "0.1.0",
		Root:     root,
		Nodes:    nodes,
		Edges:    g.edges,
		Language: langs,
		Stats: schema.Stats{
			TotalNodes:  len(nodes),
			TotalEdges:  len(g.edges),
			TotalFiles:  fileCount,
			DeadNodes:   len(dead),
			NodesByKind: kindCount,
			EdgesByKind: edgeKindCount,
			NodesByLang: langCount,
		},
	}
}
