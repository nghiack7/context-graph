// Package analyzer provides advanced graph analysis: call graphs, dead code, clustering.
package analyzer

import (
	"regexp"
	"strings"

	"github.com/personal/context-graph/internal/graph"
	"github.com/personal/context-graph/pkg/schema"
)

// CallGraphBuilder extracts function-to-function call edges by scanning function bodies.
type CallGraphBuilder struct {
	graph     *graph.Graph
	funcNames map[string]string // name → nodeID (for all function nodes)
}

// NewCallGraphBuilder creates a builder that enriches an existing graph with call edges.
func NewCallGraphBuilder(g *graph.Graph) *CallGraphBuilder {
	funcNames := map[string]string{}
	for _, n := range g.Nodes() {
		if n.Kind == schema.NodeFunction {
			// Store both short name and qualified name
			funcNames[n.Name] = n.ID
			// Also store just the function part (after last dot)
			parts := strings.Split(n.Name, ".")
			shortName := parts[len(parts)-1]
			// Only set if not already taken (avoid collisions)
			if _, exists := funcNames[shortName]; !exists {
				funcNames[shortName] = n.ID
			}
		}
	}
	return &CallGraphBuilder{graph: g, funcNames: funcNames}
}

var callPatterns = []*regexp.Regexp{
	// Go: functionName(
	regexp.MustCompile(`\b([A-Za-z_]\w*)\s*\(`),
	// Go: receiver.Method(
	regexp.MustCompile(`\.([A-Za-z_]\w*)\s*\(`),
	// TS/JS: import { X } then X(
	regexp.MustCompile(`\b([A-Za-z_]\w*)\s*\(`),
}

// ignoredCalls are common language keywords/builtins that look like function calls.
var ignoredCalls = map[string]bool{
	// Go
	"if": true, "for": true, "switch": true, "select": true, "go": true,
	"defer": true, "return": true, "range": true, "case": true,
	"make": true, "new": true, "len": true, "cap": true, "append": true,
	"copy": true, "delete": true, "close": true, "panic": true, "recover": true,
	"print": true, "println": true, "string": true, "int": true, "int64": true,
	"float64": true, "bool": true, "byte": true, "error": true,
	// JS/TS
	"require": true, "import": true, "export": true, "typeof": true,
	"instanceof": true, "catch": true, "throw": true, "async": true,
	"await": true, "console": true, "Promise": true, "Array": true,
	"Object": true, "String": true, "Number": true, "Boolean": true,
	"Map": true, "Set": true, "JSON": true, "Math": true,
	"setTimeout": true, "setInterval": true, "clearTimeout": true,
	// Python
	"def": true, "class": true, "lambda": true, "pass": true,
	"raise": true, "yield": true, "assert": true, "with": true,
	"type": true, "list": true, "dict": true, "set": true, "tuple": true,
	"str": true, "super": true, "self": true,
}

// Build scans all file contents and adds call edges to the graph.
func (cb *CallGraphBuilder) Build(files map[string]string) {
	// First, build a map of which functions are in which file, with line ranges
	fileFuncs := cb.buildFileFuncMap()

	for relPath, content := range files {
		cb.analyzeFileCalls(relPath, content, fileFuncs)
	}
}

type funcRange struct {
	id      string
	line    int
	endLine int
}

func (cb *CallGraphBuilder) buildFileFuncMap() map[string][]funcRange {
	result := map[string][]funcRange{}
	for _, n := range cb.graph.Nodes() {
		if n.Kind == schema.NodeFunction {
			result[n.File] = append(result[n.File], funcRange{
				id:      n.ID,
				line:    n.Line,
				endLine: n.EndLine,
			})
		}
	}
	return result
}

func (cb *CallGraphBuilder) analyzeFileCalls(relPath, content string, fileFuncs map[string][]funcRange) {
	lines := strings.Split(content, "\n")
	funcs := fileFuncs[relPath]

	for lineNum, line := range lines {
		lineNo := lineNum + 1

		// Find which function this line belongs to
		callerID := ""
		for _, f := range funcs {
			if lineNo >= f.line && (f.endLine == 0 || lineNo <= f.endLine) {
				callerID = f.id
			}
		}
		if callerID == "" {
			continue
		}

		// Extract all function calls from this line
		for _, m := range callPatterns[0].FindAllStringSubmatch(line, -1) {
			callName := m[1]
			if ignoredCalls[callName] {
				continue
			}
			if targetID, ok := cb.funcNames[callName]; ok && targetID != callerID {
				cb.graph.AddEdge(&schema.Edge{
					From: callerID,
					To:   targetID,
					Kind: schema.EdgeCalls,
				})
			}
		}
	}
}
