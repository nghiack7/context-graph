// Package schema defines the public types for the context graph.
package schema

// NodeKind represents the type of a code node.
type NodeKind string

const (
	NodeFile     NodeKind = "file"
	NodePackage  NodeKind = "package"
	NodeFunction NodeKind = "function"
	NodeType     NodeKind = "type"
	NodeExport   NodeKind = "export"
	NodeVariable NodeKind = "variable"
)

// EdgeKind represents the type of relationship between nodes.
type EdgeKind string

const (
	EdgeImports    EdgeKind = "imports"
	EdgeCalls      EdgeKind = "calls"
	EdgeImplements EdgeKind = "implements"
	EdgeUsesType   EdgeKind = "uses_type"
	EdgeExports    EdgeKind = "exports"
)

// Node represents a code entity in the graph.
type Node struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Kind     NodeKind          `json:"kind"`
	File     string            `json:"file"`
	Line     int               `json:"line"`
	EndLine  int               `json:"end_line,omitempty"`
	Language string            `json:"language"`
	Package  string            `json:"package,omitempty"`
	Meta     map[string]string `json:"meta,omitempty"`
}

// Edge represents a directed relationship between two nodes.
type Edge struct {
	From string   `json:"from"`
	To   string   `json:"to"`
	Kind EdgeKind `json:"kind"`
}

// Graph is the top-level structure containing all nodes and edges.
type Graph struct {
	Version  string  `json:"version"`
	Root     string  `json:"root"`
	Nodes    []*Node `json:"nodes"`
	Edges    []*Edge `json:"edges"`
	Stats    Stats   `json:"stats"`
	Language []string `json:"languages"`
}

// Stats holds summary statistics about the graph.
type Stats struct {
	TotalNodes    int            `json:"total_nodes"`
	TotalEdges    int            `json:"total_edges"`
	TotalFiles    int            `json:"total_files"`
	DeadNodes     int            `json:"dead_nodes"`
	NodesByKind   map[string]int `json:"nodes_by_kind"`
	EdgesByKind   map[string]int `json:"edges_by_kind"`
	NodesByLang   map[string]int `json:"nodes_by_lang"`
}
